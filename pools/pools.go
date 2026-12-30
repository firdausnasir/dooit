// Package pools works out what to put into each savings pool, and saves what the
// owner does with them.
package pools

import (
	"cmp"
	"slices"
	"strings"

	"go.laravel.com/date"

	"app/cycle"
	"app/models"
	"app/support/words"
)

// State is the line of a pool. The screens use the same words.
type State string

const (
	Closed  State = "closed"
	NoGoal  State = "no-goal"
	Reached State = "reached"
	NoDate  State = "no-date"
	Passed  State = "passed" // the cycle that holds its date is over
	Done    State = "done"
	Skipped State = "skipped"
	Put     State = "put" // something is still to put in this cycle
)

// Pool is a pool with what is in it, as of today.
type Pool struct {
	models.Pool
	Entries []models.PoolEntry // the ones that count, oldest first
	Skips   []models.PoolSkip  // the same

	Balance int64
	Asked   int64 // for this cycle
	In      int64 // put in during this cycle
	Still   int64 // left to put in during this cycle
	State   State
	Updated date.Date        // the day of the last amount or correction
	Skip    *models.PoolSkip // of this cycle

	Cycle cycle.Cycle // the one that holds today
	day   int
	today date.Date
}

// New works a pool out of its rows. Rows that are gone are left out.
func New(p models.Pool, entries []models.PoolEntry, skips []models.PoolSkip, day int, today date.Date) Pool {
	out := Pool{Pool: p, Cycle: cycle.Of(day, today), day: day, today: today, Updated: p.CreatedOn}
	out.Entries, out.Skips = standing(entries), standingSkips(skips)
	sum := Add(out.Entries, out.Cycle)
	out.Balance, out.In = sum.Start+sum.In, sum.In
	if n := len(out.Entries); n > 0 {
		out.Updated = out.Entries[n-1].OnDay
	}
	for i, s := range out.Skips {
		if out.Cycle.Holds(s.OnDay) {
			out.Skip = &out.Skips[i]
		}
	}
	if p.GoalCents != nil && p.ByOn != nil && p.ClosedOn == nil {
		out.Asked = Asked(*p.GoalCents, sum.Start, out.Left())
	}
	if out.State = out.state(); out.State == Put {
		out.Still = out.Asked - out.In
	}
	return out
}

func standing(entries []models.PoolEntry) []models.PoolEntry {
	out := slices.DeleteFunc(slices.Clone(entries), func(e models.PoolEntry) bool { return e.GoneAt != nil })
	slices.SortFunc(out, func(a, b models.PoolEntry) int {
		return cmp.Or(a.MadeAt.Compare(b.MadeAt), a.MadeVersion-b.MadeVersion)
	})
	return out
}

func standingSkips(skips []models.PoolSkip) []models.PoolSkip {
	out := slices.DeleteFunc(slices.Clone(skips), func(s models.PoolSkip) bool { return s.GoneAt != nil })
	slices.SortFunc(out, func(a, b models.PoolSkip) int { return cmp.Or(a.MadeAt.Compare(b.MadeAt), a.MadeVersion-b.MadeVersion) })
	return out
}

// Sums is the money of a pool around one cycle.
type Sums struct {
	Start int64 // the balance before the cycle, with the corrections made in it
	In    int64 // put in during the cycle
}

// Add sums entries up to the end of a cycle. Money that is put in never changes what
// its own cycle asks for, so it stands apart. A correction does.
func Add(entries []models.PoolEntry, c cycle.Cycle) Sums {
	var s Sums
	for _, e := range entries {
		switch {
		case e.OnDay.After(c.End):
		case e.Kind == models.PutIn && c.Holds(e.OnDay):
			s.In += e.Cents
		default:
			s.Start += e.Cents
		}
	}
	return s
}

// Asked is the amount of one cycle, rounded up to the cent and never below zero.
func Asked(goal, start int64, left int) int64 {
	if left < 1 || goal <= start {
		return 0
	}
	n := int64(left)
	return (goal - start + n - 1) / n
}

func (p Pool) state() State {
	switch {
	case p.ClosedOn != nil:
		return Closed
	case p.GoalCents == nil:
		return NoGoal
	case p.Balance >= *p.GoalCents:
		return Reached
	case p.ByOn == nil:
		return NoDate
	case p.Left() == 0:
		return Passed
	case p.In >= p.Asked:
		return Done
	case p.Skip != nil:
		return Skipped
	}
	return Put
}

// Suggests tells whether the pool has an amount for this cycle, also when it is in.
func (p Pool) Suggests() bool { return p.State == Put || p.State == Done || p.State == Skipped }

// Left is how many cycles the rest of the goal is shared between: this one, the one that
// holds the date, and all between them.
func (p Pool) Left() int {
	if p.ByOn == nil {
		return 0
	}
	return cycle.Left(p.day, p.today, *p.ByOn)
}

// ReadBy reads the date that a pool has to reach its goal by. The date that the pool has
// already is always good, so that a pool whose date has passed can still get a new name.
func (p Pool) ReadBy(text string) (*date.Date, error) {
	if text = strings.TrimSpace(text); text == "" {
		return nil, nil
	}
	by, err := date.Parse(text)
	last := p.today.AddYears(yearsAhead)
	switch {
	case err != nil:
		return nil, errDate
	case p.ByOn != nil && by == *p.ByOn:
		return p.ByOn, nil
	case by.Before(p.today):
		return nil, errPast
	case by.After(last):
		return nil, errorText("Pick a date up to " + words.Full(last) + ".")
	}
	return &by, nil
}

// NextAsks is what the next cycle will ask for when nothing changes until then. It is
// zero when no cycle is left after this one.
func (p Pool) NextAsks() int64 {
	return New(p.Pool, p.Entries, p.Skips, p.day, p.Cycle.Next(p.day).Start).Asked
}

// With is the pool as another goal and another date would make it.
func (p Pool) With(goal *int64, by *date.Date) Pool {
	changed := p.Pool
	changed.GoalCents, changed.ByOn = goal, by
	return New(changed, p.Entries, p.Skips, p.day, p.today)
}

// lastCorrection is the version of the last balance that the owner corrected. Older
// amounts are fixed, because that balance covers them.
func (p Pool) lastCorrection() int {
	last := 0
	for _, e := range p.Entries {
		if e.Kind == models.Correction && !e.Opening {
			last = max(last, e.MadeVersion)
		}
	}
	return last
}

// CanChange tells whether an amount can still be changed or removed.
func (p Pool) CanChange(e models.PoolEntry) bool {
	return p.ClosedOn == nil && e.Kind == models.PutIn && e.MadeVersion > p.lastCorrection()
}

// CanRemove is CanChange, and also true for the last correction.
func (p Pool) CanRemove(e models.PoolEntry) bool {
	return p.CanChange(e) || p.ClosedOn == nil && e.Kind == models.Correction && !e.Opening && e.MadeVersion == p.lastCorrection()
}

// Row is a pool in one cycle.
type Row struct {
	Cycle     cycle.Cycle
	Balance   int64 // at its end, or now
	In        int64
	Corrected int64 // all corrections together
	Opens     bool  // the pool was made in it
	Opening   int64
	Skipped   bool // nothing was put in after the skip
	Entries   []models.PoolEntry
	Skips     []models.PoolSkip
}

// Cycles is every cycle since the pool was made, the newest first. A closed pool ends
// with the cycle it was closed in.
func (p Pool) Cycles() []Row {
	c := p.Cycle
	if p.ClosedOn != nil {
		c = cycle.Of(p.day, *p.ClosedOn)
	}
	first := p.CreatedOn
	if len(p.Entries) > 0 && p.Entries[0].OnDay.Before(first) {
		first = p.Entries[0].OnDay
	}
	var rows []Row
	for ; !c.End.Before(first); c = c.Prev(p.day) {
		rows = append(rows, p.row(c))
	}
	return rows
}

func (p Pool) row(c cycle.Cycle) Row {
	sum := Add(p.Entries, c)
	r := Row{Cycle: c, Balance: sum.Start + sum.In, In: sum.In}
	last := 0
	for _, e := range p.Entries {
		if !c.Holds(e.OnDay) {
			continue
		}
		r.Entries = append(r.Entries, e)
		switch {
		case e.Opening:
			r.Opens, r.Opening = true, e.Cents
		case e.Kind == models.Correction:
			r.Corrected += e.Cents
		default:
			last = max(last, e.MadeVersion)
		}
	}
	for _, s := range p.Skips {
		if c.Holds(s.OnDay) {
			r.Skips = append(r.Skips, s)
			r.Skipped = s.MadeVersion >= last
		}
	}
	return r
}

// Order is the order on Pools: the ones that ask for something, the soonest date
// first, then the others by name, then the closed ones, the newest first.
func Order(all []Pool) (ask, others, closed []Pool) {
	for _, p := range all {
		switch p.State {
		case Put:
			ask = append(ask, p)
		case Closed:
			closed = append(closed, p)
		default:
			others = append(others, p)
		}
	}
	slices.SortStableFunc(ask, func(a, b Pool) int { return cmp.Or(b.ByOn.DaysUntil(*a.ByOn), byName(a, b)) })
	slices.SortStableFunc(others, byName)
	slices.SortStableFunc(closed, func(a, b Pool) int { return cmp.Or(a.ClosedOn.DaysUntil(*b.ClosedOn), byName(a, b)) })
	return ask, others, closed
}

func byName(a, b Pool) int {
	return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
}

// Package metric counts how many bills and pools were kept up to date in the last cycle
// that ended. It tells counts and dates only, never a name or an amount.
package metric

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/bills"
	"app/cycle"
	"app/models"
	"app/pools"
	"app/settings"
	"app/support/words"
)

// Rows is all that was ever saved, with what was removed later.
type Rows struct {
	Bills   []models.Bill
	Dues    []models.Due
	Pools   []models.Pool
	Entries []models.PoolEntry
	Skips   []models.PoolSkip
	Plans   []models.PoolPlan
}

// Share is how many of all were kept up to date.
type Share struct{ Kept, All int }

// Dates counts the payments of the cycle. The day they were paid decides here, and the
// moment of the tick does not.
type Dates struct{ OnTime, Late, Missed int }

// Idle counts the pools that asked for nothing, and how many of those got something.
type Idle struct{ Pools, Used int }

type Report struct {
	Entered bool // there is a bill or a pool
	Ended   bool // a cycle has
	Today   date.Date
	Cycle   cycle.Cycle // the counted one, or the first one to come
	Bills   Share
	Pools   Share
	Dates   Dates
	Skipped int // pools kept by a skip, without enough put in
	Idle    Idle
}

// Last reads everything and counts the last cycle.
func Last(ctx context.Context) (Report, error) {
	var r Rows
	var errs [8]error
	var day int
	var text string
	r.Bills, errs[0] = model.Query[models.Bill]().Get(ctx)
	r.Dues, errs[1] = model.Query[models.Due]().Get(ctx)
	r.Pools, errs[2] = model.Query[models.Pool]().Get(ctx)
	r.Entries, errs[3] = model.Query[models.PoolEntry]().Get(ctx)
	r.Skips, errs[4] = model.Query[models.PoolSkip]().Get(ctx)
	r.Plans, errs[5] = model.Query[models.PoolPlan]().Get(ctx)
	day, errs[6] = settings.StartDay(ctx)
	text, errs[7] = settings.Get(ctx, settings.Started)
	if err := errors.Join(errs[:]...); err != nil {
		return Report{}, err
	}
	started, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return Report{}, errors.New("the setting started is not a time")
	}
	return Count(r, day, started, date.Now(ctx)), nil
}

// Count takes the newest cycle that has ended and that began on or after the day the
// owner started.
func Count(r Rows, day int, started, now time.Time) Report {
	today, first := cycle.DayOf(now), cycle.DayOf(started)
	out := Report{Entered: len(r.Bills)+len(r.Pools) > 0, Today: today, Cycle: cycle.Of(day, today).Prev(day)}
	if out.Cycle.Start.Before(first) {
		if out.Cycle = cycle.Of(day, first); out.Cycle.Start != first {
			out.Cycle = out.Cycle.Next(day)
		}
		return out
	}
	out.Ended = true
	for _, b := range r.Bills {
		out.addBill(bills.New(b, of(r.Dues, func(d models.Due) bool { return d.BillID == b.ID }), today))
	}
	for _, p := range r.Pools {
		out.addPool(newReplay(r, p.ID, day, out.Cycle))
	}
	return out
}

func of[T any](all []T, mine func(T) bool) []T {
	return slices.DeleteFunc(slices.Clone(all), func(v T) bool { return !mine(v) })
}

// addBill counts a bill once. It is kept when each of its dates was ticked before the
// cycle ended.
func (r *Report) addBill(b bills.Bill) {
	due, inTime := 0, 0
	for day := r.Cycle.Start; !day.After(r.Cycle.End); day = day.AddDays(1) {
		d, ok := b.On(day)
		if !ok || !asks(b, d) {
			continue
		}
		due++
		r.addDate(d)
		if d.Status == bills.Paid && d.TickedAt != nil && d.TickedAt.Before(r.Cycle.Ends()) {
			inTime++
		}
	}
	if due == 0 {
		return
	}
	r.Bills.All++
	if inTime == due {
		r.Bills.Kept++
	}
}

// asks tells whether a date was the owner's to tick.
func asks(b bills.Bill, d bills.Date) bool {
	return !d.ByItself && (b.Pays != models.Itself || d.Status == bills.Paid)
}

func (r *Report) addDate(d bills.Date) {
	switch {
	case d.Status != bills.Paid:
		r.Dates.Missed++
	case d.PaidOn != nil && d.PaidOn.After(d.On):
		r.Dates.Late++
	default:
		r.Dates.OnTime++
	}
}

func (r *Report) addPool(p replay) {
	last, ok := p.planAt(p.end.Add(-1))
	if !ok || last.Closed {
		return // not made yet, or closed
	}
	asked, full := p.walk()
	if last.GoalCents == nil || last.ByOn == nil || !asked {
		r.Idle.Pools++
		if p.used() {
			r.Idle.Used++
		}
		return
	}
	r.Pools.All++
	switch {
	case full:
		r.Pools.Kept++
	case p.skipped:
		r.Pools.Kept++
		r.Skipped++
	}
}

// replay is a pool with the rows that stood when the cycle ended. A change made after
// that does not count.
type replay struct {
	cycle   cycle.Cycle
	day     int
	end     time.Time
	entries []models.PoolEntry
	plans   []models.PoolPlan // oldest first
	skipped bool
}

func newReplay(r Rows, id int64, day int, c cycle.Cycle) replay {
	p := replay{cycle: c, day: day, end: c.Ends()}
	stood := func(from time.Time, gone *time.Time) bool {
		return from.Before(p.end) && (gone == nil || !gone.Before(p.end))
	}
	p.entries = of(r.Entries, func(e models.PoolEntry) bool { return e.PoolID == id && stood(e.WrittenAt, e.GoneAt) })
	p.plans = of(r.Plans, func(l models.PoolPlan) bool { return l.PoolID == id && l.Since.Before(p.end) })
	slices.SortStableFunc(p.plans, func(a, b models.PoolPlan) int { return a.Since.Compare(b.Since) })
	p.skipped = slices.ContainsFunc(r.Skips, func(s models.PoolSkip) bool {
		return s.PoolID == id && c.Holds(s.OnDay) && stood(s.MadeAt, s.GoneAt)
	})
	return p
}

// planAt is the goal and the date that held at a moment.
func (p replay) planAt(m time.Time) (models.PoolPlan, bool) {
	var plan models.PoolPlan
	found := false
	for _, l := range p.plans {
		if !l.Since.After(m) {
			plan, found = l, true
		}
	}
	return plan, found
}

// walk goes through the moments of the cycle at which something changed. The pool asked
// for something once its amount was above zero. It is full when from then on enough
// was in at any moment, whatever happened to its goal or its balance later.
func (p replay) walk() (asked, full bool) {
	for _, m := range p.moments() {
		plan, ok := p.planAt(m)
		today := cycle.DayOf(m)
		if !ok || plan.Closed || plan.GoalCents == nil || plan.ByOn == nil || cycle.Left(p.day, today, *plan.ByOn) == 0 {
			continue
		}
		sum := pools.Add(of(p.entries, func(e models.PoolEntry) bool { return !e.MadeAt.After(m) }), p.cycle)
		amount := pools.Asked(*plan.GoalCents, sum.Start, cycle.Left(p.day, today, *plan.ByOn))
		asked = asked || amount > 0
		full = full || asked && sum.In >= amount
	}
	return asked, full
}

// moments come in order, each once, so that an amount and all that was saved with it
// count together.
func (p replay) moments() []time.Time {
	start := p.cycle.Start.In(cycle.Malaysia).UTC()
	all := []time.Time{start}
	for _, e := range p.entries {
		all = append(all, e.MadeAt)
	}
	for _, l := range p.plans {
		all = append(all, l.Since)
	}
	all = slices.DeleteFunc(all, func(m time.Time) bool { return m.Before(start) })
	slices.SortFunc(all, time.Time.Compare)
	return slices.CompactFunc(all, time.Time.Equal)
}

// used tells whether money or a corrected balance came in during the cycle.
func (p replay) used() bool {
	return slices.ContainsFunc(p.entries, func(e models.PoolEntry) bool { return !e.Opening && p.cycle.Holds(e.OnDay) })
}

// Lines is the report as the command prints it.
func (r Report) Lines() []string {
	switch {
	case !r.Entered:
		return []string{"Nothing is entered"}
	case !r.Ended:
		return []string{"No cycle has ended yet. The first one ends on " + words.Day(r.Today, r.Cycle.End)}
	}
	kept, all := r.Bills.Kept+r.Pools.Kept, r.Bills.All+r.Pools.All
	lines := []string{"Cycle " + words.Span(r.Today, r.Cycle)}
	if all == 0 {
		lines = append(lines, "Kept up to date: nothing was asked in this cycle")
	} else {
		lines = append(lines, fmt.Sprintf("Kept up to date: %d of %d (%d%%)", kept, all, kept*100/all),
			fmt.Sprintf("  Bills: %d of %d", r.Bills.Kept, r.Bills.All),
			fmt.Sprintf("  Pools: %d of %d", r.Pools.Kept, r.Pools.All))
	}
	return append(lines,
		fmt.Sprintf("Payments: %d on time, %d late, %d missed", r.Dates.OnTime, r.Dates.Late, r.Dates.Missed),
		fmt.Sprintf("Pools kept by skipping: %d", r.Skipped),
		fmt.Sprintf("Pools with nothing to put in: %d, of which %d got money or a corrected balance", r.Idle.Pools, r.Idle.Used))
}

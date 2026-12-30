package view

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"app/book"
	"app/models"
	"app/pools"
	"app/support/money"
	"app/support/words"
)

func poolURL(id int64) string { return "/pools/" + strconv.FormatInt(id, 10) }

func poolRow(s *book.State, p pools.Pool) PoolRow {
	r := PoolRow{ID: p.ID, Name: p.Name, State: p.State, Seen: p.Seen().String(), Says: says(p), Balance: money.Display(p.Balance), Goal: amount(p.GoalCents), Updated: words.Lower(s.Today, p.Updated)}
	if p.State == pools.Put {
		r.Asks = new(money.Display(p.Still))
		if p.In > 0 {
			r.PartIn = words.MYR(p.In) + " is in"
		}
	}
	if p.GoalCents != nil {
		r.Fill = new(max(0, min(100, p.Balance*100 / *p.GoalCents)))
	}
	if p.Suggests() {
		r.Cycles = cyclesLeft(p)
	}
	if p.ClosedOn != nil {
		r.Closed = "Closed " + words.Day(s.Today, *p.ClosedOn) + " with " + words.MYR(p.Balance)
	}
	return r
}

// cyclesLeft counts this cycle while the pool still asks for something in it.
func cyclesLeft(p pools.Pool) string {
	switch n := p.Left(); {
	case n == 1:
		return "Last cycle"
	case p.State == pools.Put:
		return words.Count(n, "cycle") + " left"
	default:
		return words.Count(n-1, "more cycle")
	}
}

// says is the line of a pool that asks for nothing.
func says(p pools.Pool) string {
	switch p.State {
	case pools.NoGoal:
		return "No goal"
	case pools.Reached:
		return "Goal reached"
	case pools.NoDate, pools.Passed:
		return words.MYR(*p.GoalCents-p.Balance) + " to go"
	case pools.Done:
		return "Done for this cycle"
	case pools.Skipped:
		return "Skipped this cycle"
	}
	return ""
}

func poolRows(s *book.State, list []pools.Pool) []PoolRow {
	out := make([]PoolRow, len(list))
	for i, p := range list {
		out[i] = poolRow(s, p)
	}
	return out
}

// total is what is still to put in, or nil when nothing is.
func total(ask []pools.Pool) *string {
	if len(ask) == 0 {
		return nil
	}
	var cents int64
	for _, p := range ask {
		cents += p.Still
	}
	return new(money.Display(cents))
}

func Pools(s *book.State) PoolsList {
	ask, others, closed := pools.Order(s.Pools)
	return PoolsList{Cycle: cycleNow(s), Total: total(ask), Ask: poolRows(s, ask), Others: poolRows(s, others), Closed: poolRows(s, closed)}
}

func Pool(s *book.State, p pools.Pool) PoolPage {
	page := PoolPage{Row: poolRow(s, p), Stage: poolStage(s, p), Cycles: []PoolCycle{}, Deletes: p.Name}
	switch {
	case p.State == pools.Put && p.In > 0:
		page.SkipLabel = "Skip the rest"
	case p.State == pools.Put:
		page.SkipLabel = "Skip this cycle"
	case p.State == pools.Skipped:
		page.UndoSkip = removeSkip(p, *p.Skip)
	}
	amounts := 0
	for _, e := range p.Entries {
		if e.Kind == models.PutIn {
			amounts++
		}
	}
	if amounts > 0 {
		page.Deletes += " and " + words.Count(amounts, "amount")
	}
	for _, r := range p.Cycles() {
		page.Cycles = append(page.Cycles, poolCycle(s, p, r))
	}
	return page
}

func poolStage(s *book.State, p pools.Pool) PoolStage {
	st := PoolStage{Mood: Calm, Top: "This cycle"}
	switch p.State {
	case pools.Put:
		st.Top, st.Money, st.Line = "To put in this cycle", new(money.Display(p.Still)), goalIn(s, p)
		if p.In > 0 {
			st.Top, st.Line = "Still to put in this cycle", isIn(s, p)
		}
	case pools.Done:
		st.Mood, st.Word, st.Line = Less, "Done", isIn(s, p)
	case pools.Skipped:
		st.Word, st.Line = "Skipped", isIn(s, p)
		if next := nextCycle(p); next != "" {
			st.Line = next + ". " + goalIn(s, p)
			if p.In > 0 {
				st.Line = words.MYR(p.In) + " is in. " + st.Line
			}
		}
	case pools.Reached:
		st.Mood, st.Top, st.Word, st.Line = Less, "This pool", "Goal reached", words.MYR(p.Balance)+" is in it"
	case pools.NoGoal:
		st.Top, st.Money, st.Line = "In it now", new(money.Display(p.Balance)), "No goal"
	case pools.NoDate:
		st.Top, st.Money, st.Line = "To go", new(money.Display(*p.GoalCents-p.Balance)), "No date"
	case pools.Passed:
		st.Flag, st.Top, st.Money, st.Line = "Date passed", words.Day(s.Today, *p.ByOn), new(money.Display(*p.GoalCents-p.Balance)), "to go"
	case pools.Closed:
		st.Top, st.Money, st.Line = "Closed "+words.Day(s.Today, *p.ClosedOn), new(money.Display(p.Balance)), "in it"
	}
	return st
}

func goalIn(s *book.State, p pools.Pool) string {
	return cyclesLeft(p) + ", by " + words.Day(s.Today, *p.ByOn)
}

func isIn(s *book.State, p pools.Pool) string {
	if p.In == 0 {
		return "Nothing put in. " + goalIn(s, p)
	}
	return words.MYR(p.In) + " is in. " + goalIn(s, p)
}

// nextCycle says what a skip does to the next cycle. It is empty in the last one.
func nextCycle(p pools.Pool) string {
	if cents := p.NextAsks(); cents > 0 {
		return "Next cycle: " + words.MYR(cents)
	}
	return ""
}

func poolCycle(s *book.State, p pools.Pool, r pools.Row) PoolCycle {
	now := p.ClosedOn == nil && r.Cycle == p.Cycle
	out := PoolCycle{Span: words.Span(s.Today, r.Cycle), Balance: money.Display(r.Balance), Text: cycleText(r, now), Entries: []PoolEntry{}}
	if now {
		out.Span = words.Day(s.Today, r.Cycle.Start) + " to now"
	}
	// The newest first. A skip that came with an amount stands above it.
	type made struct {
		PoolEntry
		version int
	}
	var all []made
	for _, k := range r.Skips {
		all = append(all, made{skipEntry(s, p, r, k, now), k.MadeVersion})
	}
	for _, e := range r.Entries {
		all = append(all, made{poolEntry(s, p, e), e.MadeVersion})
	}
	slices.SortStableFunc(all, func(a, b made) int { return cmp.Compare(b.version, a.version) })
	for _, e := range all {
		out.Entries = append(out.Entries, e.PoolEntry)
	}
	return out
}

func cycleText(r pools.Row, now bool) string {
	var parts []string
	if r.Opens && (r.Opening != 0 || r.In == 0) {
		parts = append(parts, "Started with "+words.MYR(r.Opening))
	}
	if text := putInText(r, now); text != "" {
		parts = append(parts, text)
	}
	if r.Corrected != 0 {
		parts = append(parts, corrected(r.Corrected))
	}
	if r.In > 0 && r.Skipped {
		parts = append(parts, "The rest is skipped")
	}
	return strings.Join(parts, ". ")
}

func putInText(r pools.Row, now bool) string {
	switch {
	case r.In > 0:
		return words.MYR(r.In) + " put in"
	case r.Skipped:
		return "Skipped"
	case r.Opens:
		return ""
	case now:
		return "Nothing put in yet"
	}
	return "Nothing put in"
}

func corrected(cents int64) string {
	switch {
	case cents < 0:
		return "Corrected, " + words.MYR(-cents) + " less"
	case cents > 0:
		return "Corrected, " + words.MYR(cents) + " more"
	}
	return "Checked, the same balance"
}

func skipEntry(s *book.State, p pools.Pool, r pools.Row, k models.PoolSkip, now bool) PoolEntry {
	e := PoolEntry{ID: k.ID, Kind: "skip", Text: "This cycle", Day: "skipped " + words.Lower(s.Today, k.OnDay)}
	if slices.ContainsFunc(r.Entries, func(e models.PoolEntry) bool { return e.Kind == models.PutIn && e.MadeVersion <= k.MadeVersion }) {
		e.Text = "The rest"
	}
	if now {
		e.Remove = removeSkip(p, k)
	}
	return e
}

func removeSkip(p pools.Pool, k models.PoolSkip) *Change {
	return &Change{Method: "delete", URL: poolURL(p.ID) + "/skips/" + strconv.FormatInt(k.ID, 10)}
}

func poolEntry(s *book.State, p pools.Pool, e models.PoolEntry) PoolEntry {
	out := PoolEntry{ID: e.ID, Kind: "amount", Text: words.MYR(e.Cents), Day: words.Lower(s.Today, e.OnDay)}
	url := poolURL(p.ID) + "/amounts/" + strconv.FormatInt(e.ID, 10)
	switch {
	case e.Opening:
		out.Kind, out.Text = "opening", "Started with "+words.MYR(e.Cents)
	case e.Kind == models.Correction:
		out.Kind, out.Text = "correction", corrected(e.Cents)
		url = poolURL(p.ID) + "/corrections/" + strconv.FormatInt(e.ID, 10)
	case p.CanChange(e):
		out.Change = &EntryChange{URL: url, Amount: money.Display(e.Cents)}
	}
	if p.CanRemove(e) {
		out.Remove = &Change{Method: "delete", URL: url}
	}
	return out
}

func PoolFormOf(s *book.State, p *pools.Pool) PoolForm {
	f := PoolForm{Today: s.Today.String()}
	if p == nil {
		return f
	}
	f.ID, f.Fields.Name, f.Deletes = &p.ID, p.Name, Pool(s, *p).Deletes
	if p.GoalCents != nil {
		f.Fields.Goal = money.Display(*p.GoalCents)
	}
	if p.ByOn != nil {
		f.Fields.By = p.ByOn.String()
	}
	return f
}

// PoolHintOf counts the cycles to the date, and says what the goal will ask for in each
// of them. A part is empty when there is nothing to say, or when what it needs cannot be
// read. p is nil for a new pool.
func PoolHintOf(s *book.State, p *pools.Pool, f PoolFields) PoolHint {
	if p == nil {
		empty := pools.New(models.Pool{CreatedOn: s.Today}, nil, nil, s.Day, s.Today)
		if cents, err := money.ParseTyped(f.Balance); err == nil {
			empty = pools.New(empty.Pool, []models.PoolEntry{{Kind: models.Correction, Cents: cents, Opening: true, OnDay: s.Today}}, nil, s.Day, s.Today)
		} else if strings.TrimSpace(f.Balance) != "" {
			f.Goal = "" // without the balance there is no amount to say
		}
		p = &empty
	}
	by, err := p.ReadBy(f.By)
	if err != nil || by == nil {
		return PoolHint{}
	}
	goal, err := pools.ReadGoal(f.Goal)
	if err != nil {
		goal = nil
	}
	planned := p.With(goal, by)
	var h PoolHint
	switch n := planned.Left(); n {
	case 0:
		return h
	case 1:
		h.Cycles, h.Text = "This cycle only", "to put in"
	default:
		h.Cycles, h.Text = words.Count(n, "cycle")+", with this one", "in each cycle"
	}
	if planned.Asked > 0 {
		h.Amount = money.Display(planned.Asked)
	} else {
		h.Text = ""
	}
	return h
}

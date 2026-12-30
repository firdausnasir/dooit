package pools

import (
	"testing"
	"time"

	"go.laravel.com/date"

	"app/cycle"
	"app/models"
	"app/support/money"
)

func on(t testing.TB, text string) date.Date {
	t.Helper()
	d, err := date.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// story is what happened to a pool, one version after the other.
type story struct {
	t       testing.TB
	entries []models.PoolEntry
	skips   []models.PoolSkip
	version int
}

func (s *story) add(day string, cents int64, kind models.EntryKind, opening bool) *story {
	s.version++
	at := on(s.t, day).In(cycle.Malaysia).Add(time.Duration(s.version) * time.Minute)
	s.entries = append(s.entries, models.PoolEntry{ID: int64(s.version), Kind: kind, Cents: cents, Opening: opening, OnDay: on(s.t, day), MadeAt: at, MadeVersion: s.version})
	return s
}

func (s *story) opened(day string, cents int64) *story {
	return s.add(day, cents, models.Correction, true)
}
func (s *story) put(day string, cents int64) *story { return s.add(day, cents, models.PutIn, false) }
func (s *story) corrected(day string, cents int64) *story {
	return s.add(day, cents, models.Correction, false)
}

func (s *story) skipped(day string) *story {
	s.version++
	s.skips = append(s.skips, models.PoolSkip{ID: int64(s.version), OnDay: on(s.t, day), MadeAt: on(s.t, day).In(cycle.Malaysia).Add(time.Duration(s.version) * time.Minute), MadeVersion: s.version})
	return s
}

// The worked examples of the requirements, to the cent. The goal is 1,200.00, the
// cycle starts on day 25, and today is 29 Dec 2026 or 29 Jan 2027.
func TestExamples(t *testing.T) {
	const dec, jan, before = "2026-12-29", "2027-01-29", "2026-12-01"
	twelve, seven := "2027-11-30", "2027-07-20"
	begin := func(cents int64) *story { return (&story{t: t}).opened(before, cents) }
	for _, c := range []struct {
		name          string
		story         *story
		today, by     string
		left          int
		balance, asks int64
		state         State
	}{
		{"A", begin(0), dec, twelve, 12, 0, 10000, Put},
		{"A, tap", begin(0).put(dec, 10000), dec, twelve, 12, 10000, 0, Done},
		{"A, next cycle", begin(0).put(dec, 10000), jan, twelve, 11, 10000, 10000, Put},
		{"B", begin(0).put(dec, 5000), dec, twelve, 12, 5000, 5000, Put},
		{"B, second tap", begin(0).put(dec, 5000).put(dec, 5000), dec, twelve, 12, 10000, 0, Done},
		{"B, skipped", begin(0).put(dec, 5000).skipped(dec), dec, twelve, 12, 5000, 0, Skipped},
		{"B and H, next cycle", begin(0).put(dec, 5000).skipped(dec), jan, twelve, 11, 5000, 10455, Put},
		{"C", begin(0).put(dec, 30000), dec, twelve, 12, 30000, 0, Done},
		{"C, next cycle", begin(0).put(dec, 30000), jan, twelve, 11, 30000, 8182, Put},
		{"D", begin(0), jan, twelve, 11, 0, 10910, Put},
		{"E", begin(50000), dec, seven, 7, 50000, 10000, Put},
		{"E, corrected", begin(50000).corrected(dec, -10000), dec, seven, 7, 40000, 11429, Put},
		{"F", begin(50000).put(dec, 10000), dec, seven, 7, 60000, 0, Done},
		{"F, interest", begin(50000).put(dec, 10000).corrected(dec, 500), dec, seven, 7, 60500, 0, Done},
		{"F, next cycle", begin(50000).put(dec, 10000).corrected(dec, 500), jan, seven, 6, 60500, 9917, Put},
		{"G", begin(50000).put(dec, 10000).corrected(dec, -10000), dec, seven, 7, 50000, 1429, Put},
		{"a pool made in this cycle", (&story{t: t}).opened(dec, 60000), dec, twelve, 12, 60000, 5000, Put},
	} {
		if left := cycle.Left(25, on(t, c.today), on(t, c.by)); left != c.left {
			t.Fatalf("%s: %d cycles left, want %d", c.name, left, c.left)
		}
		by, goal := on(t, c.by), int64(120000)
		p := New(models.Pool{GoalCents: &goal, ByOn: &by, CreatedOn: on(t, before)}, c.story.entries, c.story.skips, 25, on(t, c.today))
		if p.Balance != c.balance || p.Still != c.asks || p.State != c.state {
			t.Errorf("%s: %s, asks %s, %s. Want %s, %s, %s", c.name, money.Display(p.Balance), money.Display(p.Still), p.State,
				money.Display(c.balance), money.Display(c.asks), c.state)
		}
	}
}

// What a skip says about the next cycle is what that cycle then asks for.
func TestNextAsks(t *testing.T) {
	const dec, jan = "2026-12-29", "2027-01-29"
	begin := func() *story { return (&story{t: t}).opened("2026-12-01", 50000) }
	for _, c := range []struct {
		name  string
		story *story
		by    string
		want  int64
	}{
		{"skipped", begin().skipped(dec), "2027-07-20", 11667},
		{"the rest skipped", begin().put(dec, 5000).skipped(dec), "2027-07-20", 10834},
		{"one cycle after this one", begin().skipped(dec), "2027-02-20", 70000},
		{"the last cycle", begin().skipped(dec), "2027-01-20", 0},
	} {
		by, goal := on(t, c.by), int64(120000)
		at := func(today string) Pool {
			return New(models.Pool{GoalCents: &goal, ByOn: &by, CreatedOn: on(t, "2026-12-01")}, c.story.entries, c.story.skips, 25, on(t, today))
		}
		if next, then := at(dec).NextAsks(), at(jan).Asked; next != c.want || then != c.want {
			t.Errorf("%s: says %d, then asks %d, want %d", c.name, next, then, c.want)
		}
	}
}

// The first state that fits wins, in this order.
func TestStates(t *testing.T) {
	today := on(t, "2026-12-29")
	goal, future, past, soon := int64(100000), on(t, "2027-11-30"), on(t, "2026-12-20"), on(t, "2026-12-29")
	begin := func() *story { return (&story{t: t}).opened("2026-12-01", 0) }
	for _, c := range []struct {
		name  string
		pool  models.Pool
		story *story
		want  State
	}{
		{"closed, whatever else", models.Pool{GoalCents: &goal, ByOn: &past, ClosedOn: &today}, begin(), Closed},
		{"no goal", models.Pool{}, begin(), NoGoal},
		{"no goal, with a date that passed", models.Pool{ByOn: &past}, begin(), NoGoal},
		{"reached", models.Pool{GoalCents: &goal, ByOn: &future}, begin().put("2026-12-29", 100000), Reached},
		{"reached, and the date passed", models.Pool{GoalCents: &goal, ByOn: &past}, begin().put("2026-12-01", 100000), Reached},
		{"reached, without a date", models.Pool{GoalCents: &goal}, begin().put("2026-12-01", 150000), Reached},
		{"no date", models.Pool{GoalCents: &goal}, begin(), NoDate},
		{"passed", models.Pool{GoalCents: &goal, ByOn: &past}, begin(), Passed},
		{"its last day is over, and its last cycle is not", models.Pool{GoalCents: &goal, ByOn: new(on(t, "2026-12-26"))}, begin(), Put},
		{"the date is today", models.Pool{GoalCents: &goal, ByOn: &soon}, begin(), Put},
		{"skipped, then enough", models.Pool{GoalCents: &goal, ByOn: &future}, begin().skipped("2026-12-29").put("2026-12-29", 20000), Done},
		{"skipped, then too little", models.Pool{GoalCents: &goal, ByOn: &future}, begin().skipped("2026-12-29").put("2026-12-29", 100), Skipped},
		{"skipped in the last cycle", models.Pool{GoalCents: &goal, ByOn: &future}, begin().skipped("2026-12-24"), Put},
	} {
		c.pool.CreatedOn = on(t, "2026-12-01")
		if got := New(c.pool, c.story.entries, c.story.skips, 25, today).State; got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// Months without an amount are cycles that say so, and one new amount.
func TestCyclesOfAPool(t *testing.T) {
	goal, by := int64(120000), on(t, "2027-07-20")
	s := (&story{t: t}).opened("2026-08-30", 60000).put("2026-09-26", 20000).corrected("2026-10-01", -10000)
	p := New(models.Pool{GoalCents: &goal, ByOn: &by, CreatedOn: on(t, "2026-08-30")}, s.entries, s.skips, 25, on(t, "2026-12-29"))
	rows := p.Cycles()
	if len(rows) != 5 {
		t.Fatalf("%d cycles, want 5", len(rows))
	}
	for i, want := range []struct{ balance, in, corrected int64 }{{70000, 0, 0}, {70000, 0, 0}, {70000, 0, 0}, {70000, 20000, -10000}, {60000, 0, 0}} {
		if r := rows[i]; r.Balance != want.balance || r.In != want.in || r.Corrected != want.corrected {
			t.Errorf("cycle %d = %+v, want %+v", i, r, want)
		}
	}
	if !rows[4].Opens || rows[4].Opening != 60000 || p.State != Put || p.Still != 7143 {
		t.Errorf("first cycle %+v, asks %d", rows[4], p.Still)
	}
	if p.Updated != on(t, "2026-10-01") {
		t.Errorf("updated %v", p.Updated)
	}
}

func TestOrder(t *testing.T) {
	today := on(t, "2026-12-29")
	pool := func(name, by, closed string) Pool {
		p := models.Pool{Name: name, CreatedOn: today}
		if by != "" {
			p.GoalCents, p.ByOn = new(int64(10000)), new(on(t, by))
		}
		if closed != "" {
			p.ClosedOn = new(on(t, closed))
		}
		return New(p, (&story{t: t}).opened("2026-12-29", 0).entries, nil, 25, today)
	}
	ask, others, closed := Order([]Pool{
		pool("zoo", "", ""), pool("Umrah", "2027-03-01", ""), pool("Apa", "2027-03-01", ""), pool("Laptop", "2027-01-01", ""), pool("Bike", "", ""),
		pool("Old", "", "2026-10-03"), pool("New", "", "2026-12-28"),
	})
	names := func(list []Pool) (out string) {
		for _, p := range list {
			out += p.Name + " "
		}
		return out
	}
	if got := names(ask) + "| " + names(others) + "| " + names(closed); got != "Laptop Apa Umrah | Bike zoo | New Old " {
		t.Errorf("order = %s", got)
	}
}

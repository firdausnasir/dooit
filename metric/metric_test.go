package metric

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/cycle"
	"app/models"
)

// The start day is 25, and the counted cycle is 25 Jan to 24 Feb 2027.
const startDay = 25

func at(t testing.TB, text string) time.Time {
	t.Helper()
	m, err := time.ParseInLocation("2006-01-02 15:04", text, cycle.Malaysia)
	if err != nil {
		t.Fatal(err)
	}
	return m.UTC()
}

func on(t testing.TB, text string) date.Date {
	t.Helper()
	d, err := date.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func count(t testing.TB, rows Rows) Report {
	return Count(rows, startDay, at(t, "2026-12-29 10:00"), at(t, "2027-03-01 12:00"))
}

func bill(t testing.TB, id int64, starts string, pays models.Pays) models.Bill {
	return models.Bill{ID: id, Name: "Water", Pays: pays, RepeatUnit: models.Month, RepeatEvery: 1, StartsOn: on(t, starts), DueDay: on(t, starts).Day}
}

func paid(t testing.TB, id int64, due, paidOn, ticked string) models.Due {
	return models.Due{BillID: id, DueOn: on(t, due), Status: models.DuePaid, PaidOn: new(on(t, paidOn)), TickedAt: new(at(t, ticked))}
}

func TestBills(t *testing.T) {
	weekly := bill(t, 1, "2027-01-28", models.ByTick)
	weekly.RepeatUnit = models.Week
	unpaid := models.Due{BillID: 1, DueOn: on(t, "2027-02-05"), Status: models.DueUnpaid, ByItself: true}
	ticked := paid(t, 1, "2027-02-05", "2027-02-06", "2027-02-06 09:00")
	ticked.ByItself = true

	for _, c := range []struct {
		name  string
		bill  models.Bill
		dues  []models.Due
		bills Share
		dates Dates
	}{
		{"ticked in time", bill(t, 1, "2027-02-05", models.ByTick), []models.Due{paid(t, 1, "2027-02-05", "2027-02-05", "2027-02-05 09:00")}, Share{1, 1}, Dates{OnTime: 1}},
		{"paid on the last day, ticked the next morning", bill(t, 1, "2027-02-24", models.ByTick), []models.Due{paid(t, 1, "2027-02-24", "2027-02-24", "2027-02-25 07:00")}, Share{0, 1}, Dates{OnTime: 1}},
		{"ticked in the last minute", bill(t, 1, "2027-02-24", models.ByTick), []models.Due{paid(t, 1, "2027-02-24", "2027-02-24", "2027-02-24 23:59")}, Share{1, 1}, Dates{OnTime: 1}},
		{"late, in the cycle", bill(t, 1, "2027-02-05", models.ByTick), []models.Due{paid(t, 1, "2027-02-05", "2027-02-07", "2027-02-07 09:00")}, Share{1, 1}, Dates{Late: 1}},
		{"missed", bill(t, 1, "2027-02-05", models.ByTick), nil, Share{0, 1}, Dates{Missed: 1}},
		{"weekly, one of four missed", weekly, []models.Due{
			paid(t, 1, "2027-01-28", "2027-01-28", "2027-01-28 09:00"), paid(t, 1, "2027-02-04", "2027-02-04", "2027-02-04 09:00"),
			paid(t, 1, "2027-02-11", "2027-02-11", "2027-02-11 09:00"),
		}, Share{0, 1}, Dates{OnTime: 3, Missed: 1}},
		{"not due in the cycle", bill(t, 1, "2027-02-25", models.ByTick), nil, Share{}, Dates{}},
		{"pays by itself", bill(t, 1, "2027-02-05", models.Itself), nil, Share{}, Dates{}},
		{"not paid after all", bill(t, 1, "2027-02-05", models.Itself), []models.Due{unpaid}, Share{}, Dates{}},
		{"not paid after all, then ticked", bill(t, 1, "2027-02-05", models.Itself), []models.Due{ticked}, Share{}, Dates{}},
		{"paid by hand before it paid by itself", bill(t, 1, "2027-02-05", models.Itself), []models.Due{paid(t, 1, "2027-02-05", "2027-02-05", "2027-02-05 09:00")}, Share{1, 1}, Dates{OnTime: 1}},
	} {
		got := count(t, Rows{Bills: []models.Bill{c.bill}, Dues: c.dues})
		if got.Bills != c.bills || got.Dates != c.dates {
			t.Errorf("%s: got %+v %+v, want %+v %+v", c.name, got.Bills, got.Dates, c.bills, c.dates)
		}
	}
}

// saved is one pool with a goal of 1,200.00 for 30 Nov 2027. It asks for 109.10.
type saved struct {
	t testing.TB
	Rows
}

func pool(t testing.TB) *saved {
	s := &saved{t: t}
	s.Pools = []models.Pool{{ID: 1, Name: "Holiday"}}
	s.plan("2027-01-02 10:00", 120000, "2027-11-30", false)
	return s.entry("2027-01-02 10:00", 0, models.Correction, true)
}

func (s *saved) plan(moment string, goal int64, by string, closed bool) *saved {
	p := models.PoolPlan{PoolID: 1, Closed: closed, Since: at(s.t, moment)}
	if goal > 0 {
		p.GoalCents = &goal
	}
	if by != "" {
		p.ByOn = new(on(s.t, by))
	}
	s.Plans = append(s.Plans, p)
	return s
}

func (s *saved) entry(moment string, cents int64, kind models.EntryKind, opening bool) *saved {
	m := at(s.t, moment)
	s.Entries = append(s.Entries, models.PoolEntry{PoolID: 1, Kind: kind, Cents: cents, Opening: opening, OnDay: cycle.DayOf(m), MadeAt: m, WrittenAt: m, MadeVersion: len(s.Entries) + 1})
	return s
}

func (s *saved) put(moment string, cents int64) *saved {
	return s.entry(moment, cents, models.PutIn, false)
}
func (s *saved) corrected(moment string, cents int64) *saved {
	return s.entry(moment, cents, models.Correction, false)
}

func (s *saved) skip(moment string) *saved {
	m := at(s.t, moment)
	s.Skips = append(s.Skips, models.PoolSkip{PoolID: 1, OnDay: cycle.DayOf(m), MadeAt: m})
	return s
}

// gone removes the last amount.
func (s *saved) gone(moment string) *saved {
	s.Entries[len(s.Entries)-1].GoneAt = new(at(s.t, moment))
	return s
}

func (s *saved) unskip(moment string) *saved {
	s.Skips[len(s.Skips)-1].GoneAt = new(at(s.t, moment))
	return s
}

func TestPools(t *testing.T) {
	kept, missed, out := Share{1, 1}, Share{0, 1}, Share{}
	for _, c := range []struct {
		name  string
		pool  *saved
		pools Share
		skips int
		idle  Idle
	}{
		{"full", pool(t).put("2027-02-01 10:00", 10910), kept, 0, Idle{}},
		{"in two parts", pool(t).put("2027-02-01 10:00", 5000).put("2027-02-24 23:59", 5910), kept, 0, Idle{}},
		{"after the end", pool(t).put("2027-02-25 00:01", 10910), missed, 0, Idle{}},
		{"skipped", pool(t).skip("2027-02-01 10:00"), kept, 1, Idle{}},
		{"half, the rest skipped", pool(t).put("2027-02-01 10:00", 5000).skip("2027-02-01 10:00"), kept, 1, Idle{}},
		{"skipped, and then full", pool(t).skip("2027-02-01 10:00").put("2027-02-02 10:00", 10910), kept, 0, Idle{}},
		{"half", pool(t).put("2027-02-01 10:00", 5000), missed, 0, Idle{}},
		{"skip undone in time", pool(t).skip("2027-02-01 10:00").unskip("2027-02-02 10:00"), missed, 0, Idle{}},
		{"skip undone after the end", pool(t).skip("2027-02-01 10:00").unskip("2027-02-26 10:00"), kept, 1, Idle{}},
		{"skipped in the cycle before", pool(t).skip("2027-01-10 10:00"), missed, 0, Idle{}},
		{"no goal", pool(t).plan("2027-01-03 10:00", 0, "2027-11-30", false), out, 0, Idle{Pools: 1}},
		{"no goal, with money", pool(t).plan("2027-01-03 10:00", 0, "", false).put("2027-02-01 10:00", 5000), out, 0, Idle{1, 1}},
		{"date passed before the cycle", pool(t).plan("2027-01-03 10:00", 120000, "2027-01-20", false), out, 0, Idle{Pools: 1}},
		{"goal reached before the cycle", pool(t).put("2027-01-03 10:00", 120000), out, 0, Idle{Pools: 1}},
		{"closed before the end", pool(t).plan("2027-02-20 10:00", 120000, "2027-11-30", true), out, 0, Idle{}},
		{"closed after the end", pool(t).put("2027-02-01 10:00", 10910).plan("2027-02-26 10:00", 120000, "2027-11-30", true), kept, 0, Idle{}},
		{"goal removed before the end", pool(t).plan("2027-02-20 10:00", 0, "2027-11-30", false), out, 0, Idle{Pools: 1}},
		{"kept, then a higher goal", pool(t).put("2027-02-01 10:00", 10910).plan("2027-02-03 10:00", 900000, "2027-11-30", false), kept, 0, Idle{}},
		{"kept, then a withdrawal", pool(t).put("2027-02-01 10:00", 10910).corrected("2027-02-03 10:00", -10000), kept, 0, Idle{}},
		{"kept, then removed in time", pool(t).put("2027-02-01 10:00", 10910).gone("2027-02-24 10:00"), missed, 0, Idle{}},
		{"kept, then removed after the end", pool(t).put("2027-02-01 10:00", 10910).gone("2027-02-26 10:00"), kept, 0, Idle{}},
		{"corrected up to the goal", pool(t).corrected("2027-02-01 10:00", 120000), kept, 0, Idle{}},
		{"date passes in the cycle", pool(t).plan("2027-01-26 10:00", 120000, "2027-02-10", false).corrected("2027-02-20 10:00", 500), missed, 0, Idle{}},
	} {
		got := count(t, c.pool.Rows)
		if got.Pools != c.pools || got.Skipped != c.skips || got.Idle != c.idle {
			t.Errorf("%s: got %+v, %d skipped, %+v, want %+v, %d, %+v", c.name, got.Pools, got.Skipped, got.Idle, c.pools, c.skips, c.idle)
		}
	}
}

func TestCycle(t *testing.T) {
	one := Rows{Pools: []models.Pool{{ID: 1}}}
	started := at(t, "2026-12-29 10:00")
	for _, c := range []struct{ now, want string }{
		{"2026-12-29 12:00", "No cycle has ended yet. The first one ends on 24 Feb 2027"},
		{"2027-02-24 23:59", "No cycle has ended yet. The first one ends on 24 Feb"},
		{"2027-02-25 00:00", "Cycle 25 Jan to 24 Feb"},
		{"2027-03-25 00:00", "Cycle 25 Feb to 24 Mar"},
	} {
		if got := Count(one, startDay, started, at(t, c.now)).Lines()[0]; got != c.want {
			t.Errorf("%s: got %q, want %q", c.now, got, c.want)
		}
	}
	// A cycle that starts on the day of the update counts.
	if got := Count(one, 29, started, at(t, "2027-01-29 00:00")).Lines()[0]; got != "Cycle 29 Dec to 28 Jan" {
		t.Errorf("got %q", got)
	}
}

func TestLines(t *testing.T) {
	if got := count(t, Rows{}).Lines(); len(got) != 1 || got[0] != "Nothing is entered" {
		t.Errorf("empty: %q", got)
	}
	if got := strings.Join(count(t, Rows{Pools: []models.Pool{{ID: 1}}}).Lines(), "\n"); !strings.Contains(got, "Kept up to date: nothing was asked in this cycle") || strings.Contains(got, "%") {
		t.Errorf("nothing asked: %s", got)
	}
	r := Report{Entered: true, Ended: true, Today: on(t, "2027-03-01"), Cycle: cycle.Of(startDay, on(t, "2027-02-01")),
		Bills: Share{11, 13}, Pools: Share{3, 4}, Dates: Dates{15, 2, 1}, Skipped: 1, Idle: Idle{3, 2}}
	want := `Cycle 25 Jan to 24 Feb
Kept up to date: 14 of 17 (82%)
  Bills: 11 of 13
  Pools: 3 of 4
Payments: 15 on time, 2 late, 1 missed
Pools kept by skipping: 1
Pools with nothing to put in: 3, of which 2 got money or a corrected balance`
	if got := strings.Join(r.Lines(), "\n"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

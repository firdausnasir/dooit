package view

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/bills"
	"app/book"
	"app/cycle"
	"app/models"
	"app/pools"
)

func on(t testing.TB, text string) date.Date {
	t.Helper()
	d, err := date.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// scene is what the screens are made of on a day, with a cycle that starts on day 25.
type scene struct {
	t     testing.TB
	today date.Date
	state *book.State
}

func at(t testing.TB, day string) *scene {
	today := on(t, day)
	return &scene{t, today, &book.State{Today: today, Day: 25, Cycle: cycle.Of(25, today)}}
}

type options func(*models.Bill)

func auto(b *models.Bill)   { b.Pays = models.Itself }
func weekly(b *models.Bill) { b.RepeatUnit = models.Week }
func varies(b *models.Bill) { b.AmountCents = nil }
func yearly(b *models.Bill) { b.RepeatEvery = 12 }
func (s *scene) ends(day string) options {
	return func(b *models.Bill) { b.EndsOn = new(on(s.t, day)) }
}

func (s *scene) bill(name, starts string, with ...options) *scene {
	return s.withDues(name, starts, nil, with...)
}

func (s *scene) withDues(name, starts string, dues []models.Due, with ...options) *scene {
	b := models.Bill{ID: int64(len(s.state.Bills) + 1), Name: name, AmountCents: new(int64(4000)), Pays: models.ByTick, RepeatUnit: models.Month, RepeatEvery: 1, StartsOn: on(s.t, starts), DueDay: on(s.t, starts).Day}
	for _, change := range with {
		change(&b)
	}
	s.state.Bills = append(s.state.Bills, bills.New(b, dues, s.today))
	return s
}

func ticked(t testing.TB, due, day string) models.Due {
	return models.Due{DueOn: on(t, due), Status: models.DuePaid, AmountCents: new(int64(4000)), PaidOn: new(on(t, day)), TickedAt: new(on(t, day).In(cycle.Malaysia).Add(9 * time.Hour)), Batch: new("b1")}
}

func names(rows []BillRow) string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Name)
	}
	return strings.Join(out, " ")
}

func TestHero(t *testing.T) {
	const today = "2026-12-29"
	for _, c := range []struct {
		name  string
		scene *scene
		want  Hero
	}{
		{"no bills", at(t, today), Hero{Kind: "none", Digits: 1, Mood: "calm", Words: [2]string{"No bills yet", "Add the first one"}}},
		{"one left", at(t, today).bill("Rent", "2027-01-01"), Hero{Kind: "left", Count: 1, Digits: 1, Mood: "calm", Words: [2]string{"bill left", "to pay"}, Line: "until 24 Jan"}},
		{"overdue", at(t, today).bill("Rent", "2027-01-01").bill("Water", "2026-12-08"), Hero{Kind: "left", Count: 2, Digits: 1, Mood: "more", Words: [2]string{"bills left", "to pay"}, Lead: "1 overdue", Line: "until 24 Jan"}},
		{"caught up", at(t, today).withDues("Water", "2026-12-08", []models.Due{ticked(t, "2026-12-08", today)}), Hero{Kind: "left", Count: 1, Digits: 1, Mood: "calm", Words: [2]string{"bill left", "to pay"}, Lead: "None overdue", Line: "until 24 Jan"}},
		{"nothing left", at(t, today).bill("Road tax", "2027-03-18", yearly).withDues("Rent", "2027-01-03", []models.Due{ticked(t, "2027-01-03", today)}), Hero{Kind: "nothing", Digits: 1, Mood: "less", Words: [2]string{"Nothing left", "to pay"}, Line: "Next: 3 Feb 2027"}},
		{"no next date", at(t, today).withDues("Fee", "2027-01-03", []models.Due{ticked(t, "2027-01-03", today)}, at(t, today).ends("2027-01-03")), Hero{Kind: "nothing", Digits: 1, Mood: "less", Words: [2]string{"Nothing left", "to pay"}, Line: "until 24 Jan"}},
		{"only automatic", at(t, today).bill("Gym", "2026-12-29", auto), Hero{Kind: "auto", Digits: 1, Mood: "less", Words: [2]string{"Nothing", "to tick"}, Line: "Your bills pay themselves"}},
		{"all ended", at(t, today).bill("Gym", "2026-11-29", auto, at(t, today).ends("2026-12-01")), Hero{Kind: "auto", Digits: 1, Mood: "less", Words: [2]string{"Nothing", "to tick"}}},
	} {
		if got := hero(c.scene.state); got != c.want {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}

// Ten bills, one ticked: the number keeps the size of two digits.
func TestDigits(t *testing.T) {
	s := at(t, "2026-12-29").withDues("Rent", "2027-01-01", []models.Due{ticked(t, "2027-01-01", "2026-12-29")})
	for range 9 {
		s.bill("Water", "2027-01-08")
	}
	if h := hero(s.state); h.Count != 9 || h.Digits != 2 {
		t.Errorf("got %+v", h)
	}
}

func TestRows(t *testing.T) {
	s := at(t, "2026-12-29").
		bill("School bus", "2026-12-20").
		bill("Water", "2026-10-08", varies).
		bill("Rent", "2027-01-01").
		bill("Road tax", "2027-03-18", yearly).
		withDues("Internet", "2026-12-29", []models.Due{ticked(t, "2026-12-29", "2026-12-29")}).
		bill("Gym", "2026-11-29", auto).
		bill("News", "2027-01-02", auto).
		bill("Course", "2026-11-05", auto, at(t, "2026-12-29").ends("2026-12-05"))
	list := Bills(s.state)
	for name, got := range map[string][2]string{
		"overdue": {names(list.Overdue), "Water School bus"},
		"next":    {names(list.Next), "Rent"},
		"ahead":   {names(list.Ahead), "News Gym Internet Road tax"},
		"done":    {names(list.Done), "Gym Internet"},
		"ended":   {names(list.Ended), "Course"},
	} {
		if got[0] != got[1] {
			t.Errorf("%s: got %q, want %q", name, got[0], got[1])
		}
	}
	for _, c := range []struct {
		row                          BillRow
		when, date, day, also, alsoD string
		tick                         string
	}{
		{list.Overdue[0], "3 unpaid since 8 Oct", "", "", "Also due 8 Jan", "Also due 8 Jan", "many"},
		{list.Overdue[1], "Overdue, 20 Dec", "", "", "Also due 20 Jan, MYR 40.00", "Also due 20 Jan", "one"},
		{list.Next[0], "In 3 days", "Fri 1 Jan", "1 Jan", "", "", "one"},
		{list.Ahead[3], "In 2 months", "18 Mar 2027", "18 Mar 2027", "", "", "one"},
		{list.Done[0], "", "Assumed paid today", "Assumed paid today", "", "", ""},
		{list.Ahead[0], "In 4 days", "Sat 2 Jan", "2 Jan", "", "", ""},
		{list.Done[1], "", "Paid today", "Paid today", "", "", ""},
		{list.Ended[0], "", "Ended 5 Dec", "Ended 5 Dec", "", "", ""},
	} {
		r, tick := c.row, ""
		if r.Tick != nil {
			tick = r.Tick.Kind
		}
		if r.When != c.when || r.Date != c.date || r.Day != c.day || r.Also != c.also || r.AlsoDay != c.alsoD || tick != c.tick {
			t.Errorf("%s: got %+v, tick %q", r.Name, r, tick)
		}
	}
	if !list.Ahead[0].Soon || list.Ahead[1].Soon || list.Ahead[3].Soon || list.Next[0].Soon {
		t.Error("only a bill in the next seven days is coming up soon")
	}
	if !list.Ahead[2].Tick.Early || list.Next[0].Tick.Early {
		t.Error("only a bill after this cycle is ticked early")
	}
	if c := list.CatchUp; c == nil || c.Bills != 2 || c.Payments != 4 {
		t.Errorf("catch up: %+v", c)
	}
	if u := list.Done[1].Undo; u == nil || u.URL != "/bills/5/ticks/b1" || u.Method != "delete" {
		t.Errorf("undo: %+v", u)
	}
	if n := list.Done[0].NotPaid; n == nil || n.URL != "/bills/6/dues/2026-12-29/not-paid" || n.Method != "post" {
		t.Errorf("not paid: %+v", n)
	}
}

// A yearly bill that is ticked early is under Done, and its next date is ahead.
func TestYearlyTickedEarly(t *testing.T) {
	tick := []models.Due{ticked(t, "2027-03-18", "2026-12-29")}
	now := Bills(at(t, "2026-12-29").withDues("Road tax", "2027-03-18", tick, yearly).state)
	if len(now.Done) != 1 || now.Done[0].Date != "Paid today" || names(now.Ahead) != "Road tax" || now.Ahead[0].Date != "18 Mar 2028" {
		t.Errorf("this cycle: %+v, ahead %+v", now.Done, now.Ahead)
	}
	after := Bills(at(t, "2027-01-25").withDues("Road tax", "2027-03-18", tick, yearly).state)
	if len(after.Done) != 0 || len(after.Ahead) != 1 || after.Ahead[0].Date != "18 Mar 2028" {
		t.Errorf("next cycle: %+v", after.Ahead)
	}
}

func TestBillStage(t *testing.T) {
	const today = "2026-12-29"
	waiting := []models.Due{{DueOn: on(t, "2026-12-29"), Status: models.DueUnpaid, ByItself: true}}
	for _, c := range []struct {
		name           string
		scene          *scene
		top, big, line string
		buttons        string
	}{
		{"next", at(t, today).bill("A", "2027-01-05"), "Next, Tue 5 Jan", "In 7 days", "MYR 40.00", "tick"},
		{"next, varies", at(t, today).bill("A", "2027-01-05", varies), "Next, Tue 5 Jan", "In 7 days", "The amount varies", "tick"},
		{"one overdue", at(t, today).bill("A", "2026-12-05"), "Due Sat 5 Dec", "Overdue", "MYR 40.00. Next Tue 5 Jan", "tick"},
		{"three overdue", at(t, today).bill("A", "2026-10-08"), "Overdue", "3 unpaid", "8 Oct, 8 Nov and 8 Dec. Next Fri 8 Jan", "tick"},
		{"five overdue", at(t, today).bill("A", "2026-08-08"), "Overdue", "5 unpaid", "8 Aug to 8 Dec. Next Fri 8 Jan", "tick"},
		{"assumed", at(t, today).bill("A", "2026-11-29", auto), "Tue 29 Dec", "Assumed paid", "MYR 40.00. Next Fri 29 Jan", "notPaid"},
		{"not paid", at(t, today).withDues("A", "2026-11-29", waiting, auto), "Next, Tue 29 Dec", "Today", "MYR 40.00", "tick undoNotPaid"},
		{"by itself, to come", at(t, today).bill("A", "2027-01-02", auto), "Next, Sat 2 Jan", "In 4 days", "MYR 40.00. Pays by itself", ""},
		{"ended", at(t, today).bill("A", "2026-11-05", auto, at(t, today).ends("2026-12-28")), "Ended 28 Dec", "Ended", "Last due 5 Dec", ""},
		{"once, paid", at(t, today).withDues("A", "2027-01-01", []models.Due{ticked(t, "2027-01-01", today)}, at(t, today).ends("2027-01-01")), "Due Fri 1 Jan", "Paid", "MYR 40.00. Paid today", ""},
	} {
		page := Bill(c.scene.state, c.scene.state.Bills[0])
		s := page.Stage
		var buttons []string
		for name, there := range map[string]bool{"tick": s.Tick != nil} {
			if there {
				buttons = append(buttons, name)
			}
		}
		if s.NotPaid != nil {
			buttons = append(buttons, "notPaid")
		}
		if s.UndoNotPaid != nil {
			buttons = append(buttons, "undoNotPaid")
		}
		if s.Top != c.top || s.Big != c.big || s.Line != c.line || strings.Join(buttons, " ") != c.buttons {
			t.Errorf("%s: got %q %q %q %q", c.name, s.Top, s.Big, s.Line, buttons)
		}
		if (s.Mood == "more") != strings.Contains(c.name, "overdue") {
			t.Errorf("%s: mood %q", c.name, s.Mood)
		}
	}
}

func TestNoteLink(t *testing.T) {
	for text, want := range map[string]string{
		"https://example.com/pay?a=1":   "https://example.com/pay?a=1",
		"http://example.com":            "http://example.com",
		"HTTPS://Example.com/Pay":       "https://Example.com/Pay",
		"example.com/pay":               "https://example.com/pay",
		"pay.example.com.my":            "https://pay.example.com.my",
		"javascript:alert(1)":           "",
		"JavaScript://example.com/%0A1": "",
		"data:text/html,hi":             "",
		"//example.com":                 "",
		"ask Ali":                       "",
		"ask.Ali":                       "https://ask.Ali",
		"see https://example.com":       "",
		"https://example.com\nhello":    "",
		"https://user:pw@example.com":   "",
		"user@example.com":              "",
		"12.50":                         "",
		"192.168.1.1/pay":               "",
		"https://":                      "",
		"example.com:80":                "https://example.com:80",
	} {
		if got := link(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func (s *scene) pool(name string, goal int64, by string, entries []models.PoolEntry, skips ...models.PoolSkip) *scene {
	p := models.Pool{ID: int64(len(s.state.Pools) + 1), Name: name, Version: 9, CreatedOn: on(s.t, "2026-12-01")}
	if goal > 0 {
		p.GoalCents = &goal
	}
	if by != "" {
		p.ByOn = new(on(s.t, by))
	}
	s.state.Pools = append(s.state.Pools, pools.New(p, entries, skips, 25, s.today))
	return s
}

func entry(t testing.TB, version int, day string, cents int64, kind models.EntryKind) models.PoolEntry {
	return models.PoolEntry{ID: int64(version), Kind: kind, Cents: cents, Opening: version == 1, OnDay: on(t, day), MadeAt: on(t, day).In(cycle.Malaysia).Add(time.Duration(version) * time.Minute), MadeVersion: version}
}

func TestPools(t *testing.T) {
	const today = "2026-12-29"
	start := entry(t, 1, "2026-12-01", 60000, models.Correction)
	put := func(cents int64) []models.PoolEntry {
		return []models.PoolEntry{start, entry(t, 2, today, cents, models.PutIn)}
	}
	only := []models.PoolEntry{start}
	skip := models.PoolSkip{ID: 5, OnDay: on(t, today), MadeAt: on(t, today).In(cycle.Malaysia).Add(time.Hour), MadeVersion: 3}
	// 600.00 of 2,000.00 with 7 cycles left asks for 200.00.
	const goal, by = 200000, "2027-07-20"
	for _, c := range []struct {
		name                       string
		scene                      *scene
		state, says, asks          string
		flag, top, money, word, li string
		skipLabel                  string
	}{
		{"put", at(t, today).pool("A", goal, by, only), "put", "", "200.00", "", "To put in this cycle", "200.00", "", "7 cycles left, by 20 Jul 2027", "Skip this cycle"},
		{"a part", at(t, today).pool("A", goal, by, put(15000)), "put", "", "50.00", "", "Still to put in this cycle", "50.00", "", "MYR 150.00 is in. 7 cycles left, by 20 Jul 2027", "Skip the rest"},
		{"done", at(t, today).pool("A", goal, by, put(20000)), "done", "Done for this cycle", "", "", "This cycle", "", "Done", "MYR 200.00 is in. 6 more cycles, by 20 Jul 2027", ""},
		{"skipped", at(t, today).pool("A", goal, by, only, skip), "skipped", "Skipped this cycle", "", "", "This cycle", "", "Skipped", "Next cycle: MYR 233.34. 6 more cycles, by 20 Jul 2027", ""},
		{"rest skipped", at(t, today).pool("A", goal, by, put(15000), skip), "skipped", "Skipped this cycle", "", "", "This cycle", "", "Skipped", "MYR 150.00 is in. Next cycle: MYR 208.34. 6 more cycles, by 20 Jul 2027", ""},
		{"skipped in the last cycle", at(t, today).pool("A", goal, "2027-01-20", only, skip), "skipped", "Skipped this cycle", "", "", "This cycle", "", "Skipped", "Nothing put in. Last cycle, by 20 Jan", ""},
		{"reached", at(t, today).pool("A", 60000, by, only), "reached", "Goal reached", "", "", "This pool", "", "Goal reached", "MYR 600.00 is in it", ""},
		{"no goal", at(t, today).pool("A", 0, "", only), "no-goal", "No goal", "", "", "In it now", "600.00", "", "No goal", ""},
		{"no date", at(t, today).pool("A", goal, "", only), "no-date", "MYR 1,400.00 to go", "", "", "To go", "1,400.00", "", "No date", ""},
		{"passed", at(t, today).pool("A", goal, "2026-12-20", only), "passed", "MYR 1,400.00 to go", "", "Date passed", "20 Dec", "1,400.00", "", "to go", ""},
	} {
		page := Pool(c.scene.state, c.scene.state.Pools[0])
		text := func(p *string) string {
			if p == nil {
				return ""
			}
			return *p
		}
		s := page.Stage
		if r := page.Row; string(r.State) != c.state || r.Says != c.says || text(r.Asks) != c.asks {
			t.Errorf("%s: row %q %q %q", c.name, r.State, r.Says, text(r.Asks))
		}
		if s.Flag != c.flag || s.Top != c.top || text(s.Money) != c.money || s.Word != c.word || s.Line != c.li || page.SkipLabel != c.skipLabel {
			t.Errorf("%s: stage %+v money %q skip %q", c.name, s, text(s.Money), page.SkipLabel)
		}
		if (page.UndoSkip != nil) != (c.state == "skipped") {
			t.Errorf("%s: undo skip %+v", c.name, page.UndoSkip)
		}
	}
}

func TestPoolCycles(t *testing.T) {
	s := at(t, "2026-12-29").pool("A", 0, "", []models.PoolEntry{
		entry(t, 1, "2026-10-01", 60000, models.Correction), entry(t, 2, "2026-11-02", 20000, models.PutIn),
		entry(t, 3, "2026-11-03", -10000, models.Correction), entry(t, 4, "2026-12-29", 5000, models.PutIn),
	}, models.PoolSkip{ID: 6, OnDay: on(t, "2026-12-29"), MadeAt: on(t, "2026-12-29").In(cycle.Malaysia).Add(4 * time.Minute), MadeVersion: 4})
	page := Pool(s.state, s.state.Pools[0])
	var got []string
	for _, c := range page.Cycles {
		got = append(got, c.Span+" | "+c.Balance+" | "+c.Text)
		for _, e := range c.Entries {
			line := "  " + e.Kind + " | " + e.Text + " | " + e.Day
			if e.Change != nil {
				line += " | " + e.Change.URL + " " + e.Change.Amount
			}
			if e.Remove != nil {
				line += " | " + e.Remove.URL
			}
			got = append(got, line)
		}
	}
	want := `25 Dec to now | 750.00 | MYR 50.00 put in. The rest is skipped
  skip | The rest | skipped today | /pools/1/skips/6
  amount | MYR 50.00 | today | /pools/1/amounts/4 50.00 | /pools/1/amounts/4
25 Nov to 24 Dec | 700.00 | Nothing put in
25 Oct to 24 Nov | 700.00 | MYR 200.00 put in. Corrected, MYR 100.00 less
  correction | Corrected, MYR 100.00 less | 3 Nov | /pools/1/corrections/3
  amount | MYR 200.00 | 2 Nov
25 Sep to 24 Oct | 600.00 | Started with MYR 600.00
  opening | Started with MYR 600.00 | 1 Oct`
	if text := strings.Join(got, "\n"); text != want {
		t.Errorf("got\n%s\nwant\n%s", text, want)
	}
	if page.Deletes != "A and 2 amounts" {
		t.Errorf("deletes: %q", page.Deletes)
	}
}

// The interface reads every list without asking whether it is there.
func TestListsAreNeverNull(t *testing.T) {
	s := at(t, "2026-12-29").bill("Rent", "2027-01-01").pool("A", 0, "", nil).state
	for name, props := range map[string]any{"savings": SavingsOf(s), "bills": Bills(s), "bill": Bill(s, s.Bills[0]), "form": BillFormOf(s, nil), "pools": Pools(s), "pool": Pool(s, s.Pools[0]), "settings": Settings(s)} {
		text, err := json.Marshal(props)
		if err != nil {
			t.Fatal(err)
		}
		for _, list := range []string{"overdue", "next", "ahead", "done", "ended", "payments", "ask", "others", "closed", "cycles", "entries", "rows", "days", "dates", "groups"} {
			if strings.Contains(string(text), `"`+list+`":null`) {
				t.Errorf("%s: %s is null", name, list)
			}
		}
	}
}

package feature_test

import (
	"context"
	"math/rand/v2"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/pools"
	"app/tests"
	"app/view"
)

func poolNames(list []view.PoolRow) string {
	names := make([]string, len(list))
	for i, p := range list {
		names[i] = p.Name
	}
	return strings.Join(names, ", ")
}

// put sends an amount as the screen does, with what it saw of the pool.
func put(t testing.TB, client *laraveltest.Client, id int64, amount string, rest bool) view.Toast {
	t.Helper()
	return saved(t, client, http.MethodPost, poolPath(id)+"/amounts", fields{"amount": amount, "rest": rest, "seen": poolPage(client, id).Row.Seen})
}

func correct(t testing.TB, client *laraveltest.Client, id int64, balance string) view.Toast {
	t.Helper()
	return saved(t, client, http.MethodPost, poolPath(id)+"/corrections", fields{"balance": balance, "seen": poolPage(client, id).Row.Seen})
}

func skip(t testing.TB, client *laraveltest.Client, id int64) view.Toast {
	t.Helper()
	return saved(t, client, http.MethodPost, poolPath(id)+"/skips", fields{"seen": poolPage(client, id).Row.Seen})
}

func TestPoolWithOnlyAName(t *testing.T) {
	client := at(t, today)
	id := addPool(t, client, "Emergency fund", "", "", "")
	row := poolsList(client).Others[0]
	if row.State != pools.NoGoal || row.Balance != "0.00" || row.Fill != nil || row.Goal != nil || row.Asks != nil || row.Says != "No goal" || row.Updated != "today" {
		t.Errorf("row = %+v", row)
	}
	same(t, put(t, client, id, "250", false), "MYR 250.00 is in Emergency fund. / It has MYR 250.00 now")
	if h := home(client); h.Savings.Kind != "quiet" || h.Savings.Total != nil || h.Savings.More != 1 || h.Hero.Kind != "none" {
		t.Errorf("home = %+v", h)
	}
}

// 500.00 of 1,200.00 with 7 cycles left asks for 100.00.
func holiday(t testing.TB, client *laraveltest.Client) int64 {
	t.Helper()
	return addPool(t, client, "Holiday", "500", "1,200", "2027-07-20")
}

func TestOneTap(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	addPool(t, client, "Raya", "", "300", "2027-03-05")
	before := home(client).Savings
	if before.Kind != "ask" || text(before.Total) != "200.00" || before.Pools != 2 || poolNames(before.Rows) != "Raya, Holiday" {
		t.Fatalf("before: %+v", before)
	}
	row := before.Rows[1]
	toast := saved(t, client, http.MethodPost, poolPath(id)+"/amounts", fields{"amount": *row.Asks, "rest": false, "seen": row.Seen})
	same(t, toast, "MYR 100.00 is in Holiday. / Done for this cycle")
	list := poolsList(client)
	if text(list.Total) != "100.00" || poolNames(list.Ask) != "Raya" || list.Others[0].Balance != "600.00" || list.Others[0].Says != "Done for this cycle" || list.Others[0].Updated != "today" {
		t.Errorf("after: %+v", list)
	}
	same(t, press(t, client, toast.Undo), "Undone. / Holiday has MYR 500.00")
	if after := home(client).Savings; text(after.Total) != "200.00" || after.Rows[1].Balance != "500.00" || text(after.Rows[1].Asks) != "100.00" {
		t.Errorf("after Undo: %+v", after)
	}
	same(t, press(t, client, toast.Undo), "Undone. / Holiday has MYR 500.00")
	client.AssertDatabaseCount("pool_entries", 3) // two balances to start with, and the amount that is gone
}

func TestLessAndMore(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	same(t, put(t, client, id, "60", false), "MYR 60.00 is in Holiday. / It still asks for MYR 40.00")
	if row := poolsList(client).Ask[0]; text(row.Asks) != "40.00" || row.PartIn != "MYR 60.00 is in" || row.Cycles != "7 cycles left" {
		t.Errorf("a part: %+v", row)
	}
	toast := put(t, client, id, "10", true)
	same(t, toast, "MYR 10.00 is in Holiday. / Next cycle: MYR 105.00")
	client.AssertDatabaseCount("pool_skips", 1)
	if h := home(client).Savings; h.Kind != "done" || h.Total != nil || len(h.Rows) != 0 || h.More != 1 {
		t.Errorf("skipped: %+v", h)
	}
	press(t, client, toast.Undo)
	if p := poolPage(client, id); p.Row.Balance != "560.00" || text(p.Row.Asks) != "40.00" || p.UndoSkip != nil {
		t.Errorf("one Undo takes both back: %+v", p.Row)
	}
	same(t, put(t, client, id, "340", false), "MYR 340.00 is in Holiday. / Done for this cycle")
	if p := poolPage(client, id); p.Row.Balance != "900.00" || p.Row.State != pools.Done {
		t.Errorf("more: %+v", p.Row)
	}
	same(t, put(t, client, id, "300", false), "MYR 300.00 is in Holiday. / Goal reached")
}

func TestRestIsRefused(t *testing.T) {
	client := at(t, today)
	id, other := holiday(t, client), addPool(t, client, "Emergency fund", "", "", "")
	for _, c := range []struct {
		pool         int64
		amount, want string
	}{
		{id, "0.00", "More than 0.00. For nothing, skip this cycle."},
		{id, "100", "This is all that is asked for this cycle."},
		{id, "100.01", "This is all that is asked for this cycle."},
		{other, "50", "This is all that is asked for this cycle."},
		{other, "0", "More than 0.00."},
	} {
		body := fields{"amount": c.amount, "rest": true, "seen": poolPage(client, c.pool).Row.Seen}
		if got := refused(t, client, http.MethodPost, poolPath(c.pool)+"/amounts", body, "amount"); got != c.want {
			t.Errorf("%s: %q", c.amount, got)
		}
	}
	refused(t, client, http.MethodPost, poolPath(other)+"/skips", fields{"seen": poolPage(client, other).Row.Seen}, "problem")
}

func entriesOf(page view.PoolPage) map[string]view.PoolEntry {
	out := map[string]view.PoolEntry{}
	for _, e := range page.Cycles[0].Entries {
		if _, has := out[e.Kind]; !has {
			out[e.Kind] = e // the newest
		}
	}
	return out
}

func TestRemoveOneOfTheTwo(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	put(t, client, id, "60", true)
	all := entriesOf(poolPage(client, id))
	same(t, press(t, client, all["amount"].Remove), "MYR 60.00 is out of Holiday.")
	if p := poolPage(client, id); p.Row.Balance != "500.00" || p.Row.State != pools.Skipped {
		t.Errorf("the skip is gone too: %+v", p.Row)
	}
	press(t, client, entriesOf(poolPage(client, id))["skip"].Remove)

	put(t, client, id, "60", true)
	same(t, press(t, client, poolPage(client, id).UndoSkip), "Holiday asks for MYR 40.00 again.")
	if p := poolPage(client, id); p.Row.Balance != "560.00" || p.Row.State != pools.Put {
		t.Errorf("the amount is gone too: %+v", p.Row)
	}
	same(t, skip(t, client, id), "Holiday is skipped. / Next cycle: MYR 106.67")
}

func TestSkip(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	toast := skip(t, client, id)
	same(t, toast, "Holiday is skipped. / Next cycle: MYR 116.67")
	if p := poolPage(client, id); p.Row.Balance != "500.00" || p.Row.Asks != nil || p.Row.Says != "Skipped this cycle" {
		t.Errorf("skipped: %+v", p.Row)
	}
	travel(t, client, "2027-01-29")
	if p := poolPage(client, id); text(p.Row.Asks) != "116.67" || p.Cycles[1].Text != "Started with MYR 500.00. Skipped" {
		t.Errorf("next cycle: %+v %+v", p.Row, p.Cycles[1])
	}
	travel(t, client, today)
	press(t, client, toast.Undo)
	if p := poolPage(client, id); text(p.Row.Asks) != "100.00" {
		t.Errorf("after Undo: %+v", p.Row)
	}
}

// No cycle is left to ask for more, so the message names no amount.
func TestSkipInTheLastCycle(t *testing.T) {
	client := at(t, today)
	id := addPool(t, client, "Raya", "", "300", today)
	same(t, skip(t, client, id), "Raya is skipped. / No money recorded this cycle")
	press(t, client, poolPage(client, id).UndoSkip)
	same(t, put(t, client, id, "60", true), "MYR 60.00 is in Raya. / That is all for this cycle")
}

func TestAmountsThatAreRefused(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	for typed, want := range map[string]string{"0.00": "More than 0.00. For nothing, skip this cycle.", "": "Enter an amount.", "ten": "Only numbers, like 12.35.", "-5": "An amount cannot have a minus."} {
		if got := refused(t, client, http.MethodPost, poolPath(id)+"/amounts", fields{"amount": typed, "rest": false, "seen": poolPage(client, id).Row.Seen}, "amount"); got != want {
			t.Errorf("%q: %q", typed, got)
		}
	}
	refused(t, client, http.MethodPost, poolPath(id)+"/amounts", fields{"amount": "5", "rest": false, "seen": "x"}, "problem")
	refused(t, client, http.MethodPost, poolPath(id)+"/corrections", fields{"balance": "", "seen": poolPage(client, id).Row.Seen}, "balance")
	refused(t, client, http.MethodPost, poolPath(id)+"/corrections", fields{"balance": "-1", "seen": poolPage(client, id).Row.Seen}, "balance")
}

func TestCorrectBalance(t *testing.T) {
	client := at(t, "2026-12-26")
	id := holiday(t, client)
	put(t, client, id, "30", false)
	travel(t, client, today)
	toast := correct(t, client, id, "430")
	same(t, toast, "Holiday is now MYR 430.00.")
	page := poolPage(client, id)
	all := entriesOf(page)
	if e := all["correction"]; e.Text != "Corrected, MYR 100.00 less" || e.Remove == nil || e.Change != nil {
		t.Errorf("correction = %+v", e)
	}
	if e := all["amount"]; e.Change != nil || e.Remove != nil {
		t.Errorf("an amount before it can be changed: %+v", e)
	}
	if e := all["opening"]; e.Remove != nil || e.Text != "Started with MYR 500.00" {
		t.Errorf("opening = %+v", e)
	}
	// The balance at the start of the cycle was 400.00, so it asks for more.
	if page.Row.Updated != "today" || text(page.Row.Asks) != "84.29" || page.Cycles[0].Text != "Started with MYR 500.00. MYR 30.00 put in. Corrected, MYR 100.00 less" {
		t.Errorf("page = %+v %q", page.Row, page.Cycles[0].Text)
	}
	if got := refused(t, client, http.MethodDelete, poolPath(id)+"/amounts/2", nil, "problem"); got != "A corrected balance covers this amount. Correct the balance again" {
		t.Errorf("remove a covered amount: %q", got)
	}
	refused(t, client, http.MethodPatch, poolPath(id)+"/amounts/2", fields{"amount": "20", "seen": page.Row.Seen}, "problem")
	refused(t, client, http.MethodDelete, poolPath(id)+"/corrections/1", nil, "problem")

	same(t, correct(t, client, id, "430.00"), "Holiday is now MYR 430.00.") // checked, and the same
	refused(t, client, http.MethodDelete, poolPath(id)+"/corrections/3", nil, "problem")
	press(t, client, entriesOf(poolPage(client, id))["correction"].Remove)
	same(t, press(t, client, entriesOf(poolPage(client, id))["correction"].Remove), "Holiday is now MYR 530.00.")
	if row := poolPage(client, id).Row; row.Updated != "26 Dec" {
		t.Errorf("updated = %q", row.Updated)
	}
}

func TestChangeAnAmount(t *testing.T) {
	client := at(t, "2026-12-26")
	id := holiday(t, client)
	put(t, client, id, "60", false)
	travel(t, client, today)
	page := poolPage(client, id)
	change := entriesOf(page)["amount"].Change
	toast := saved(t, client, http.MethodPatch, change.URL, fields{"amount": "80", "seen": page.Row.Seen})
	same(t, toast, "Holiday has MYR 580.00 now.")
	if e := entriesOf(poolPage(client, id))["amount"]; e.Text != "MYR 80.00" || e.Day != "26 Dec" {
		t.Errorf("entry = %+v", e)
	}
	// The same press again.
	same(t, saved(t, client, http.MethodPatch, change.URL, fields{"amount": "80", "seen": page.Row.Seen}), "Holiday has MYR 580.00 now.")
	press(t, client, toast.Undo)
	if p := poolPage(client, id); p.Row.Balance != "560.00" || entriesOf(p)["amount"].Text != "MYR 60.00" {
		t.Errorf("after Undo: %+v", p.Row)
	}
	refused(t, client, http.MethodPatch, poolPath(id)+"/amounts/99", fields{"amount": "80", "seen": poolPage(client, id).Row.Seen}, "problem")
	refused(t, client, http.MethodDelete, poolPath(id)+"/amounts/99", nil, "problem")
}

func TestTappedTwice(t *testing.T) {
	client := onDisk(t)
	id := holiday(t, client)
	row := poolPage(client, id).Row
	body := fields{"amount": *row.Asks, "rest": false, "seen": row.Seen}
	toasts := together(t, client, poolPath(id)+"/amounts", body)
	client.AssertDatabaseCount("pool_entries", 2)
	for _, toast := range toasts {
		same(t, toast, "MYR 100.00 is in Holiday. / Done for this cycle")
	}
	press(t, client, toasts[5].Undo)
	if p := poolPage(client, id); p.Row.Balance != "500.00" {
		t.Errorf("after Undo: %+v", p.Row)
	}

	row = poolPage(client, id).Row
	together(t, client, poolPath(id)+"/amounts", fields{"amount": "30", "rest": true, "seen": row.Seen})
	client.AssertDatabaseCount("pool_skips", 1)
	if p := poolPage(client, id); p.Row.Balance != "530.00" || p.Row.State != pools.Skipped {
		t.Errorf("with the rest: %+v", p.Row)
	}

	form := fields{"name": "Raya", "balance": "10", "goal": "", "by": "", "key": formKey()}
	together(t, client, "/pools", form)
	client.AssertDatabaseCount("pools", 2)
	form["balance"] = "11"
	refused(t, client, http.MethodPost, "/pools", form, "problem")
}

func TestChangedOnAnotherScreen(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	old := poolPage(client, id).Row.Seen
	put(t, client, id, "60", false)
	for _, body := range []fields{{"amount": "70", "rest": false, "seen": old}, {"amount": "60", "rest": true, "seen": old}} {
		if got := refused(t, client, http.MethodPost, poolPath(id)+"/amounts", body, "changed"); got != "This pool has changed. Check the amount" {
			t.Errorf("got %q", got)
		}
	}
	// The page comes back with the new numbers.
	send(client, "/pools", http.MethodPost, poolPath(id)+"/amounts", fields{"amount": "70", "rest": false, "seen": old}).
		AssertInertia("Pools/Index").AssertProp("list.ask.0.asks", "40.00").AssertProp("list.ask.0.balance", "560.00")
	refused(t, client, http.MethodPost, poolPath(id)+"/skips", fields{"seen": old}, "changed")
	refused(t, client, http.MethodPost, poolPath(id)+"/corrections", fields{"balance": "5", "seen": old}, "changed")

	// A screen from the cycle before, although nothing changed since.
	seen := poolPage(client, id).Row.Seen
	travel(t, client, "2027-01-25")
	refused(t, client, http.MethodPost, poolPath(id)+"/amounts", fields{"amount": "40", "rest": false, "seen": seen}, "changed")
}

// An amount and the skip that comes with it are both saved, or neither is.
func TestBothOrNeither(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	row := poolPage(client, id).Row
	before := rows(t, client)
	if _, err := db.Exec(client.Context(), `CREATE TRIGGER no_skips BEFORE INSERT ON pool_skips BEGIN SELECT RAISE(ABORT, 'no'); END`); err != nil {
		t.Fatal(err)
	}
	send(client, "/pools", http.MethodPost, poolPath(id)+"/amounts", fields{"amount": "60", "rest": true, "seen": row.Seen}).AssertInternalServerError()
	if after := rows(t, client); after != before {
		t.Error("the amount was saved without its skip")
	}
	if p := poolPage(client, id); p.Row.Balance != "500.00" || p.Row.Seen != row.Seen {
		t.Errorf("row = %+v", p.Row)
	}
}

func TestClose(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	put(t, client, id, "60", false)
	toast := saved(t, client, http.MethodPost, poolPath(id)+"/closing", nil)
	same(t, toast, "Holiday is closed, with MYR 560.00 in it.")
	list := poolsList(client)
	if len(list.Ask)+len(list.Others) != 0 || list.Total != nil || list.Closed[0].Closed != "Closed 29 Dec with MYR 560.00" {
		t.Errorf("list = %+v", list)
	}
	if h := home(client).Savings; h.Kind != "quiet" || h.More != 0 {
		t.Errorf("home = %+v", h)
	}
	page := poolPage(client, id)
	if e := entriesOf(page)["amount"]; e.Change != nil || e.Remove != nil {
		t.Errorf("a closed pool can be changed: %+v", e)
	}
	refused(t, client, http.MethodPost, poolPath(id)+"/amounts", fields{"amount": "5", "rest": false, "seen": page.Row.Seen}, "problem")
	refused(t, client, http.MethodPost, poolPath(id)+"/corrections", fields{"balance": "5", "seen": page.Row.Seen}, "problem")
	refused(t, client, http.MethodPost, poolPath(id)+"/skips", fields{"seen": page.Row.Seen}, "problem")
	saved(t, client, http.MethodPost, poolPath(id)+"/closing", nil) // the second time changes nothing

	opened := press(t, client, toast.Undo)
	same(t, opened, "Holiday is open again.")
	if p := poolPage(client, id); p.Row.State != pools.Put || p.Row.Balance != "560.00" || len(p.Cycles[0].Entries) != 2 || text(p.Row.Goal) != "1,200.00" {
		t.Errorf("open again: %+v", p.Row)
	}
	press(t, client, opened.Undo)
	if len(poolsList(client).Closed) != 1 {
		t.Error("Undo of reopening does not close it")
	}
}

func TestUndoAfterAnotherChange(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	toast := put(t, client, id, "60", false)
	put(t, client, id, "10", false)
	if got := refused(t, client, toastMethod(toast), toast.Undo.URL, nil, "changed"); got == "" {
		t.Error("the Undo is not refused")
	}
	if p := poolPage(client, id); p.Row.Balance != "570.00" {
		t.Errorf("row = %+v", p.Row)
	}
	refused(t, client, http.MethodDelete, poolPath(id)+"/changes/99", nil, "changed")
	refused(t, client, http.MethodDelete, "/pools/99/changes/1", nil, "problem")

	fresh := addPool(t, client, "Camera", "500.00", "", "")
	refused(t, client, http.MethodDelete, poolPath(fresh)+"/changes/1", nil, "problem") // the first balance
}

func toastMethod(toast view.Toast) string { return strings.ToUpper(toast.Undo.Method) }

func TestPoolForm(t *testing.T) {
	client := at(t, today)
	good := fields{"name": "Raya", "balance": "", "goal": "300", "by": "2027-03-05", "key": formKey()}
	with := func(key, value string) fields {
		f := fields{}
		for k, v := range good {
			f[k] = v
		}
		f[key] = value
		return f
	}
	for _, c := range []struct{ field, value, want string }{
		{"name", "", "Give it a name."},
		{"balance", "x", "Only numbers, like 12.35."},
		{"goal", "0", "A goal is more than 0.00."},
		{"by", "2026-12-28", "Pick a date from today on."},
		{"by", "soon", "Pick a date."},
		{"by", "2076-12-30", "Pick a date up to 29 Dec 2076."},
	} {
		if got := refused(t, client, http.MethodPost, "/pools", with(c.field, c.value), c.field); got != c.want {
			t.Errorf("%s %q: %q", c.field, c.value, got)
		}
	}
	id := holiday(t, client)
	form := client.Get(poolPath(id) + "/edit").AssertInertia("Pools/Form").Prop[view.PoolForm]("form")
	if form.Fields != (view.PoolFields{Name: "Holiday", Goal: "1,200.00", By: "2027-07-20"}) || *form.ID != id || form.Deletes != "Holiday" || form.Today != today {
		t.Errorf("form = %+v", form)
	}
	client.AssertDatabaseHas("pools", db.Values{"id": id, "by_on": "2027-07-20"})
	send(client, poolPath(id)+"/edit", http.MethodPut, poolPath(id), fields{"name": "Trip", "goal": "1200", "by": "2027-08-20"}).
		AssertInertia("Pools/Show").AssertProp("pool.row.cycles", "8 cycles left").AssertProp("pool.stage.line", "8 cycles left, by 20 Aug 2027")
	client.AssertDatabaseCount("pool_plans", 2)
	if got := refused(t, client, http.MethodPut, poolPath(id), fields{"name": "Trip", "goal": "1200", "by": "2026-12-28"}, "by"); got != "Pick a date from today on." {
		t.Errorf("a date that passed: %q", got)
	}
	// After its date, the name can still change by itself.
	travel(t, client, "2027-08-25")
	send(client, poolPath(id)+"/edit", http.MethodPut, poolPath(id), fields{"name": "Long trip", "goal": "1200", "by": "2027-08-20"}).
		AssertInertia("Pools/Show").AssertProp("pool.row.state", "passed").AssertProp("pool.stage.flag", "Date passed").AssertProp("pool.row.says", "MYR 700.00 to go")
	client.AssertDatabaseCount("pool_plans", 2)
	send(client, poolPath(id)+"/edit", http.MethodDelete, poolPath(id), nil).AssertInertia("Pools/Index").AssertFlash("toast.strong", "Long trip")
	client.AssertDatabaseEmpty("pools").AssertDatabaseEmpty("pool_entries").AssertDatabaseEmpty("pool_plans")
	client.Get(poolPath(id)).AssertNotFound()
}

func TestPoolHint(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	put(t, client, id, "60", false)
	for query, want := range map[string]view.PoolHint{
		"balance=&goal=1200&by=2027-11-30":    {Cycles: "12 cycles, with this one", Amount: "100.00", Text: "in each cycle"},
		"balance=600&goal=1200&by=2027-01-05": {Cycles: "This cycle only", Amount: "600.00", Text: "to put in"},
		"goal=1200&by=2027-07-20&pool=1":      {Cycles: "7 cycles, with this one", Amount: "100.00", Text: "in each cycle"},
		"goal=1200&by=2027-01-24":             {Cycles: "This cycle only", Amount: "1,200.00", Text: "to put in"}, // the last day of this cycle
		"goal=1200&by=2027-01-25":             {Cycles: "2 cycles, with this one", Amount: "600.00", Text: "in each cycle"},
		"by=2027-11-30":                       {Cycles: "12 cycles, with this one"},
		"goal=0&by=2027-11-30":                {Cycles: "12 cycles, with this one"},
		"balance=x&goal=1200&by=2027-11-30":   {Cycles: "12 cycles, with this one"},
		"balance=100&goal=100&by=2027-11-30":  {Cycles: "12 cycles, with this one"},
		"goal=100&by=2026-12-28":              {},
		"goal=100&by=soon":                    {},
		"goal=100":                            {},
		"":                                    {},
	} {
		if got := client.Get("/api/pool-hint?" + query).AssertOK().JSON[view.PoolHint](); got != want {
			t.Errorf("%q: %+v", query, got)
		}
	}
}

// Whatever he does, the balance is what a second count next to it says, and is never
// below zero.
func TestBalanceAfterRandomChanges(t *testing.T) {
	client := at(t, today)
	id := holiday(t, client)
	random := rand.New(rand.NewPCG(1, 2))
	write := func(change func(ctx context.Context) error) error {
		return tests.Services(client).Book.Write(client.Context(), change)
	}
	want, before, version, done := int64(50000), int64(0), 0, 0
	for step := range 200 {
		p := poolOf(t, client, id)
		var c pools.Change
		next := want
		err := write(func(ctx context.Context) (err error) {
			cents := random.Int64N(50000) + 1
			var of models.PoolEntry
			if n := len(p.Entries); n > 0 {
				of = p.Entries[random.IntN(n)]
			}
			switch random.IntN(5) {
			case 0, 1:
				next += cents
				c, err = pools.PutIn(ctx, id, cents, false, p.Seen())
			case 2:
				next = cents - 1
				c, err = pools.CorrectTo(ctx, id, cents-1, p.Seen())
			case 3:
				next += cents - of.Cents
				c, err = pools.ChangeAmount(ctx, id, of.ID, cents, p.Seen())
			case 4:
				next -= of.Cents
				c, _, err = pools.Remove(ctx, id, of.ID, of.Kind)
			}
			return err
		})
		if err == nil {
			want, before, version, done = next, want, c.Version, done+1
		}
		if err == nil && random.IntN(3) == 0 {
			if err := write(func(ctx context.Context) error { _, err := pools.UndoChange(ctx, id, version); return err }); err != nil {
				t.Fatalf("step %d: %v", step, err)
			}
			want = before
		}
		sum, err := db.SelectOne[int64](client.Context(), "SELECT sum(cents) FROM pool_entries WHERE gone_at IS NULL")
		if err != nil {
			t.Fatal(err)
		}
		if got := poolOf(t, client, id).Balance; got != want || got != sum || got < 0 {
			t.Fatalf("step %d: the balance is %d, the rows have %d, want %d", step, got, sum, want)
		}
	}
	if done < 100 {
		t.Errorf("only %d changes were allowed, which proves little", done)
	}
}

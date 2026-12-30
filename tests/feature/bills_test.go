package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/bills"
	"app/tests"
	"app/view"
)

func rowNames(list []view.BillRow) string {
	names := make([]string, len(list))
	for i, r := range list {
		names[i] = r.Name
	}
	return strings.Join(names, ", ")
}

func text(p *string) string {
	if p == nil {
		return "-"
	}
	return *p
}

// The number on Home is the number of rows in Left to pay.
func TestCountOnHome(t *testing.T) {
	client := at(t, today)
	addBill(t, client, "Water", "2026-10-08", nil)
	addBill(t, client, "Rent", "2027-01-01", nil)
	addBill(t, client, "Road tax", "2027-03-18", fields{"repeat": "year"})
	gym := addBill(t, client, "Gym", today, fields{"pays": "auto"})
	press(t, client, billPage(client, gym).Stage.NotPaid)

	h, list := home(client), billsList(client)
	if h.Hero.Count != 3 || h.Hero.Count != len(list.Overdue)+len(list.Next) || h.Hero != list.Hero {
		t.Errorf("Home says %d, and Bills has %d + %d", h.Hero.Count, len(list.Overdue), len(list.Next))
	}
	if h.Hero.Lead != "1 overdue" || h.Hero.Mood != "more" {
		t.Errorf("hero = %+v", h.Hero)
	}
}

func TestTickAndUndo(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Internet", today, fields{"amount": "129.00"})
	addBill(t, client, "Rent", "2027-01-01", fields{"amount": "1,450.00"})
	before := home(client)
	if before.Hero.Count != 2 || text(before.Left.Sum) != "1,579.00" {
		t.Fatalf("before: %+v %s", before.Hero, text(before.Left.Sum))
	}

	toast := tick(t, client, id, today)
	same(t, toast, "Internet is paid. / MYR 129.00, today")
	client.AssertDatabaseHas("dues", db.Values{"bill_id": id, "due_on": today, "status": "paid", "amount_cents": 12900, "currency": "MYR", "paid_on": today, "by_itself": false})
	if h := home(client); h.Hero.Count != 1 || text(h.Left.Sum) != "1,450.00" {
		t.Errorf("after: %+v %s", h.Hero, text(h.Left.Sum))
	}

	same(t, press(t, client, toast.Undo), "Undone. / Internet is left to pay")
	if h := home(client); h.Hero != before.Hero || text(h.Left.Sum) != "1,579.00" {
		t.Errorf("after Undo: %+v %s", h.Hero, text(h.Left.Sum))
	}
	client.AssertDatabaseEmpty("dues")
	same(t, press(t, client, toast.Undo), "Undone. / It was undone already")
}

// A bill that is ticked stays under Done until the cycle ends, and its next date is ahead.
func TestPaidUntilTheCycleEnds(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Rent", "2027-01-01", nil)
	tick(t, client, id, "2027-01-01")
	for _, day := range []string{today, "2027-01-24"} {
		travel(t, client, day)
		list := billsList(client)
		if rowNames(list.Done) != "Rent" || len(list.Next) != 0 || rowNames(list.Ahead) != "Rent" || list.Done[0].Undo == nil {
			t.Errorf("%s: done %q, next %q, ahead %q", day, rowNames(list.Done), rowNames(list.Next), rowNames(list.Ahead))
		}
	}
	travel(t, client, "2027-01-25")
	if list := billsList(client); rowNames(list.Next) != "Rent" || list.Next[0].Date != "Mon 1 Feb" || len(list.Done) != 0 {
		t.Errorf("next cycle: next %+v, done %q", list.Next, rowNames(list.Done))
	}
	// Now on Bill, where the Undo stays.
	if page := billPage(client, id); len(page.Payments) != 1 || page.Payments[0].Undo == nil || page.Payments[0].Text != "Paid 29 Dec" {
		t.Errorf("payments: %+v", page.Payments)
	}
}

func TestVaryingBill(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Electricity", "2026-11-05", fields{"amount": ""})
	pay := func(due string, amount any) view.Toast {
		t.Helper()
		return saved(t, client, http.MethodPost, "/ticks", fields{"dates": []fields{{"bill": id, "due": due, "amount": amount}}, "paidOn": "today"})
	}
	same(t, pay("2026-11-05", "143.20"), "Electricity is paid. / MYR 143.20, today")
	same(t, pay("2026-12-05", ""), "Electricity is paid. / No amount, today")
	client.AssertDatabaseHas("dues", db.Values{"due_on": "2026-12-05", "status": "paid", "amount_cents": nil})

	row := billsList(client).Next[0]
	if row.Amount != nil || row.Tick.Kind != "ask" || row.Tick.Last != "143.20" || row.Tick.Dates[0].Amount != "" {
		t.Errorf("row = %+v, tick %+v", row, row.Tick)
	}
	if h := home(client); h.Left.Sum != nil || h.Left.Vary != "1 that varies" {
		t.Errorf("the hint was added up: %+v", h.Left)
	}
	pay("2027-01-05", "0.00")
	client.AssertDatabaseHas("dues", db.Values{"due_on": "2027-01-05", "amount_cents": 0})
	for typed, want := range map[string]string{"12a": "Only numbers, like 12.35.", "-1": "An amount cannot have a minus.", "1.234": "Two decimals at most, like 12.35."} {
		body := fields{"dates": []fields{{"bill": id, "due": "2027-02-05", "amount": typed}}, "paidOn": "today"}
		if got := refused(t, client, http.MethodPost, "/ticks", body, "dates.0.amount"); got != want {
			t.Errorf("%q: %q", typed, got)
		}
	}
}

func TestPaysByItself(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Gym", "2026-12-31", fields{"pays": "auto"})
	travel(t, client, "2026-12-30")
	if list := billsList(client); list.Hero.Kind != "auto" || rowNames(list.Ahead) != "Gym" || list.Ahead[0].When != "Tomorrow" || !list.Ahead[0].ByItself || len(list.Done) != 0 {
		t.Errorf("the day before: %+v", list)
	}
	travel(t, client, "2026-12-31")
	if list := billsList(client); rowNames(list.Done) != "Gym" || list.Done[0].Date != "Assumed paid today" || rowNames(list.Ahead) != "Gym" || list.Ahead[0].Date != "Sun 31 Jan" {
		t.Errorf("on the day: %+v", list)
	}
	client.AssertDatabaseEmpty("dues")

	// Not paid after all, from today. The day after it is overdue.
	toast := press(t, client, billsList(client).Done[0].NotPaid)
	same(t, toast, "Gym is not paid. / It is left to pay now")
	if h := home(client); h.Hero.Count != 1 || h.Hero.Mood != "calm" || rowNames(h.Next) != "Gym" || h.Next[0].When != "Today" {
		t.Errorf("not paid today: %+v", h)
	}
	travel(t, client, "2027-01-01")
	if h := home(client); h.Hero.Count != 1 || rowNames(h.Overdue) != "Gym" || h.Overdue[0].When != "Overdue, 31 Dec" {
		t.Errorf("not paid, the day after: %+v", h)
	}
	if s := billPage(client, id).Stage; s.UndoNotPaid == nil || s.Tick == nil {
		t.Errorf("stage: %+v", s)
	}
	same(t, press(t, client, toast.Undo), "Gym is assumed paid again.")
	if h := home(client); h.Hero.Kind != "auto" {
		t.Errorf("assumed again: %+v", h.Hero)
	}
	// Said again, and ticked. The next one is assumed as usual.
	press(t, client, billPage(client, id).Stage.NotPaid)
	tick(t, client, id, "2026-12-31")
	travel(t, client, "2027-01-31")
	if statusOn(t, client, id, "2026-12-31") != bills.Paid || statusOn(t, client, id, "2027-01-31") != bills.Assumed {
		t.Error("the next date is not assumed paid")
	}
	client.AssertDatabaseHas("dues", db.Values{"due_on": "2026-12-31", "by_itself": true, "status": "paid"})
}

func TestWeeklyBill(t *testing.T) {
	client := at(t, "2026-12-25")
	id := addBill(t, client, "Tuition", "2026-12-25", fields{"repeat": "week"})
	days := []string{"2026-12-25", "2027-01-01", "2027-01-08", "2027-01-15", "2027-01-22"}
	for i, day := range days {
		h := home(client)
		if want := fmt.Sprintf("%d.00", 200-40*i); h.Hero.Count != 1 || text(h.Left.Sum) != want {
			t.Errorf("before tick %d: %d bills, %s, want %s", i+1, h.Hero.Count, text(h.Left.Sum), want)
		}
		tick(t, client, id, day)
	}
	if list := billsList(client); list.Hero.Kind != "nothing" || rowNames(list.Done) != "Tuition" || list.Hero.Line != "Next: 29 Jan 2027" {
		t.Errorf("after five: %+v, done %q", list.Hero, rowNames(list.Done))
	}
}

func TestMissedCycles(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Water", "2026-10-08", fields{"amount": ""})
	row := billsList(client).Overdue[0]
	if row.When != "3 unpaid since 8 Oct" || row.Tick.Kind != "many" || len(row.Tick.Dates) != 3 {
		t.Fatalf("row = %+v", row)
	}
	body := fields{"dates": []fields{{"bill": id, "due": "2026-10-08", "amount": "28.40"}, {"bill": id, "due": "2026-11-08", "amount": ""}, {"bill": id, "due": "2026-12-08", "amount": "31"}}, "paidOn": "due"}
	toast := saved(t, client, http.MethodPost, "/ticks", body)
	same(t, toast, "3 payments marked paid. / Nothing is overdue now")
	client.AssertDatabaseHas("dues", db.Values{"due_on": "2026-10-08", "paid_on": "2026-10-08", "amount_cents": 2840}).
		AssertDatabaseHas("dues", db.Values{"due_on": "2026-11-08", "paid_on": "2026-11-08", "amount_cents": nil})
	if n := billPage(client, id).Payments[0].Undo.Payments; n != 3 {
		t.Errorf("Undo on Bill says %d payments", n)
	}
	same(t, press(t, client, toast.Undo), "Undone. / 3 payments are left to pay")
	client.AssertDatabaseEmpty("dues")
	if row := billsList(client).Overdue[0]; row.When != "3 unpaid since 8 Oct" || row.Tick.Last != "" {
		t.Errorf("after Undo: %+v", row)
	}

	// One of the three was not paid.
	same(t, tick(t, client, id, "2026-10-08", "2026-12-08"), "2 payments marked paid. / 1 payment still overdue")
	if row := billsList(client).Overdue[0]; row.When != "Overdue, 8 Nov" {
		t.Errorf("one left: %+v", row)
	}
}

// Seven bills are left before and after: two of them had old payments, and are due again.
func TestCatchUp(t *testing.T) {
	client := at(t, today)
	addBill(t, client, "Internet", today, fields{"amount": "129.00"})
	addBill(t, client, "Rent", "2027-01-01", fields{"amount": "1450.00"})
	addBill(t, client, "Electricity", "2027-01-05", fields{"amount": ""})
	water := addBill(t, client, "Water", "2026-10-08", fields{"amount": ""})
	addBill(t, client, "Phone", "2027-01-12", fields{"amount": "55.90"})
	addBill(t, client, "Fee", "2027-01-16", fields{"amount": "85.00", "every": "3"})
	addBill(t, client, "Bus", "2026-12-20", fields{"amount": "160.00"})

	before := home(client)
	if before.Hero.Count != 7 || before.Hero.Lead != "2 overdue" || text(before.Left.Sum) != "2,039.90" || before.Left.Vary != "+ 5 that vary" {
		t.Fatalf("before: %+v %s %s", before.Hero, text(before.Left.Sum), before.Left.Vary)
	}
	if c := before.CatchUp; c == nil || c.Bills != 2 || c.Payments != 4 {
		t.Fatalf("catch up: %+v", c)
	}
	var dates []fields
	for _, g := range before.CatchUp.Groups {
		for _, d := range g.Dates {
			dates = append(dates, fields{"bill": d.Bill, "due": d.Due, "amount": d.Amount})
		}
	}
	toast := saved(t, client, http.MethodPost, "/ticks", fields{"dates": dates, "paidOn": "due"})
	same(t, toast, "4 payments marked paid. / Nothing is overdue now")
	after := home(client)
	if after.Hero.Count != 7 || after.Hero.Mood != "calm" || after.Hero.Lead != "None overdue" || text(after.Left.Sum) != "1,879.90" || after.Left.Vary != "+ 2 that vary" || after.CatchUp != nil || len(after.Overdue) != 0 {
		t.Errorf("after: %+v %s %s", after.Hero, text(after.Left.Sum), after.Left.Vary)
	}

	// On Bill the Undo is for its own part only. The message takes back the rest.
	same(t, press(t, client, &billPage(client, water).Payments[0].Undo.Change), "Undone. / 3 payments are left to pay")
	if h := home(client); rowNames(h.Overdue) != "Water" {
		t.Errorf("one bill undone: %q", rowNames(h.Overdue))
	}
	same(t, press(t, client, toast.Undo), "Undone. / Bus is left to pay")
	if h := home(client); h.Hero != before.Hero || text(h.Left.Sum) != "2,039.90" {
		t.Errorf("all undone: %+v", h.Hero)
	}
	travel(t, client, "2026-12-30")
	if lead := home(client).Hero.Lead; lead != "3 overdue" {
		t.Errorf("lead = %q", lead)
	}
}

// Undo on the Done list takes back what a press did to that bill only.
func TestUndoOnTheDoneList(t *testing.T) {
	client := at(t, today)
	a, b := addBill(t, client, "Water", "2026-12-26", nil), addBill(t, client, "Bus", "2026-12-27", nil)
	saved(t, client, http.MethodPost, "/ticks", fields{"dates": []fields{{"bill": a, "due": "2026-12-26"}, {"bill": b, "due": "2026-12-27"}}, "paidOn": "due"})
	list := billsList(client)
	if len(list.Done) != 2 {
		t.Fatalf("done: %q", rowNames(list.Done))
	}
	same(t, press(t, client, list.Done[0].Undo), "Undone. / Bus is left to pay")
	if list := billsList(client); rowNames(list.Done) != "Water" || rowNames(list.Overdue) != "Bus" {
		t.Errorf("done %q, overdue %q", rowNames(list.Done), rowNames(list.Overdue))
	}
}

func TestPaidDate(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Internet", "2026-12-20", nil)
	same(t, tick(t, client, id, "2026-12-20"), "Internet is paid. / MYR 40.00, today")
	path := billPage(client, id).Payments[0].CorrectURL
	same(t, saved(t, client, http.MethodPatch, path, fields{"amount": "41.50", "paidOn": "2026-12-21"}), "Internet is corrected.")
	if p := billPage(client, id).Payments[0]; p.Text != "Paid 21 Dec" || text(p.Amount) != "41.50" || p.PaidOn != "2026-12-21" {
		t.Errorf("payment = %+v", p)
	}
	refused(t, client, http.MethodPatch, path, fields{"amount": "40", "paidOn": "2026-12-30"}, "paidOn")
	refused(t, client, http.MethodPatch, path, fields{"amount": "x", "paidOn": today}, "amount")
	refused(t, client, http.MethodPatch, billPath(id)+"/dues/2027-01-20", fields{"amount": "40", "paidOn": today}, "problem")
	refused(t, client, http.MethodPost, "/ticks", ticks("2026-12-30", id, "2027-01-20"), "paidOn")
	saved(t, client, http.MethodPatch, path, fields{"amount": "", "paidOn": "2026-12-21"})
	client.AssertDatabaseHas("dues", db.Values{"due_on": "2026-12-20", "status": "paid", "amount_cents": nil})
}

func TestNewCycleKeepsWhatIsUnpaid(t *testing.T) {
	client := at(t, today)
	addBill(t, client, "Rent", "2027-01-01", nil)
	travel(t, client, "2027-01-26")
	if h := home(client); rowNames(h.Overdue) != "Rent" || h.Overdue[0].When != "Overdue, 1 Jan" || h.Overdue[0].Also != "Also due 1 Feb, MYR 40.00" {
		t.Errorf("overdue = %+v", h.Overdue)
	}
}

func TestDueOnTheLastDay(t *testing.T) {
	client := at(t, "2027-01-29")
	id := addBill(t, client, "Rent", "2027-01-31", nil)
	tick(t, client, id, "2027-01-31")
	travel(t, client, "2027-02-28")
	if row := billsList(client).Next[0]; row.When != "Today" || row.Date != "Sun 28 Feb" {
		t.Errorf("February: %+v", row)
	}
	// Saved on that day without a new date, it still goes back to the 31st.
	editBill(t, client, id, fields{"name": "House rent"})
	tick(t, client, id, "2027-02-28")
	travel(t, client, "2027-03-30")
	if row := billsList(client).Next[0]; row.When != "Tomorrow" || row.Name != "House rent" {
		t.Errorf("March: %+v", row)
	}
}

func hint(t testing.TB, client *laraveltest.Client, query string) view.BillHint {
	t.Helper()
	return client.Get("/api/bill-hint?" + query).AssertOK().JSON[view.BillHint]()
}

func TestNewDueDate(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Water", "2026-09-08", nil)
	tick(t, client, id, "2026-09-08")
	path := fmt.Sprintf("bill=%d&dueWas=2026-10-08&repeat=month&pays=tick&ends=&due=", id)
	if h := hint(t, client, path+"2027-01-15"); h.Replaces != "3 overdue dates go away when you save" || h.Text != "" {
		t.Errorf("hint = %+v", h)
	}
	if h := hint(t, client, path+"2026-10-08"); h.Replaces != "" {
		t.Errorf("the same date: %+v", h)
	}
	editBill(t, client, id, fields{"due": "2027-01-15"})
	page := billPage(client, id)
	if page.Stage.Top != "Next, Fri 15 Jan" || len(page.Payments) != 1 || page.Payments[0].Label != "Due 8 Sep" {
		t.Errorf("stage %+v, payments %+v", page.Stage, page.Payments)
	}
	if h := home(client); len(h.Overdue) != 0 {
		t.Errorf("still overdue: %+v", h.Overdue)
	}
	if got := refused(t, client, http.MethodPut, billPath(id), editForm(t, client, id, fields{"due": "2026-09-08"}), "due"); got != "8 Sep is paid already." {
		t.Errorf("a paid date: %q", got)
	}
}

// Changing a bill never changes what is past.
func TestEditsKeepThePast(t *testing.T) {
	client := at(t, today)
	hand := addBill(t, client, "Water", "2026-10-08", nil)
	tick(t, client, hand, "2026-10-08")
	gym := addBill(t, client, "Gym", "2026-10-29", fields{"pays": "auto"})
	press(t, client, billPage(client, gym).Payments[0].NotPaid)

	editBill(t, client, hand, fields{"name": "Water, new", "amount": "55.00"})
	editBill(t, client, gym, fields{"amount": "70.00", "pays": "tick"})

	past := func(id int64) string {
		var out []string
		for _, p := range billPage(client, id).Payments {
			out = append(out, p.Label+" "+text(p.Amount)+" "+p.Text)
		}
		return strings.Join(out, " | ")
	}
	if got := past(hand); got != "Due 8 Oct 40.00 Paid today" {
		t.Errorf("hand: %s", got)
	}
	if got := past(gym); got != "Due 29 Nov 40.00 Assumed paid 29 Nov | Due 29 Oct 40.00 Assumed paid 29 Oct" {
		t.Errorf("gym: %s", got)
	}
	for id, want := range map[int64]string{hand: "55.00", gym: "70.00"} {
		dates := billPage(client, id).Row.Tick.Dates
		for _, d := range dates {
			if d.Amount != want {
				t.Errorf("bill %d: unpaid %s has %s, want %s", id, d.Due, d.Amount, want)
			}
		}
	}
	// The next one waits for him now.
	travel(t, client, "2027-01-30")
	if got := statusOn(t, client, gym, "2027-01-29"); got != bills.Overdue {
		t.Errorf("29 Jan is %d", got)
	}
}

func TestBillHint(t *testing.T) {
	client := at(t, today)
	for query, want := range map[string]view.BillHint{
		"due=2026-12-05&repeat=month&pays=tick":                                        {Flag: "Overdue", Text: "since 5 Dec. Paid it? Enter the next date.", Dates: "Sat 5 Dec, Tue 5 Jan, 5 Feb 2027, 5 Mar 2027"},
		"due=2026-12-05&repeat=month&pays=auto":                                        {Text: "Assumed paid since 5 Dec", Dates: "Sat 5 Dec, Tue 5 Jan, 5 Feb 2027, 5 Mar 2027"},
		"due=2027-01-05&repeat=month&pays=tick&every=2&times=6":                        {Dates: "Tue 5 Jan, 5 Mar 2027, 5 May 2027, 5 Jul 2027", Last: "5 Nov 2027"},
		"due=2027-01-05&repeat=once&pays=tick":                                         {Dates: "Tue 5 Jan"},
		"due=2027-01-05&repeat=month&pays=tick&on=1&on=lastfri&times=3&weekend=before": {Dates: "Fri 29 Jan, 1 Feb 2027, 26 Feb 2027"},
		"due=2027-01-05&repeat=month&every=0":                                          {},
		"due=" + today + "&pays=tick":                                                  {},
		"due=2026-1":                                                                   {},
		"due=0001-01-01&pays=tick":                                                     {},
		"bill=x&due=2027-01-05":                                                        {},
		"":                                                                             {},
	} {
		if got := hint(t, client, query); got != want {
			t.Errorf("%q: %+v", query, got)
		}
	}
}

func TestEndDate(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Course", "2026-10-08", nil)
	tick(t, client, id, "2026-10-08")
	editBill(t, client, id, fields{"ends": "2026-11-30"})
	list := billsList(client)
	if rowNames(list.Overdue) != "Course" || list.Overdue[0].When != "Overdue, 8 Nov" || list.Overdue[0].Also != "" {
		t.Errorf("before the last one is paid: %+v", list.Overdue)
	}
	tick(t, client, id, "2026-11-08")
	travel(t, client, "2027-01-26") // the tick keeps it under Paid until then
	if list := billsList(client); rowNames(list.Ended) != "Course" || list.Ended[0].Date != "Ended 30 Nov 2026" {
		t.Errorf("ended: %+v", list.Ended)
	}
	if page := billPage(client, id); !page.Ended || len(page.Payments) != 2 || page.Stage.Line != "Last due 8 Nov 2026" {
		t.Errorf("page: %+v", page)
	}
	// It goes on, and nothing is made up for the time in between.
	editBill(t, client, id, fields{"ends": ""})
	if list := billsList(client); rowNames(list.Next) != "Course" || list.Next[0].Date != "Mon 8 Feb" || len(list.Overdue) != 0 {
		t.Errorf("goes on: next %+v, overdue %+v", list.Next, list.Overdue)
	}
	if got := refused(t, client, http.MethodPost, "/bills", billForm("Once", "2027-02-20", fields{"ends": "2027-02-19"}), "ends"); got != "This is before the due date." {
		t.Errorf("ends = %q", got)
	}
}

func TestDeleteBill(t *testing.T) {
	client := at(t, today)
	a, b := addBill(t, client, "Water", "2026-12-08", nil), addBill(t, client, "Rent", "2026-12-01", nil)
	tick(t, client, a, "2026-12-08")
	tick(t, client, b, "2026-12-01")
	if got := client.Get(billPath(a) + "/edit").Prop[string]("form.deletes"); got != "Water and 1 past payment" {
		t.Errorf("deletes = %q", got)
	}
	send(client, billPath(a)+"/edit", http.MethodDelete, billPath(a), nil).AssertOK().AssertInertia("Bills/Index").AssertFlash("toast.strong", "Water")
	client.AssertDatabaseCount("bills", 1).AssertDatabaseCount("dues", 1).AssertDatabaseHas("dues", db.Values{"bill_id": b})
	client.Get(billPath(a)).AssertNotFound().AssertInertia("Error")
	if got := refused(t, client, http.MethodDelete, billPath(a), nil, "problem"); got != "This is not here any more" {
		t.Errorf("again: %q", got)
	}
}

// onDisk starts the app with a real file, which more than one request can use at once.
func onDisk(t testing.TB) *laraveltest.Client {
	t.Helper()
	client := tests.OnDisk(t, filepath.Join(t.TempDir(), "dooit.db"))
	client.Command("migrate --force").AssertSuccessful()
	travel(t, client, today)
	startOn(t, client, 25)
	return client
}

// together sends the same change from many screens at once, and returns the messages.
func together(t *testing.T, client *laraveltest.Client, path string, body fields) []view.Toast {
	t.Helper()
	const screens = 8
	toasts := make([]view.Toast, screens)
	var all sync.WaitGroup
	for i := range screens {
		one := client.NewBrowser().ActingAs(&tests.Owner)
		all.Go(func() {
			res := send(one, "/settings", http.MethodPost, path, body)
			if errors := res.Prop[map[string]any]("errors"); res.Status != http.StatusOK || len(errors) > 0 {
				t.Errorf("screen %d: %d %v", i, res.Status, errors)
			}
			toasts[i] = res.Flash[view.Toast]("toast")
		})
	}
	all.Wait()
	return toasts
}

func TestTickedTwice(t *testing.T) {
	client := onDisk(t)
	id := addBill(t, client, "Internet", today, nil)
	first := tick(t, client, id, today)
	again := tick(t, client, id, today)
	if first.Undo.URL != again.Undo.URL || first.Small != again.Small {
		t.Errorf("first %+v, again %+v", first, again)
	}
	client.AssertDatabaseCount("dues", 1)
	press(t, client, again.Undo)
	client.AssertDatabaseEmpty("dues")

	toasts := together(t, client, "/ticks", ticks("today", id, today))
	client.AssertDatabaseCount("dues", 1)
	for _, toast := range toasts {
		if toast.Undo == nil || toast.Undo.URL != toasts[0].Undo.URL {
			t.Errorf("another press is named: %+v", toast)
		}
	}
	press(t, client, toasts[3].Undo)
	client.AssertDatabaseEmpty("dues")
}

func TestBillFormSentTwice(t *testing.T) {
	client := onDisk(t)
	form := billForm("Rent", "2027-01-01", nil)
	for range 2 {
		same(t, saved(t, client, http.MethodPost, "/bills", form), "Rent is saved. / 1 bill saved")
	}
	together(t, client, "/bills", form)
	client.AssertDatabaseCount("bills", 1)
	form["key"] = formKey()
	saved(t, client, http.MethodPost, "/bills", form)
	client.AssertDatabaseCount("bills", 2)
	form["name"] = "Something else"
	refused(t, client, http.MethodPost, "/bills", form, "problem")
}

func TestThreeBillsInARow(t *testing.T) {
	client := at(t, today)
	for i, small := range []string{"1 bill saved", "2 bills saved", "3 bills saved"} {
		body := billForm(fmt.Sprintf("Bill %d", i+1), "2027-01-05", fields{"another": true})
		res := send(client, "/bills/create", http.MethodPost, "/bills", body).AssertOK().AssertInertia("Bills/Form").
			AssertProp("form.saved", small).AssertProp("form.id", nil).AssertProp("form.fields.name", "").AssertProp("form.fields.repeat", "month").AssertProp("form.fields.pays", "tick")
		same(t, res.Flash[view.Toast]("toast"), fmt.Sprintf("Bill %d is saved. / %s", i+1, small))
	}
	send(client, "/bills/create", http.MethodPost, "/bills", billForm("Last", "2027-01-05", nil)).AssertInertia("Bills/Index")
	send(client, "/bills/1/edit", http.MethodPut, "/bills/1", editForm(t, client, 1, fields{"name": "First"})).AssertInertia("Bills/Show").AssertProp("bill.row.name", "First")
}

func TestBillFields(t *testing.T) {
	client := at(t, today)
	for _, c := range []struct {
		with        fields
		field, text string
	}{
		{fields{"name": "  "}, "name", "Give it a name."},
		{fields{"name": strings.Repeat("a", 61)}, "name", "60 letters at most."},
		{fields{"due": ""}, "due", "Pick a date."},
		{fields{"due": "2024-12-28"}, "due", "Pick a date between 29 Dec 2024 and 29 Dec 2036."},
		{fields{"due": "2036-12-30"}, "due", "Pick a date between 29 Dec 2024 and 29 Dec 2036."},
		{fields{"repeat": "3"}, "repeat", "Pick how often it comes."},
		{fields{"every": "121"}, "every", "From 1 to 120."},
		{fields{"repeat": "day", "every": "0"}, "every", "From 1 to 365."},
		{fields{"repeat": "year", "every": "x"}, "every", "From 1 to 10."},
		{fields{"on": []string{"1", "5fri"}}, "on", "Pick the days again."},
		{fields{"on": []string{"32"}}, "on", "Pick the days again."},
		{fields{"weekend": "never"}, "weekend", "Pick what a weekend does."},
		{fields{"times": "1000"}, "times", "From 1 to 999."},
		{fields{"pays": "card"}, "pays", "Pick how it is paid."},
		{fields{"amount": "12,5"}, "amount", "Use a dot for the cents, like 12.35."},
		{fields{"ends": "soon"}, "ends", "Pick a date."},
		{fields{"note": strings.Repeat("a", 501)}, "note", "500 letters at most."},
		{fields{"key": "x"}, "problem", "The request could not be read"},
	} {
		if got := refused(t, client, http.MethodPost, "/bills", billForm("Rent", "2027-01-01", c.with), c.field); got != c.text {
			t.Errorf("%v: %q", c.with, got)
		}
	}
	id := addBill(t, client, "  Rent   and  more ", "2027-01-01", fields{"repeat": "year", "note": "example.com/pay", "subscription": true, "amount": ""})
	client.AssertDatabaseHas("bills", db.Values{"id": id, "name": "Rent and more", "repeat_every": 12, "repeat_unit": "month", "amount_cents": nil, "subscription": true, "currency": "MYR"})
	page := billPage(client, id)
	if page.Note == nil || text(page.Note.Link) != "https://example.com/pay" || page.Row.Repeats != "Yearly" {
		t.Errorf("page = %+v, note %+v", page, page.Note)
	}
}

// A date that is not there any more is refused, and none of the others is saved.
func TestTickOfAChangedBill(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Water", "2026-11-08", nil)
	if got := refused(t, client, http.MethodPost, "/ticks", ticks("today", id, "2026-11-08", "2026-12-09"), "problem"); got != "This bill has changed. Check it" {
		t.Errorf("got %q", got)
	}
	if got := refused(t, client, http.MethodPost, "/ticks", ticks("today", 99, "2026-11-08"), "problem"); got != "This is not here any more" {
		t.Errorf("got %q", got)
	}
	refused(t, client, http.MethodPost, "/ticks", ticks("today", id), "problem")
}

// A bill can end before anything was ever paid on it. Its page still opens.
func TestBillThatEndsBeforeItsFirstDate(t *testing.T) {
	for _, pays := range []string{"auto", "tick"} {
		client := at(t, today)
		id := addBill(t, client, "News", "2027-01-15", fields{"pays": pays})
		editBill(t, client, id, fields{"ends": "2027-01-10"})
		stage := billPage(client, id).Stage
		if stage.Top != "Ends 10 Jan" || stage.Tick != nil {
			t.Errorf("%s: stage = %+v", pays, stage)
		}
	}
}

// A date that was ticked early and taken back waits, even after the end of the bill. The
// page of the bill says the same as Home.
func TestUndoOfAnEarlyTickAfterTheEnd(t *testing.T) {
	for _, first := range []string{"2027-01-05", "2026-12-05"} {
		client := at(t, today)
		id := addBill(t, client, "Gym", first, nil)
		if first < today {
			tick(t, client, id, first)
		}
		toast := tick(t, client, id, "2027-01-05")
		editBill(t, client, id, fields{"ends": "2026-12-31"})
		press(t, client, toast.Undo)
		if n := home(client).Hero.Count; n != 1 {
			t.Errorf("from %s: Home counts %d", first, n)
		}
		if stage := billPage(client, id).Stage; stage.Top != "Next, Tue 5 Jan" || stage.Tick == nil {
			t.Errorf("from %s: stage = %+v", first, stage)
		}
	}
}

// The words of Go are the names that the interface knows.
func TestBillRowNames(t *testing.T) {
	client := at(t, today)
	addBill(t, client, "Water", today, nil)
	raw := client.Get("/bills").Prop[map[string]json.RawMessage]("list.next.0")
	for _, name := range []string{"id", "name", "subscription", "byItself", "repeats", "amount", "tile", "when", "date", "day", "also", "alsoDay", "overdue", "tick", "undo", "notPaid"} {
		if _, ok := raw[name]; !ok {
			t.Errorf("a row has no %s", name)
		}
	}
}

// A schedule of his own, from the form to the screens and back.
func TestBillWithItsOwnSchedule(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Cleaner", "2027-01-01", fields{"on": []string{"1", "last", "2fri"}, "weekend": "after"})
	client.AssertDatabaseHas("bills", db.Values{"id": id, "repeat_unit": "month", "repeat_every": 1, "repeat_on": "1,last,2fri", "weekend": "after", "starts_on": "2027-01-01"})
	page := billPage(client, id)
	if page.Row.Repeats != "Monthly, 1st, last day and 2nd Friday" || page.Weekend != "On a weekend, the Monday after" || page.Stage.Top != "Next, Fri 1 Jan" {
		t.Errorf("page = %+v", page)
	}
	tick(t, client, id, "2027-01-01", "2027-01-08")
	if row := home(client).Ahead[0]; row.Day != "1 Feb 2027" { // the last day of January is a Sunday
		t.Errorf("row = %+v", row)
	}
	// Saved without a change, nothing moves.
	before := rows(t, client)
	editBill(t, client, id, nil)
	if after := rows(t, client); after != before {
		t.Errorf("saved again:\n%s\nwant\n%s", after, before)
	}
	editBill(t, client, id, fields{"repeat": "week", "every": "6", "on": []string{}, "weekend": "keep"})
	if page := billPage(client, id); page.Row.Repeats != "Every 6 weeks" || len(page.Payments) != 2 || page.Weekend != "" {
		t.Errorf("every 6 weeks: %+v", page)
	}
}

// A bill with one date keeps it, also when it is opened after it was paid.
func TestBillThatComesOnce(t *testing.T) {
	client := at(t, today)
	id := addBill(t, client, "Deposit", "2027-01-05", fields{"repeat": "once"})
	tick(t, client, id, "2027-01-05")
	travel(t, client, "2027-02-01")
	if f := editForm(t, client, id, nil); f["repeat"] != "once" || f["ends"] != "" {
		t.Errorf("form = %+v", f)
	}
	editBill(t, client, id, fields{"name": "Deposit, new"})
	if list := billsList(client); rowNames(list.Ended) != "Deposit, new" || list.Ended[0].Repeats != "Once" {
		t.Errorf("ended = %+v", list.Ended)
	}
	editBill(t, client, id, fields{"due": "2027-02-10"})
	if list := billsList(client); rowNames(list.Next) != "Deposit, new" || len(billPage(client, id).Payments) != 1 {
		t.Errorf("due again: %+v", list)
	}
}

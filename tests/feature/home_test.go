package feature_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/pools"
	"app/tests"
	"app/view"
)

func TestHome(t *testing.T) {
	client := at(t, today)
	client.Get("/").AssertOK().AssertInertia("Home/First").AssertProp("cycle.span", "25 Dec to 24 Jan").AssertPropMissing("list")

	for _, c := range []struct {
		name          string
		scene         func(t *testing.T, client *laraveltest.Client)
		kind, savings string
		line          string
		mood          view.Mood
	}{
		{"no pools", func(t *testing.T, c *laraveltest.Client) { addBill(t, c, "Rent", "2027-01-01", nil) }, "left", "empty", "until 24 Jan", view.Calm},
		{"no bills", func(t *testing.T, c *laraveltest.Client) { holiday(t, c) }, "none", "ask", "", view.Calm},
		{"only automatic", func(t *testing.T, c *laraveltest.Client) { addBill(t, c, "Gym", today, fields{"pays": "auto"}) }, "auto", "empty", "Your bills pay themselves", view.Less},
		{"nothing left", func(t *testing.T, c *laraveltest.Client) {
			tick(t, c, addBill(t, c, "Rent", "2027-01-03", nil), "2027-01-03")
			skip(t, c, holiday(t, c))
		}, "nothing", "done", "Next: 3 Feb 2027", view.Less},
		{"no next date", func(t *testing.T, c *laraveltest.Client) {
			tick(t, c, addBill(t, c, "Fee", "2027-01-03", fields{"ends": "2027-01-03"}), "2027-01-03")
			addPool(t, c, "Fund", "", "", "")
		}, "nothing", "quiet", "until 24 Jan", view.Less},
	} {
		t.Run(c.name, func(t *testing.T) {
			client := at(t, today)
			c.scene(t, client)
			if h := home(client); h.Hero.Kind != c.kind || h.Savings.Kind != c.savings || h.Hero.Line != c.line || h.Hero.Mood != c.mood {
				t.Errorf("hero %+v, savings %+v", h.Hero, h.Savings)
			}
		})
	}
}

// Every bill, in the order of the days, and no more than five pools under them.
func TestBillsComeFirst(t *testing.T) {
	client := at(t, today)
	for i, due := range []string{"2026-12-30", "2027-01-01", "2027-01-02", "2027-01-03", "2027-01-05", "2027-01-05", "2027-01-05", "2027-01-08", "2027-01-09"} {
		addBill(t, client, fmt.Sprintf("Bill %d", i+1), due, nil)
	}
	for i := range 6 {
		addPool(t, client, fmt.Sprintf("Pool %d", i+1), "", "120", fmt.Sprintf("2027-%02d-20", 9-i))
	}
	addPool(t, client, "Fund", "", "", "")
	h := home(client)
	if len(h.Next) != 9 || h.Next[0].Name != "Bill 1" || h.Hero.Count != 9 {
		t.Errorf("next %q", rowNames(h.Next))
	}
	if poolNames(h.Savings.Rows) != "Pool 6, Pool 5, Pool 4, Pool 3, Pool 2" || h.Savings.More != 2 || h.Savings.Pools != 6 || *h.Savings.Total != *poolsList(client).Total {
		t.Errorf("savings %q, %+v", poolNames(h.Savings.Rows), h.Savings)
	}
}

// The cycle ends tomorrow, and every bill is due the day after it. They are on the
// screen, and the count is about them. It was 0 once, with nothing but pools under it.
func TestTheEndOfACycleHidesNoBill(t *testing.T) {
	client := at(t, "2026-12-30")
	startOn(t, client, 1)
	addBill(t, client, "Car loan", "2027-01-01", fields{"pays": "auto"})
	power := addBill(t, client, "Electricity", "2027-01-01", fields{"amount": ""})
	phone := addBill(t, client, "Phone", "2027-01-01", nil)
	holiday(t, client)

	h := home(client)
	if h.Hero != (view.Hero{Kind: "soon", Count: 2, Digits: 1, Mood: view.Calm, Words: [2]string{"bills due", "soon"}, Lead: "In 2 days", Line: "Fri 1 Jan"}) {
		t.Errorf("hero = %+v", h.Hero)
	}
	if text(h.Left.Sum) != "40.00" || h.Left.Vary != "+ 1 that varies" {
		t.Errorf("left = %s %s", text(h.Left.Sum), h.Left.Vary)
	}
	if rowNames(h.Ahead) != "Car loan, Electricity, Phone" || !h.Ahead[0].ByItself || h.Ahead[1].ByItself || !h.Ahead[2].Soon || *h.Ahead[0].Tile != (view.Tile{Month: "Jan", Day: "1", Week: "Fri"}) {
		t.Errorf("ahead = %+v", h.Ahead)
	}

	// Both ticked early: he is done, and the next dates are on the screen.
	tick(t, client, phone, "2027-01-01")
	tick(t, client, power, "2027-01-01")
	if h := home(client); h.Hero.Kind != "nothing" || h.Hero.Mood != view.Less || rowNames(h.Ahead) != "Car loan, Electricity, Phone" || h.Ahead[1].When != "In 1 month" || !h.Ahead[0].Soon || h.Ahead[1].Soon {
		t.Errorf("after: %+v, ahead %+v", h.Hero, h.Ahead)
	}
	// The same at the end of the next cycle, with everything in it paid.
	travel(t, client, "2027-01-30")
	if h := home(client); h.Hero.Kind != "soon" || h.Hero.Count != 2 || rowNames(h.Ahead) != "Car loan, Electricity, Phone" || h.Ahead[0].When != "In 2 days" {
		t.Errorf("a month later: %+v, ahead %+v", h.Hero, h.Ahead)
	}
}

// Eight days is not soon.
func TestSoonIsAWeek(t *testing.T) {
	client := at(t, "2026-12-29")
	startOn(t, client, 1)
	addBill(t, client, "Rent", "2027-01-06", nil)
	if h := home(client).Hero; h.Kind != "nothing" || h.Line != "Next: 6 Jan" {
		t.Errorf("eight days before: %+v", h)
	}
	travel(t, client, "2026-12-30")
	if h := home(client).Hero; h.Kind != "soon" || h.Words[0] != "bill due" || h.Lead != "In 7 days" {
		t.Errorf("a week before: %+v", h)
	}
}

// The bills had an address of their own once. It leads to the first screen.
func TestOldAddressOfTheBills(t *testing.T) {
	client := at(t, today)
	addBill(t, client, "Rent", "2027-01-01", nil)
	client.WithoutRedirects().Get("/bills").AssertRedirect("/")
}

// A new start day moves the cycles on every screen, and nothing that is saved.
func TestStartDay(t *testing.T) {
	client := at(t, "2026-12-10")
	startOn(t, client, 1)
	bill := addBill(t, client, "Water", "2026-12-08", nil)
	tick(t, client, bill, "2026-12-08")
	skipped, filled := holiday(t, client), addPool(t, client, "Raya", "", "300", "2027-03-05")
	skip(t, client, skipped)
	put(t, client, filled, *poolPage(client, filled).Row.Asks, false)
	travel(t, client, today)
	if list := poolsList(client); len(list.Ask) != 0 {
		t.Fatalf("before: %+v", list.Ask)
	}
	before := moneyRows(t, client)

	toast := saved(t, client, http.MethodPut, "/settings/cycle", fields{"day": 25})
	same(t, toast, "Your cycle starts on day 25. / 25 Dec to 24 Jan now")
	if after := moneyRows(t, client); after != before {
		t.Error("the start day changed a payment or an amount")
	}
	for name, now := range map[string]view.CycleNow{"home": home(client).Cycle, "bills": billsList(client).Cycle, "pools": poolsList(client).Cycle, "settings": client.Get("/settings").Prop[view.CycleNow]("cycle")} {
		if now != (view.CycleNow{Day: 25, Span: "25 Dec to 24 Jan", Until: "24 Jan"}) {
			t.Errorf("%s: %+v", name, now)
		}
	}
	// Both were made on 10 Dec, which is in the cycle before now.
	list := poolsList(client)
	if poolNames(list.Ask) != "Raya, Holiday" {
		t.Errorf("ask: %q", poolNames(list.Ask))
	}
	page := poolPage(client, skipped)
	if page.Cycles[1].Span != "25 Nov to 24 Dec" || page.Cycles[1].Text != "Started with MYR 500.00. Skipped" || page.Row.State != pools.Put {
		t.Errorf("cycles = %+v", page.Cycles)
	}
}

func TestSettings(t *testing.T) {
	client := at(t, today)
	days := client.Get("/settings").AssertOK().AssertInertia("Settings/Index").Prop[[]view.StartDay]("days")
	if len(days) != 31 {
		t.Fatalf("%d days", len(days))
	}
	for day, span := range map[int]string{1: "1 Dec to 31 Dec", 25: "25 Dec to 24 Jan", 29: "29 Dec to 28 Jan", 30: "30 Nov to 29 Dec", 31: "30 Nov to 30 Dec"} {
		if got := days[day-1]; got.Day != day || got.Span != span {
			t.Errorf("day %d: %+v, want %s", day, got, span)
		}
	}
	for _, day := range []int{0, 32, -1} {
		if got := refused(t, client, http.MethodPut, "/settings/cycle", fields{"day": day}, "day"); got != "The day must be from 1 to 31" {
			t.Errorf("day %d: %q", day, got)
		}
	}
}

// It is 28 Dec in London, and 29 Dec in Malaysia.
func TestToday(t *testing.T) {
	client := at(t, "2026-12-28")
	addBill(t, client, "Water", today, nil)
	client.TravelTo(tests.On(t, "2026-12-28").Add(15*time.Hour + 30*time.Minute))
	if when := billsList(client).Next[0].When; when != "Tomorrow" {
		t.Errorf("23:30 in Malaysia: %q", when)
	}
	client.TravelTo(tests.On(t, "2026-12-28").Add(23*time.Hour + 30*time.Minute))
	if when := billsList(client).Next[0].When; when != "Today" {
		t.Errorf("7:30 the next morning: %q", when)
	}
}

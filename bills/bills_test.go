package bills

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/cycle"
	"app/models"
	"app/support/money"
	"app/support/words"
)

func on(t testing.TB, text string) date.Date {
	t.Helper()
	d, err := date.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func cents(n int64) *int64 { return &n }

func monthly(t testing.TB, start string, amount *int64) models.Bill {
	d := on(t, start)
	return models.Bill{ID: 1, Name: "Rent", AmountCents: amount, Currency: money.Currency, Pays: models.ByTick,
		RepeatUnit: models.Month, RepeatEvery: 1, StartsOn: d, DueDay: d.Day}
}

func until(t testing.TB, b models.Bill, end string) models.Bill {
	d := on(t, end)
	b.EndsOn = &d
	return b
}

// ticked is the row of a date that was ticked at noon in Malaysia on a day.
func ticked(t testing.TB, due, day string) models.Due {
	paid, at := on(t, day), on(t, day).In(cycle.Malaysia).Add(12*time.Hour)
	return models.Due{BillID: 1, DueOn: on(t, due), Status: models.DuePaid, PaidOn: &paid, TickedAt: &at, Batch: new("b" + due)}
}

func text(days []date.Date) string {
	var out []string
	for _, d := range days {
		out = append(out, d.String())
	}
	return strings.Join(out, " ")
}

func TestSchedule(t *testing.T) {
	quarterly, yearly, weekly := monthly(t, "2027-01-16", nil), monthly(t, "2027-03-18", nil), monthly(t, "2026-12-26", nil)
	quarterly.RepeatEvery, yearly.RepeatEvery, weekly.RepeatUnit = 3, 12, models.Week
	moved := monthly(t, "2027-02-28", nil)
	moved.DueDay = 31 // edited and saved on 28 Feb
	leap := monthly(t, "2028-02-29", nil)
	leap.RepeatEvery = 12
	for _, c := range []struct {
		name           string
		bill           models.Bill
		from, to, want string
	}{
		{"the 31st", monthly(t, "2027-01-31", nil), "2027-01-01", "2027-04-30", "2027-01-31 2027-02-28 2027-03-31 2027-04-30"},
		{"the 31st in a leap year", monthly(t, "2027-01-31", nil), "2028-02-01", "2028-03-31", "2028-02-29 2028-03-31"},
		{"the 31st, saved in February", moved, "2027-02-01", "2027-04-30", "2027-02-28 2027-03-31 2027-04-30"},
		{"29 Feb every year", leap, "2028-01-01", "2032-12-31", "2028-02-29 2029-02-28 2030-02-28 2031-02-28 2032-02-29"},
		{"every 3 months", quarterly, "2026-01-01", "2027-12-31", "2027-01-16 2027-04-16 2027-07-16 2027-10-16"},
		{"every year", yearly, "2027-03-19", "2029-12-31", "2028-03-18 2029-03-18"},
		{"every week", weekly, "2026-12-25", "2027-01-24", "2026-12-26 2027-01-02 2027-01-09 2027-01-16 2027-01-23"},
		{"with an end", until(t, monthly(t, "2026-12-05", nil), "2027-02-05"), "2026-01-01", "2028-01-01", "2026-12-05 2027-01-05 2027-02-05"},
		{"once", until(t, monthly(t, "2026-12-05", nil), "2026-12-05"), "2026-01-01", "2028-01-01", "2026-12-05"},
	} {
		if got := text(Schedule(c.bill, on(t, c.from), on(t, c.to))); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
	if next, ok := Next(monthly(t, "2026-12-05", nil), on(t, "2026-12-29")); !ok || next != on(t, "2027-01-05") {
		t.Errorf("next = %v, %v", next, ok)
	}
	if _, ok := Next(until(t, monthly(t, "2026-12-05", nil), "2026-12-31"), on(t, "2026-12-29")); ok {
		t.Error("there is a date after the end")
	}
}

// A date without a row is read from its bill and from the day.
func TestStatus(t *testing.T) {
	tick, auto := monthly(t, "2026-11-29", cents(14900)), monthly(t, "2026-11-29", cents(14900))
	auto.Pays = models.Itself
	for _, c := range []struct {
		name  string
		bill  models.Bill
		today string
		want  Status
		needs bool
	}{
		{"to tick, before", tick, "2026-12-28", Upcoming, true},
		{"to tick, on the day", tick, "2026-12-29", Upcoming, true},
		{"to tick, the day after", tick, "2026-12-30", Overdue, true},
		{"by itself, before", auto, "2026-12-28", Upcoming, false},
		{"by itself, on the day", auto, "2026-12-29", Assumed, false},
		{"by itself, after", auto, "2027-01-10", Assumed, false},
	} {
		d, ok := New(c.bill, nil, on(t, c.today)).On(on(t, "2026-12-29"))
		if !ok || d.Status != c.want || d.NeedsTick != c.needs {
			t.Errorf("%s: %+v, %v", c.name, d, ok)
		}
	}
	unpaid := []models.Due{{DueOn: on(t, "2026-12-29"), Status: models.DueUnpaid, ByItself: true}}
	for today, want := range map[string]Status{"2026-12-29": Upcoming, "2026-12-30": Overdue} {
		if d, _ := New(auto, unpaid, on(t, today)).On(on(t, "2026-12-29")); d.Status != want || !d.NeedsTick || *d.Cents != 14900 {
			t.Errorf("not paid, on %s: %+v", today, d)
		}
	}
	if _, ok := New(tick, nil, on(t, "2026-12-29")).On(on(t, "2026-12-28")); ok {
		t.Error("a day that is not due is known")
	}
}

func TestGroup(t *testing.T) {
	weekly := monthly(t, "2026-12-26", cents(4000))
	weekly.RepeatUnit = models.Week
	yearly := monthly(t, "2027-03-18", cents(9000))
	yearly.RepeatEvery = 12
	auto := monthly(t, "2026-12-29", cents(14900))
	auto.Pays = models.Itself
	once := until(t, monthly(t, "2027-01-05", nil), "2027-01-05")
	five := []models.Due{ticked(t, "2026-12-26", "2026-12-26"), ticked(t, "2027-01-02", "2027-01-02"), ticked(t, "2027-01-09", "2027-01-09"), ticked(t, "2027-01-16", "2027-01-16")}
	for _, c := range []struct {
		name  string
		bill  models.Bill
		rows  []models.Due
		today string
		want  Group
	}{
		{"due in this cycle", monthly(t, "2027-01-24", nil), nil, "2026-12-29", GroupToPay},
		{"due after it", monthly(t, "2027-01-25", nil), nil, "2026-12-29", GroupLater},
		{"overdue from the last cycle", monthly(t, "2026-12-05", nil), nil, "2026-12-29", GroupToPay},
		{"rent, ticked before its date", monthly(t, "2027-01-01", nil), []models.Due{ticked(t, "2027-01-01", "2026-12-29")}, "2026-12-29", GroupPaid},
		{"rent, on the last day of the cycle", monthly(t, "2027-01-01", nil), []models.Due{ticked(t, "2027-01-01", "2026-12-29")}, "2027-01-24", GroupPaid},
		{"rent, in the next cycle", monthly(t, "2027-01-01", nil), []models.Due{ticked(t, "2027-01-01", "2026-12-29")}, "2027-01-25", GroupToPay},
		{"ticked in the last cycle for this one", monthly(t, "2027-01-01", nil), []models.Due{ticked(t, "2027-01-01", "2026-12-20")}, "2026-12-29", GroupPaid},
		{"an old date cleared, and due again", monthly(t, "2026-12-20", nil), []models.Due{ticked(t, "2026-12-20", "2026-12-29")}, "2026-12-29", GroupToPay},
		{"weekly, four of five", weekly, five, "2027-01-16", GroupToPay},
		{"weekly, five of five", weekly, append(five[:4:4], ticked(t, "2027-01-23", "2027-01-20")), "2027-01-20", GroupPaid},
		{"yearly, ticked early", yearly, []models.Due{ticked(t, "2027-03-18", "2026-12-29")}, "2026-12-29", GroupPaid},
		{"yearly, ticked early, the next cycle", yearly, []models.Due{ticked(t, "2027-03-18", "2026-12-29")}, "2027-01-25", GroupLater},
		{"by itself", auto, nil, "2026-12-29", GroupByItself},
		{"by itself, not paid", auto, []models.Due{{DueOn: on(t, "2026-12-29"), Status: models.DueUnpaid, ByItself: true}}, "2026-12-29", GroupToPay},
		{"by itself, not paid, then ticked", auto, []models.Due{func() models.Due { d := ticked(t, "2026-12-29", "2026-12-29"); d.ByItself = true; return d }()}, "2026-12-29", GroupByItself},
		{"by itself, over", until(t, auto, "2026-12-29"), nil, "2026-12-30", GroupEnded},
		{"once, ticked", once, []models.Due{ticked(t, "2027-01-05", "2027-01-05")}, "2027-01-24", GroupPaid},
		{"once, ticked, the next cycle", once, []models.Due{ticked(t, "2027-01-05", "2027-01-05")}, "2027-01-25", GroupEnded},
		{"over, with a date unpaid", until(t, monthly(t, "2026-10-05", nil), "2026-11-04"), nil, "2026-12-29", GroupToPay},
		{"an end to come and no date left", until(t, monthly(t, "2026-11-05", nil), "2027-02-04"), []models.Due{ticked(t, "2026-11-05", "2026-11-05"), ticked(t, "2026-12-05", "2026-11-05"), ticked(t, "2027-01-05", "2026-11-05")}, "2027-01-28", GroupEnded},
	} {
		today := on(t, c.today)
		if got := New(c.bill, c.rows, today).Group(cycle.Of(25, today)); got != c.want {
			t.Errorf("%s: group %d, want %d", c.name, got, c.want)
		}
	}
	paid := New(yearly, []models.Due{ticked(t, "2027-03-18", "2026-12-29")}, on(t, "2027-01-25"))
	if next, ok := paid.Coming(); !ok || next.On != on(t, "2028-03-18") {
		t.Errorf("a yearly bill comes back on %v, %v", next.On, ok)
	}
}

func TestSum(t *testing.T) {
	today := on(t, "2026-12-29")
	c := cycle.Of(25, today)
	bill := func(amount *int64) Bill { return New(monthly(t, "2027-01-05", amount), nil, today) }
	for _, x := range []struct {
		name string
		all  []Bill
		sum  string
		vary string
	}{
		{"two that vary", []Bill{bill(cents(12900)), bill(cents(145000)), bill(cents(5590)), bill(nil), bill(nil)}, "1,634.90", "+ 2 that vary"},
		{"one that varies", []Bill{bill(cents(12900)), bill(nil)}, "129.00", "+ 1 that varies"},
		{"none known", []Bill{bill(nil), bill(nil)}, "", "2 that vary"},
		{"nothing to pay is an amount", []Bill{bill(cents(0))}, "0.00", ""},
	} {
		total := Sum(x.all, c)
		sum := ""
		if total.Known {
			sum = money.Display(total.Cents)
		}
		if sum != x.sum || words.Vary(total.Vary, total.Known) != x.vary || total.Bills != len(x.all) {
			t.Errorf("%s: %q %q, %d bills", x.name, sum, words.Vary(total.Vary, total.Known), total.Bills)
		}
	}
	weekly := monthly(t, "2026-12-26", cents(4000))
	weekly.RepeatUnit = models.Week
	if got := Sum([]Bill{New(weekly, nil, today)}, c); got.Bills != 1 || got.Cents != 20000 || got.Overdue != 1 || got.OverduePayments != 1 {
		t.Errorf("a weekly bill = %+v", got)
	}
}

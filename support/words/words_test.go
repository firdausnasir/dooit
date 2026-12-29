package words

import (
	"testing"

	"go.laravel.com/date"

	"app/cycle"
)

func on(t *testing.T, text string) date.Date {
	t.Helper()
	d, err := date.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDates(t *testing.T) {
	today := on(t, "2026-12-29")
	for _, c := range []struct{ day, short, weekday, away string }{
		{"2026-12-29", "29 Dec", "Tue 29 Dec", "Today"},
		{"2026-12-30", "30 Dec", "Wed 30 Dec", "Tomorrow"},
		{"2027-01-01", "1 Jan", "Fri 1 Jan", "In 3 days"},
		{"2027-01-29", "29 Jan", "Fri 29 Jan", "In 31 days"},
		{"2027-02-03", "3 Feb 2027", "3 Feb 2027", "In 1 month"},
		{"2027-03-18", "18 Mar 2027", "18 Mar 2027", "In 2 months"},
		{"2027-06-02", "2 Jun 2027", "2 Jun 2027", "In 5 months"},
		{"2028-03-18", "18 Mar 2028", "18 Mar 2028", "In 14 months"},
		{"2026-10-05", "5 Oct", "5 Oct", "85 days ago"},
		{"2025-12-05", "5 Dec 2025", "5 Dec 2025", "389 days ago"},
	} {
		d := on(t, c.day)
		if got := Day(today, d); got != c.short {
			t.Errorf("Day(%s) = %q, want %q", c.day, got, c.short)
		}
		if got := Weekday(today, d); got != c.weekday {
			t.Errorf("Weekday(%s) = %q, want %q", c.day, got, c.weekday)
		}
		if got := Away(today, d); got != c.away {
			t.Errorf("Away(%s) = %q, want %q", c.day, got, c.away)
		}
	}
	if got := Lower(today, today); got != "today" {
		t.Errorf("Lower(today) = %q", got)
	}
	if got := Span(today, cycle.Of(25, today)); got != "25 Dec to 24 Jan" {
		t.Errorf("Span = %q", got)
	}
	if got := Span(today, cycle.Of(25, on(t, "2025-07-01"))); got != "25 Jun to 24 Jul 2025" {
		t.Errorf("Span of another year = %q", got)
	}
}

func TestCounts(t *testing.T) {
	for n, want := range map[int]string{0: "", 1: "+ 1 that varies", 2: "+ 2 that vary"} {
		if got := Vary(n, true); got != want {
			t.Errorf("Vary(%d) = %q, want %q", n, got, want)
		}
	}
	if got := Vary(2, false); got != "2 that vary" {
		t.Errorf("Vary without a total = %q", got)
	}
	if got := Count(1, "payment") + ", " + Count(2, "payment"); got != "1 payment, 2 payments" {
		t.Errorf("Count = %q", got)
	}
	if got := And([]string{"8 Oct", "8 Nov", "8 Dec"}); got != "8 Oct, 8 Nov and 8 Dec" {
		t.Errorf("And = %q", got)
	}
}

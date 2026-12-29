package cycle

import (
	"testing"

	"go.laravel.com/date"
)

func on(t *testing.T, text string) date.Date {
	t.Helper()
	d, err := date.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestOf(t *testing.T) {
	for _, c := range []struct {
		today      string
		day        int
		start, end string
	}{
		{"2026-12-29", 25, "2026-12-25", "2027-01-24"},
		{"2026-12-29", 31, "2026-11-30", "2026-12-30"},
		{"2026-12-29", 1, "2026-12-01", "2026-12-31"},
		{"2027-02-10", 31, "2027-01-31", "2027-02-27"},
		{"2027-02-28", 31, "2027-02-28", "2027-03-30"},
		{"2026-12-25", 25, "2026-12-25", "2027-01-24"},
		{"2026-12-24", 25, "2026-11-25", "2026-12-24"},
	} {
		if got, want := Of(c.day, on(t, c.today)), (Cycle{on(t, c.start), on(t, c.end)}); got != want {
			t.Errorf("day %d on %s: %v to %v, want %s to %s", c.day, c.today, got.Start, got.End, c.start, c.end)
		}
	}
}

// Every day belongs to one cycle, whatever the start day and the length of the month.
func TestCyclesFollowEachOther(t *testing.T) {
	last := on(t, "2032-12-31")
	for day := 1; day <= 31; day++ {
		c := Of(day, on(t, "2026-01-01"))
		for !c.Start.After(last) {
			next := c.Next(day)
			if next.Start != c.End.AddDays(1) || next.Prev(day) != c {
				t.Fatalf("day %d: %v is followed by %v", day, c, next)
			}
			for _, d := range []date.Date{c.Start, c.Start.AddDays(14), c.End} {
				if Of(day, d) != c || !c.Holds(d) {
					t.Fatalf("day %d: %v is not in %v", day, d, c)
				}
			}
			if length := c.Start.DaysUntil(c.End) + 1; length < 28 || length > 31 {
				t.Fatalf("day %d: %v has %d days", day, c, length)
			}
			if c.Holds(c.Start.AddDays(-1)) || c.Holds(c.End.AddDays(1)) {
				t.Fatalf("day %d: %v holds a day outside it", day, c)
			}
			c = next
		}
	}
}

func TestLeft(t *testing.T) {
	for _, c := range []struct {
		day       int
		today, by string
		want      int
	}{
		{25, "2026-12-29", "2027-01-24", 1},
		{25, "2026-12-29", "2027-01-25", 2},
		{25, "2026-12-29", "2027-07-20", 7},
		{25, "2026-12-29", "2028-08-31", 21},
		{25, "2026-12-29", "2027-11-30", 12},
		{1, "2026-12-29", "2026-12-31", 1},
		{25, "2026-12-29", "2026-12-20", 0},
	} {
		if got := Left(c.day, on(t, c.today), on(t, c.by)); got != c.want {
			t.Errorf("day %d, %s to %s: %d cycles, want %d", c.day, c.today, c.by, got, c.want)
		}
	}
}

func TestParseDay(t *testing.T) {
	for text, want := range map[string]int{"": 1, "1": 1, "31": 31} {
		if got, err := ParseDay(text); err != nil || got != want {
			t.Errorf("ParseDay(%q) = %d, %v", text, got, err)
		}
	}
	for _, bad := range []string{"0", "32", "-1", "x", "1.5"} {
		if _, err := ParseDay(bad); err == nil {
			t.Errorf("ParseDay(%q) should fail", bad)
		}
	}
}

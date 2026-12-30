package bills

import (
	"testing"

	"app/models"
)

// How a schedule is set in the form, and the dates it gives. 2 Jan 2027 is a Saturday.
func TestRepeat(t *testing.T) {
	today := on(t, "2026-12-29")
	for _, c := range []struct {
		name  string
		form  Fields
		until string
		want  string
	}{
		{"once", Fields{Due: "2027-01-05", Repeat: "once"}, "2028-01-01", "2027-01-05"},
		{"every 10 days", Fields{Due: "2027-01-05", Repeat: "day", Every: "10"}, "2027-02-10", "2027-01-05 2027-01-15 2027-01-25 2027-02-04"},
		{"every 2 weeks", Fields{Due: "2027-01-05", Repeat: "week", Every: "2"}, "2027-02-20", "2027-01-05 2027-01-19 2027-02-02 2027-02-16"},
		{"every 5 months", Fields{Due: "2027-01-31", Repeat: "month", Every: "5"}, "2028-05-01", "2027-01-31 2027-06-30 2027-11-30 2028-04-30"},
		{"every 2 years", Fields{Due: "2027-01-05", Repeat: "year", Every: "2"}, "2032-01-01", "2027-01-05 2029-01-05 2031-01-05"},
		{"twice a month", Fields{Due: "2027-01-05", Repeat: "month", On: []string{"15", "1"}}, "2027-02-28", "2027-01-15 2027-02-01 2027-02-15"},
		{"the last day", Fields{Due: "2027-01-05", Repeat: "month", On: []string{"last"}}, "2027-04-30", "2027-01-31 2027-02-28 2027-03-31 2027-04-30"},
		{"the last day and the 30th", Fields{Due: "2027-01-05", Repeat: "month", On: []string{"last", "30"}}, "2027-03-31", "2027-01-30 2027-01-31 2027-02-28 2027-03-30 2027-03-31"},
		{"the 2nd Friday", Fields{Due: "2027-01-05", Repeat: "month", On: []string{"2fri"}}, "2027-03-31", "2027-01-08 2027-02-12 2027-03-12"},
		{"the first and the last Monday", Fields{Due: "2027-01-05", Repeat: "month", On: []string{"1mon", "lastmon"}}, "2027-02-28", "2027-01-25 2027-02-01 2027-02-22"},
		// The month to count from is the one of the first date.
		{"set days, every 2 months", Fields{Due: "2027-01-20", Repeat: "month", Every: "2", On: []string{"1", "15"}}, "2027-05-01", "2027-02-01 2027-02-15 2027-04-01 2027-04-15"},
		{"before a weekend", Fields{Due: "2027-01-02", Repeat: "month", Weekend: "before"}, "2027-05-31", "2027-01-01 2027-02-02 2027-03-02 2027-04-02 2027-04-30"},
		{"after a weekend", Fields{Due: "2027-01-31", Repeat: "month", Weekend: "after"}, "2027-06-01", "2027-02-01 2027-03-01 2027-03-31 2027-04-30 2027-05-31"},
		{"every day, not on a weekend", Fields{Due: "2027-01-01", Repeat: "day", Weekend: "after"}, "2027-01-08", "2027-01-01 2027-01-04 2027-01-05 2027-01-06 2027-01-07 2027-01-08"},
		{"a set day on a weekend", Fields{Due: "2027-01-04", Repeat: "month", On: []string{"2"}, Weekend: "after"}, "2027-02-28", "2027-01-04 2027-02-02"},
		{"3 times", Fields{Due: "2027-01-05", Repeat: "week", Times: "3"}, "2028-01-01", "2027-01-05 2027-01-12 2027-01-19"},
		{"2 times, moved by a weekend", Fields{Due: "2027-01-02", Repeat: "month", Weekend: "after", Times: "2"}, "2028-01-01", "2027-01-04 2027-02-02"},
	} {
		c.form.Name, c.form.Pays = "Rent", models.ByTick
		v := read(Form{Fields: c.form}, today)
		if len(v.reason) > 0 {
			t.Errorf("%s: %+v", c.name, v.reason)
			continue
		}
		b := v.made("")
		if got := text(Schedule(b, on(t, "2026-01-01"), on(t, c.until))); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
		// Every one of them is a due date when it is asked for by itself, and so is its row.
		for _, d := range New(b, nil, today).dates(on(t, c.until)) {
			if !gives(b, d.On) || offWeekend(b, plainOf(b, d.On)) != d.On {
				t.Errorf("%s: %s is not a date of its own", c.name, d.On)
			}
		}
		// The form of the saved bill gives the same bill again, without a change.
		var again Fields
		again.RepeatOf(b)
		again.Name, again.Pays = c.form.Name, c.form.Pays
		saved := New(b, nil, today)
		again.Due = saved.FormDue().String()
		if b.EndsOn != nil && !Once(b) {
			again.Ends = b.EndsOn.String()
		}
		if now, _ := saved.with(read(Form{Fields: again, DueWas: again.Due}, today), false); !same(now, b) {
			t.Errorf("%s: opened and saved, it is %+v, not %+v", c.name, now, b)
		}
	}
}

// A new repeat goes on from the date that is next, and from the plain date behind it.
func TestChangeOfRepeat(t *testing.T) {
	bill := func(form Fields) Bill {
		form.Name, form.Pays = "Rent", models.ByTick
		return New(read(Form{Fields: form}, on(t, "2026-12-29")).made(""), nil, on(t, "2027-01-30"))
	}
	for _, c := range []struct {
		name     string
		from, to Fields
		moved    string
		want     string
	}{
		// The 31st is a Sunday, so it shows as 1 Feb.
		{"a weekend that does not matter any more", Fields{Due: "2027-01-31", Repeat: "month", Weekend: "after"}, Fields{Repeat: "month"}, "", "2027-01-31 2027-02-28 2027-03-31"},
		{"every 2 months", Fields{Due: "2027-01-31", Repeat: "month", Weekend: "after"}, Fields{Repeat: "month", Every: "2", Weekend: "after"}, "", "2027-02-01 2027-03-31"},
		{"to set days", Fields{Due: "2027-01-31", Repeat: "month"}, Fields{Repeat: "month", On: []string{"10", "20"}}, "", "2027-02-10 2027-02-20 2027-03-10 2027-03-20"},
		{"from set days", Fields{Due: "2027-01-31", Repeat: "month", On: []string{"10", "20"}}, Fields{Repeat: "month"}, "", "2027-02-10 2027-03-10"},
		{"another date", Fields{Due: "2027-01-31", Repeat: "month"}, Fields{Repeat: "week", Every: "3"}, "2027-02-20", "2027-02-20 2027-03-13"},
		{"no more after this one", Fields{Due: "2027-01-31", Repeat: "month"}, Fields{Repeat: "once"}, "", "2027-01-31"},
		{"from once", Fields{Due: "2027-01-31", Repeat: "once"}, Fields{Repeat: "month"}, "", "2027-01-31 2027-02-28 2027-03-31"},
		{"a number of times", Fields{Due: "2027-01-31", Repeat: "month"}, Fields{Repeat: "month", Times: "2"}, "", "2027-01-31 2027-02-28"},
	} {
		b := bill(c.from)
		was := b.FormDue().String()
		c.to.Name, c.to.Pays, c.to.Due = "Rent", models.ByTick, was
		if c.moved != "" {
			c.to.Due = c.moved
		}
		f := Form{Fields: c.to, DueWas: was}
		now, _ := b.with(read(f, b.today), f.moves())
		if got := text(Schedule(now, on(t, "2027-01-01"), on(t, "2027-03-31"))); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

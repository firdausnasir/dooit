// Package bills works out when each bill is due and what is still to pay, and saves
// what the owner does with them.
package bills

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"

	"app/cycle"
	"app/models"
)

// A plain date is what the repeat gives. A due date is that date after a weekend moved
// it. StartsOn and DueDay are plain, so a moved date never moves the ones after it.

// Schedule is every due date of a bill in a span. Both ends belong to the span.
func Schedule(b models.Bill, from, to date.Date) []date.Date {
	var out []date.Date
	for d, ok := Next(b, from); ok && !d.After(to); d, ok = Next(b, d.AddDays(1)) {
		out = append(out, d)
	}
	return out
}

// Next is the first due date on or after a day, if the bill still has one.
func Next(b models.Bill, onOrAfter date.Date) (date.Date, bool) {
	_, d := next(b, onOrAfter)
	return d, b.EndsOn == nil || !d.After(*b.EndsOn)
}

// First is the first due date of all.
func First(b models.Bill) date.Date { return offWeekend(b, b.StartsOn) }

// Last is the last due date of a bill that ends.
func Last(b models.Bill) date.Date {
	last := First(b)
	for d, ok := Next(b, last); ok; d, ok = Next(b, d.AddDays(1)) {
		last = d
	}
	return last
}

// next is the first due date on or after a day, as if the bill had no end, and the plain
// date behind it.
func next(b models.Bill, onOrAfter date.Date) (plain, due date.Date) {
	plain = nextPlain(b, onOrAfter.AddDays(-2)) // a Saturday can be due on the Monday
	for {
		if due = offWeekend(b, plain); !due.Before(onOrAfter) {
			return plain, due
		}
		plain = nextPlain(b, plain.AddDays(1))
	}
}

// nextPlain counts from the start every time, and never from the date before it. So the
// 31st comes back after a short month.
func nextPlain(b models.Bill, onOrAfter date.Date) date.Date {
	if !onOrAfter.After(b.StartsOn) {
		return b.StartsOn
	}
	if b.RepeatUnit != models.Month {
		step := b.RepeatEvery
		if b.RepeatUnit == models.Week {
			step *= 7
		}
		return b.StartsOn.AddDays((b.StartsOn.DaysUntil(onOrAfter) + step - 1) / step * step)
	}
	days := daysOf(b)
	for k := cycle.Months(b.StartsOn, onOrAfter) / b.RepeatEvery; ; k++ {
		if d, ok := firstIn(days, b.StartsOn, k*b.RepeatEvery, onOrAfter); ok {
			return d
		}
	}
}

// firstIn is the first of the days in one month that is not before a date.
func firstIn(days []monthDay, from date.Date, months int, onOrAfter date.Date) (date.Date, bool) {
	var first date.Date
	for _, day := range days {
		if d := day.in(from, months); !d.Before(onOrAfter) && (first.IsZero() || d.Before(first)) {
			first = d
		}
	}
	return first, !first.IsZero()
}

func daysOf(b models.Bill) []monthDay {
	if b.RepeatOn != nil {
		if days, ok := ReadDays(strings.Split(*b.RepeatOn, ",")); ok {
			return days
		}
	}
	return []monthDay{{b.DueDay, anyDay}}
}

func offWeekend(b models.Bill, d date.Date) date.Date {
	saturday, sunday := weekdayOf(d) == int(time.Saturday), weekdayOf(d) == int(time.Sunday)
	switch {
	case b.Weekend == models.BeforeWeekend && saturday:
		return d.AddDays(-1)
	case b.Weekend == models.BeforeWeekend && sunday:
		return d.AddDays(-2)
	case b.Weekend == models.AfterWeekend && saturday:
		return d.AddDays(2)
	case b.Weekend == models.AfterWeekend && sunday:
		return d.AddDays(1)
	}
	return d
}

// plainOf is the plain date behind a due date. A date that the bill does not give is its
// own.
func plainOf(b models.Bill, due date.Date) date.Date {
	if nextPlain(b, due) == due {
		return due
	}
	if plain, d := next(b, due); d == due {
		return plain
	}
	return due
}

// startOn is the first plain date that set days of a month give from a day on, in
// whichever month it is.
func startOn(b models.Bill, days []monthDay, due date.Date) date.Date {
	for months := -1; ; months++ {
		all := make([]date.Date, len(days))
		for i, day := range days {
			all[i] = day.in(due, months)
		}
		slices.SortFunc(all, compareDates)
		for _, d := range all {
			if !d.Before(due) || !offWeekend(b, d).Before(due) {
				return d
			}
		}
	}
}

// gives tells whether a day is one of the due dates.
func gives(b models.Bill, day date.Date) bool {
	d, ok := Next(b, day)
	return ok && d == day
}

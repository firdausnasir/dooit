// Package bills works out when each bill is due and what is still to pay, and saves
// what the owner does with them.
package bills

import (
	"go.laravel.com/date"

	"app/cycle"
	"app/models"
)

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
	d := next(b, onOrAfter)
	return d, b.EndsOn == nil || !d.After(*b.EndsOn)
}

// next counts from the start every time, and never from the date before it. So the
// 31st comes back after a short month.
func next(b models.Bill, onOrAfter date.Date) date.Date {
	if !onOrAfter.After(b.StartsOn) {
		return b.StartsOn
	}
	if b.RepeatUnit == models.Week {
		return b.StartsOn.AddDays((b.StartsOn.DaysUntil(onOrAfter) + 6) / 7 * 7)
	}
	k := cycle.Months(b.StartsOn, onOrAfter) / b.RepeatEvery
	for ; ; k++ {
		if d := cycle.AddMonths(b.StartsOn, k*b.RepeatEvery, b.DueDay); !d.Before(onOrAfter) {
			return d
		}
	}
}

// gives tells whether a day is one of the due dates.
func gives(b models.Bill, day date.Date) bool {
	d, ok := Next(b, day)
	return ok && d == day
}

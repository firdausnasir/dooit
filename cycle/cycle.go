// Package cycle works out the cycles that the owner counts in. A cycle is about one
// month long and starts on the same day of every month.
package cycle

import (
	"context"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/date"
)

// Malaysia decides what "today" is. Moments are stored in UTC.
var Malaysia = time.FixedZone("MYT", 8*60*60)

// Today is the date in Malaysia.
func Today(ctx context.Context) date.Date { return date.TodayIn(ctx, Malaysia) }

// DayOf is the date in Malaysia at a moment.
func DayOf(moment time.Time) date.Date { return date.Of(moment.In(Malaysia)) }

// ErrDay is shown to the owner.
var ErrDay = errors.New("The day must be from 1 to 31")

// Cycle is a span of days. Both days belong to it.
type Cycle struct{ Start, End date.Date }

// ParseDay reads a start day. Nothing saved means the 1st.
func ParseDay(text string) (int, error) {
	if text == "" {
		return 1, nil
	}
	day, err := strconv.Atoi(text)
	if err != nil || day < 1 || day > 31 {
		return 0, ErrDay
	}
	return day, nil
}

// Of is the cycle that holds a day.
func Of(day int, on date.Date) Cycle {
	month := monthOf(on)
	if on.Before(MonthDay(month, day)) {
		month--
	}
	return starting(month, day)
}

func (c Cycle) Next(day int) Cycle { return starting(monthOf(c.Start)+1, day) }
func (c Cycle) Prev(day int) Cycle { return starting(monthOf(c.Start)-1, day) }

func (c Cycle) Holds(d date.Date) bool { return !d.Before(c.Start) && !d.After(c.End) }

// Ends is the moment the cycle is over: midnight in Malaysia after its last day.
func (c Cycle) Ends() time.Time { return c.End.AddDays(1).In(Malaysia).UTC() }

// Left counts this cycle and the one that holds a day, with all between them. It is
// zero when that cycle is over.
func Left(day int, today, by date.Date) int {
	return max(0, monthOf(Of(day, by).Start)-monthOf(Of(day, today).Start)+1)
}

func starting(month, day int) Cycle {
	return Cycle{MonthDay(month, day), MonthDay(month+1, day).AddDays(-1)}
}

// monthOf counts months from the year 0, so that they can be added up.
func monthOf(d date.Date) int {
	t := d.In(time.UTC)
	return t.Year()*12 + int(t.Month()) - 1
}

// MonthDay is a day of a month that is counted from the year 0. A month that is too
// short gives its last day.
func MonthDay(month, day int) date.Date {
	first := time.Date(month/12, time.Month(month%12+1), 1, 0, 0, 0, 0, time.UTC)
	return date.Of(first.AddDate(0, 0, min(day, first.AddDate(0, 1, -1).Day())-1))
}

// Months is how many calendar months a date is after another one, whatever the days.
func Months(from, to date.Date) int { return monthOf(to) - monthOf(from) }

// AddMonths is a day in the month that comes some months after a date.
func AddMonths(from date.Date, months, day int) date.Date { return MonthDay(monthOf(from)+months, day) }

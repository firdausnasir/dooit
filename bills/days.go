package bills

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"

	"app/cycle"
)

// monthDay is one of the days of a month that a bill comes on: the 15th, the last day,
// the 2nd Friday or the last Friday.
type monthDay struct {
	nth     int // last is the end of the month
	weekday int // a time.Weekday, or anyDay
}

const (
	last   = 0
	anyDay = -1
)

var weekdays = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// ReadDays reads days as they are saved, such as "1", "last", "2fri" and "lastfri".
func ReadDays(list []string) ([]monthDay, bool) {
	var out []monthDay
	for _, text := range list {
		d, ok := readDay(text)
		if !ok {
			return nil, false
		}
		if !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return out, true
}

func readDay(text string) (monthDay, bool) {
	d, most := monthDay{weekday: anyDay}, 31
	for i, name := range weekdays {
		if rest, ok := strings.CutSuffix(text, name); ok {
			// A month does not always have a fifth Friday.
			text, d.weekday, most = rest, i, 4
		}
	}
	if text == "last" {
		return d, true
	}
	n, err := strconv.Atoi(text)
	d.nth = n
	return d, err == nil && n >= 1 && n <= most
}

func (d monthDay) String() string {
	text := "last"
	if d.nth != last {
		text = strconv.Itoa(d.nth)
	}
	if d.weekday != anyDay {
		text += weekdays[d.weekday]
	}
	return text
}

// words is the day in a sentence: "15th", "last day", "2nd Friday".
func (d monthDay) words() string {
	text := "last"
	if d.nth != last {
		text = Ordinal(d.nth)
	}
	switch {
	case d.weekday != anyDay:
		return text + " " + time.Weekday(d.weekday).String()
	case d.nth == last:
		return text + " day"
	}
	return text
}

// Ordinal is 1st, 2nd, 3rd, 4th.
func Ordinal(n int) string {
	end := "th"
	if n/10%10 != 1 {
		switch n % 10 {
		case 1:
			end = "st"
		case 2:
			end = "nd"
		case 3:
			end = "rd"
		}
	}
	return strconv.Itoa(n) + end
}

// in is the date in a month that is some months after another date. A month that is too
// short gives its last day.
func (d monthDay) in(from date.Date, months int) date.Date {
	if d.nth == last {
		end := cycle.AddMonths(from, months, 31)
		if d.weekday == anyDay {
			return end
		}
		return end.AddDays(-((weekdayOf(end) - d.weekday + 7) % 7))
	}
	if d.weekday == anyDay {
		return cycle.AddMonths(from, months, d.nth)
	}
	first := cycle.AddMonths(from, months, 1)
	return first.AddDays((d.weekday-weekdayOf(first)+7)%7 + (d.nth-1)*7)
}

func weekdayOf(d date.Date) int { return int(d.In(time.UTC).Weekday()) }

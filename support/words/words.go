// Package words writes dates, amounts and counts the way the screens say them.
package words

import (
	"strconv"
	"strings"

	"go.laravel.com/date"

	"app/cycle"
	"app/support/money"
)

// near is how many days a date may be away and still go without its year.
const near = 31

// Day is a date as short as it can be told apart: "3 Feb", or "30 Nov 2027" when it
// is in another year and more than a month away.
func Day(today, d date.Date) string {
	if d.Year != today.Year && !isNear(today, d) {
		return Full(d)
	}
	return d.Format("2 Jan")
}

// Full always has the year.
func Full(d date.Date) string { return d.Format("2 Jan 2006") }

// Weekday puts the day of the week in front of a date that is near: "Fri 1 Jan".
func Weekday(today, d date.Date) string {
	if isNear(today, d) {
		return d.Format("Mon 2 Jan")
	}
	return Day(today, d)
}

func isNear(today, d date.Date) bool { return max(today.DaysUntil(d), d.DaysUntil(today)) <= near }

// Away is how far away a date is: "Today", "In 3 days", "In 2 months".
func Away(today, d date.Date) string {
	switch days := today.DaysUntil(d); {
	case days == 0:
		return "Today"
	case days == 1:
		return "Tomorrow"
	case days == -1:
		return "Yesterday"
	case days < 0:
		return Count(-days, "day") + " ago"
	case days <= near:
		return "In " + Count(days, "day")
	default:
		return "In " + Count(days*10/304, "month") // a month has 30.4 days
	}
}

// Lower is a date inside a sentence, where today says more than its date.
func Lower(today, d date.Date) string {
	if d == today {
		return "today"
	}
	return Day(today, d)
}

// Span names a cycle by its dates: "25 Dec to 24 Jan".
func Span(today date.Date, c cycle.Cycle) string {
	start, end := Day(today, c.Start), Day(today, c.End)
	if year := " " + strconv.Itoa(c.End.Year); strings.HasSuffix(end, year) {
		start = strings.TrimSuffix(start, year)
	}
	return start + " to " + end
}

// MYR is an amount inside a sentence.
func MYR(cents int64) string { return money.Currency + " " + money.Display(cents) }

// Vary says how many payments have no known amount. It follows a total, or stands
// alone when no amount is known.
func Vary(n int, afterTotal bool) string {
	text := ""
	switch n {
	case 0:
		return ""
	case 1:
		text = "1 that varies"
	default:
		text = strconv.Itoa(n) + " that vary"
	}
	if afterTotal {
		return "+ " + text
	}
	return text
}

// Count is a number with its noun: "1 payment", "4 payments".
func Count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

// And lists things as a sentence does: "8 Oct, 8 Nov and 8 Dec".
func And(list []string) string {
	if len(list) < 2 {
		return strings.Join(list, "")
	}
	return strings.Join(list[:len(list)-1], ", ") + " and " + list[len(list)-1]
}

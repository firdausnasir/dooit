package bills

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"

	"app/cycle"
	"app/models"
)

type Status int

const (
	Upcoming Status = iota // today or later, and not paid
	Overdue                // from the day after the due date
	Paid
	Assumed // it paid by itself, as far as the app can know
)

// Date is one due date of a bill, as of today.
type Date struct {
	On        date.Date
	Status    Status
	Cents     *int64 // nil is not known
	PaidOn    *date.Date
	TickedAt  *time.Time
	Batch     string // the press that paid it
	ByItself  bool
	NeedsTick bool
}

// Bill is a bill with everything that happened to it, as of today.
type Bill struct {
	models.Bill
	today date.Date
	rows  map[date.Date]models.Due
}

func New(b models.Bill, rows []models.Due, today date.Date) Bill {
	out := Bill{Bill: b, today: today, rows: make(map[date.Date]models.Due, len(rows))}
	for _, row := range rows {
		out.rows[row.DueOn] = row
	}
	return out
}

// On is one due date. It is false for a day that the bill is not due on.
func (b Bill) On(day date.Date) (Date, bool) {
	row, ok := b.rows[day]
	switch {
	case ok:
		return b.fromRow(row), true
	case gives(b.Bill, day):
		return b.fromSchedule(day), true
	}
	return Date{}, false
}

func (b Bill) fromRow(row models.Due) Date {
	d := Date{On: row.DueOn, Cents: row.AmountCents, PaidOn: row.PaidOn, TickedAt: row.TickedAt, ByItself: row.ByItself}
	if row.Batch != nil {
		d.Batch = *row.Batch
	}
	switch row.Status {
	case models.DuePaid:
		d.Status = Paid
	case models.DueAssumed:
		d.Status = Assumed
	default:
		d.Status, d.NeedsTick = b.waiting(row.DueOn), true
		d.Cents = cmp.Or(d.Cents, b.AmountCents)
	}
	return d
}

// fromSchedule reads a date that nothing happened to.
func (b Bill) fromSchedule(day date.Date) Date {
	d := Date{On: day, Status: b.waiting(day), Cents: b.AmountCents, NeedsTick: b.Pays == models.ByTick}
	if b.Pays == models.Itself {
		d.ByItself, d.Status = true, Upcoming
		if !day.After(b.today) {
			d.Status, d.PaidOn = Assumed, &day
		}
	}
	return d
}

func (b Bill) waiting(day date.Date) Status {
	if day.Before(b.today) {
		return Overdue
	}
	return Upcoming
}

// dates is every due date up to a day, oldest first.
func (b Bill) dates(until date.Date) []Date {
	days := Schedule(b.Bill, First(b.Bill), until)
	for day := range b.rows {
		if !day.After(until) {
			days = append(days, day)
		}
	}
	slices.SortFunc(days, compareDates)
	days = slices.Compact(days)
	out := make([]Date, 0, len(days))
	for _, day := range days {
		if d, ok := b.On(day); ok {
			out = append(out, d)
		}
	}
	return out
}

// ToTick is what waits for the owner up to a day, oldest first.
func (b Bill) ToTick(until date.Date) []Date {
	return slices.DeleteFunc(b.dates(until), func(d Date) bool { return !d.NeedsTick })
}

func (b Bill) Overdue() []Date { return b.ToTick(b.today.AddDays(-1)) }

// Past is every payment, the newest due date first. A date that was ticked early is
// one of them.
func (b Bill) Past() []Date {
	until := b.today
	for day := range b.rows {
		if day.After(until) {
			until = day
		}
	}
	past := slices.DeleteFunc(b.dates(until), func(d Date) bool { return d.Status != Paid && d.Status != Assumed })
	slices.Reverse(past)
	return past
}

// Coming is the first date from today on that is not paid yet.
func (b Bill) Coming() (Date, bool) {
	day := b.today
	for {
		next, ok := Next(b.Bill, day)
		if !ok {
			return Date{}, false
		}
		if d, _ := b.On(next); d.Status == Upcoming {
			return d, true
		}
		day = next.AddDays(1)
	}
}

// FormDue is the date that the form starts with: the oldest one that waits for the
// owner, or else the next one. A bill that ended gets the date it would go on from.
func (b Bill) FormDue() date.Date {
	if waiting := b.ToTick(b.today); len(waiting) > 0 {
		return waiting[0].On
	}
	if next, ok := b.Coming(); ok {
		return next.On
	}
	return b.resumesOn()
}

// resumesOn is the next free date from today on, as if the bill had no end.
func (b Bill) resumesOn() date.Date {
	_, day := next(b.Bill, b.today)
	for {
		if _, taken := b.rows[day]; !taken {
			return day
		}
		_, day = next(b.Bill, day.AddDays(1))
	}
}

// Once tells whether the bill has one date only.
func Once(b models.Bill) bool { return b.EndsOn != nil && *b.EndsOn == First(b) }

// Latest is the newest tick that puts the bill under Paid in a cycle: one made in it,
// or for a due date in it.
func (b Bill) Latest(c cycle.Cycle) (Date, bool) {
	var latest Date
	for _, d := range b.Past() {
		if d.Status != Paid || d.ByItself || !c.Holds(d.On) && !c.Holds(tickDay(d)) {
			continue
		}
		if latest.TickedAt == nil || d.TickedAt != nil && d.TickedAt.After(*latest.TickedAt) {
			latest = d
		}
	}
	return latest, latest.TickedAt != nil
}

func tickDay(d Date) date.Date {
	if d.TickedAt == nil {
		return date.Date{}
	}
	return cycle.DayOf(*d.TickedAt)
}

// Caught tells whether a date that was overdue was ticked today.
func (b Bill) Caught() bool {
	return slices.ContainsFunc(b.Past(), func(d Date) bool {
		return d.Status == Paid && tickDay(d) == b.today && d.On.Before(b.today)
	})
}

// Group is where a bill stands on Bills. It is in one place at a time.
type Group int

const (
	GroupToPay Group = iota
	GroupPaid
	GroupLater
	GroupByItself
	GroupEnded
)

// Group checks in this order, and the first that fits wins. The screen has another
// order.
func (b Bill) Group(c cycle.Cycle) Group {
	if len(b.ToTick(c.End)) > 0 {
		return GroupToPay
	}
	if b.Pays == models.Itself {
		if b.EndsOn != nil && b.EndsOn.Before(b.today) {
			return GroupEnded
		}
		return GroupByItself
	}
	if _, ok := b.Latest(c); ok {
		return GroupPaid
	}
	if _, ok := b.Coming(); ok {
		return GroupLater
	}
	return GroupEnded
}

// Total is what is left to pay in a cycle.
type Total struct {
	Bills           int // each counts once, however many of its dates wait
	Overdue         int
	OverduePayments int
	Cents           int64
	Known           bool // at least one amount is
	Vary            int  // due dates without an amount
}

func Sum(all []Bill, c cycle.Cycle) Total {
	var t Total
	for _, b := range all {
		waiting := b.ToTick(c.End)
		if len(waiting) == 0 {
			continue
		}
		t.Bills++
		if overdue := len(b.Overdue()); overdue > 0 {
			t.Overdue++
			t.OverduePayments += overdue
		}
		for _, d := range waiting {
			if d.Cents == nil {
				t.Vary++
				continue
			}
			t.Known = true
			t.Cents += *d.Cents
		}
	}
	return t
}

// ByName compares names without regard to case.
func ByName(a, b string) int {
	return cmp.Or(strings.Compare(strings.ToLower(a), strings.ToLower(b)), strings.Compare(a, b))
}

func compareDates(a, b date.Date) int { return b.DaysUntil(a) }

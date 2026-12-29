package bills

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"

	"app/models"
	"app/support/money"
	"app/support/words"
)

// Fields is a bill as the form has it: every value as it was typed.
type Fields struct {
	Name         string      `json:"name"`
	Due          string      `json:"due"`
	Repeat       string      `json:"repeat"` // week, month, 2 to 24 for months, or year
	Pays         models.Pays `json:"pays"`
	Amount       string      `json:"amount"` // empty varies
	Subscription bool        `json:"subscription"`
	Ends         string      `json:"ends"`
	Note         string      `json:"note"`
}

// Form is what is sent to save a bill.
type Form struct {
	Fields
	Key    string // of a new bill
	DueWas string // the due date that the form of an edit was opened with
}

// moves tells whether the owner changed the due date. An old form of a bill that was
// ticked since then does not, so it never moves a schedule.
func (f Form) moves() bool { return f.DueWas == "" || f.Due != f.DueWas }

const (
	yearsBack  = 2
	yearsAhead = 10
	longestDue = 24 // months between two due dates
	noteLength = 500
)

// DueRange is the first and the last due date that can be picked.
func DueRange(today date.Date) (first, last date.Date) {
	return today.AddYears(-yearsBack), today.AddYears(yearsAhead)
}

// values is a form that was read.
type values struct {
	name   string
	due    date.Date
	unit   models.Unit
	every  int
	pays   models.Pays
	cents  *int64
	sub    bool
	ends   *date.Date
	note   *string
	reason validation.Errors
}

func read(f Form, today date.Date) values {
	v := values{pays: f.Pays, sub: f.Subscription}
	var err error
	if v.name, err = models.CleanName(f.Name); err != nil {
		v.reason.Add("name", err.Error())
	}
	v.readDates(f, today)
	var ok bool
	if v.unit, v.every, ok = readRepeat(f.Repeat); !ok {
		v.reason.Add("repeat", "Pick how often it comes.")
	}
	if !slices.Contains([]models.Pays{models.ByTick, models.Itself}, f.Pays) {
		v.reason.Add("pays", "Pick how it is paid.")
	}
	if v.cents, err = ReadAmount(f.Amount); err != nil {
		v.reason.Add("amount", err.Error())
	}
	if note := strings.TrimSpace(f.Note); utf8.RuneCountInString(note) > noteLength {
		v.reason.Add("note", "500 letters at most.")
	} else if note != "" {
		v.note = &note
	}
	return v
}

func (v *values) readDates(f Form, today date.Date) {
	const pick = "Pick a date."
	first, last := DueRange(today)
	due, err := date.Parse(strings.TrimSpace(f.Due))
	switch {
	case err != nil:
		v.reason.Add("due", pick)
	case f.moves() && (due.Before(first) || due.After(last)):
		v.reason.Add("due", "Pick a date between "+words.Full(first)+" and "+words.Full(last)+".")
	default:
		v.due = due
	}
	if strings.TrimSpace(f.Ends) == "" {
		return
	}
	ends, err := date.Parse(strings.TrimSpace(f.Ends))
	switch {
	case err != nil:
		v.reason.Add("ends", pick)
	case f.moves() && !v.due.IsZero() && ends.Before(v.due):
		v.reason.Add("ends", "This is before the due date.")
	default:
		v.ends = &ends
	}
}

func readRepeat(text string) (models.Unit, int, bool) {
	switch text {
	case "week":
		return models.Week, 1, true
	case "month":
		return models.Month, 1, true
	case "year":
		return models.Month, 12, true
	}
	every, err := strconv.Atoi(text)
	return models.Month, every, err == nil && every >= 2 && every <= longestDue
}

// Repeat is the choice of the form that a bill has.
func Repeat(b models.Bill) string {
	switch {
	case b.RepeatUnit == models.Week:
		return "week"
	case b.RepeatEvery == 1:
		return "month"
	case b.RepeatEvery == 12:
		return "year"
	}
	return strconv.Itoa(b.RepeatEvery)
}

// ReadAmount reads an amount that may stay empty, which means that it is not known.
func ReadAmount(text string) (*int64, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	cents, err := money.ParseTyped(text)
	if err != nil {
		return nil, err
	}
	return &cents, nil
}

// columns is what every save writes. The schedule is apart, since most edits keep it.
func (v values) columns() db.Values {
	return db.Values{
		"name": v.name, "amount_cents": v.cents, "subscription": v.sub, "pays": v.pays,
		"repeat_unit": v.unit, "repeat_every": v.every, "ends_on": v.ends, "note": v.note,
	}
}

// same tells whether a bill was made with these values.
func (v values) same(b models.Bill) bool {
	return v.name == b.Name && v.due == b.StartsOn && v.unit == b.RepeatUnit && v.every == b.RepeatEvery && v.pays == b.Pays &&
		v.sub == b.Subscription && equal(v.cents, b.AmountCents) && equal(v.ends, b.EndsOn) && equal(v.note, b.Note)
}

func equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

package bills

import (
	"cmp"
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
	Repeat       string      `json:"repeat"`  // once, day, week, month or year
	Every        string      `json:"every"`   // of them. Empty is 1
	On           []string    `json:"on"`      // set days of a month, see ReadDays. Empty is the day of Due
	Weekend      string      `json:"weekend"` // keep, before or after. Empty is keep
	Pays         models.Pays `json:"pays"`
	Amount       string      `json:"amount"` // empty varies
	Subscription bool        `json:"subscription"`
	Ends         string      `json:"ends"`
	Times        string      `json:"times"` // takes the place of Ends, and is saved as a date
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
	mostTimes  = 999
	noteLength = 500
)

// DueRange is the first and the last due date that can be picked.
func DueRange(today date.Date) (first, last date.Date) {
	return today.AddYears(-yearsBack), today.AddYears(yearsAhead)
}

// longest is how many of each there can be between two due dates: about ten years, and
// one year of days.
var longest = map[string]int{"day": 365, "week": 104, "month": 120, "year": 10}

// values is a form that was read.
type values struct {
	name    string
	due     date.Date
	repeat  string // empty when it could not be read
	unit    models.Unit
	every   int
	on      []monthDay
	weekend models.Weekend
	pays    models.Pays
	cents   *int64
	sub     bool
	ends    *date.Date
	times   int
	note    *string
	reason  validation.Errors
}

func read(f Form, today date.Date) values {
	v := values{pays: f.Pays, sub: f.Subscription}
	var err error
	if v.name, err = models.CleanName(f.Name); err != nil {
		v.reason.Add("name", err.Error())
	}
	v.readDates(f, today)
	v.readRepeat(f)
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

func (v *values) readRepeat(f Form) {
	most, every := longest[f.Repeat], 1
	switch text := strings.TrimSpace(f.Every); {
	case f.Repeat == "once":
		v.repeat, v.unit, v.every, v.weekend = f.Repeat, models.Month, 1, models.KeepWeekend
		return
	case most == 0:
		v.reason.Add("repeat", "Pick how often it comes.")
		return
	case text != "":
		var err error
		if every, err = strconv.Atoi(text); err != nil || every < 1 || every > most {
			v.reason.Add("every", "From 1 to "+strconv.Itoa(most)+".")
			return
		}
	}
	v.repeat, v.unit, v.every = f.Repeat, models.Unit(f.Repeat), every
	if f.Repeat == "year" {
		v.unit, v.every = models.Month, every*12
	}
	if f.Repeat == "month" {
		var ok bool
		if v.on, ok = ReadDays(f.On); !ok {
			v.reason.Add("on", "Pick the days again.")
		}
	}
	v.weekend = cmp.Or(models.Weekend(f.Weekend), models.KeepWeekend)
	if !slices.Contains([]models.Weekend{models.KeepWeekend, models.BeforeWeekend, models.AfterWeekend}, v.weekend) {
		v.reason.Add("weekend", "Pick what a weekend does.")
	}
	if text := strings.TrimSpace(f.Times); text != "" {
		var err error
		if v.times, err = strconv.Atoi(text); err != nil || v.times < 1 || v.times > mostTimes {
			v.reason.Add("times", "From 1 to "+strconv.Itoa(mostTimes)+".")
		}
	}
}

// schedule writes when the bill is due into b. start is a plain date, and without set days
// it is the first one. day is the day of the month to come back to.
func (v values) schedule(b *models.Bill, start date.Date, day int) {
	b.RepeatUnit, b.RepeatEvery, b.RepeatOn, b.Weekend = v.unit, v.every, nil, v.weekend
	b.StartsOn, b.DueDay = start, day
	if len(v.on) > 0 {
		days := make([]string, len(v.on))
		for i, d := range v.on {
			days[i] = d.String()
		}
		b.RepeatOn = new(strings.Join(days, ","))
		b.StartsOn = startOn(*b, v.on, start)
		b.DueDay = b.StartsOn.Day
	}
}

// end is the end date of the bill, counted from a due date when it was given as a number
// of times.
func (v values) end(b models.Bill, from date.Date) *date.Date {
	times := v.times
	if v.repeat == "once" {
		times = 1
	}
	if times == 0 {
		return v.ends
	}
	_, last := next(b, from)
	for range times - 1 {
		_, last = next(b, last.AddDays(1))
	}
	return &last
}

// RepeatOf puts how often a bill comes into the fields of its form.
func (f *Fields) RepeatOf(b models.Bill) {
	f.Repeat, f.Every, f.On, f.Weekend = string(b.RepeatUnit), strconv.Itoa(b.RepeatEvery), []string{}, string(b.Weekend)
	switch {
	case Once(b):
		f.Repeat, f.Every = "once", "1"
	case b.RepeatOn != nil:
		f.On = strings.Split(*b.RepeatOn, ",")
	case b.RepeatUnit == models.Month && b.RepeatEvery%12 == 0:
		f.Repeat, f.Every = "year", strconv.Itoa(b.RepeatEvery/12)
	}
}

// Days names the set days of a month of a bill: "1st", "2nd Friday".
func Days(b models.Bill) []string {
	if b.RepeatOn == nil {
		return nil
	}
	var out []string
	for _, d := range daysOf(b) {
		out = append(out, d.words())
	}
	return out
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

// columns is what every save writes, with the schedule of now.
func (v values) columns(now models.Bill) db.Values {
	return db.Values{
		"name": v.name, "amount_cents": v.cents, "subscription": v.sub, "pays": v.pays, "note": v.note,
		"repeat_unit": now.RepeatUnit, "repeat_every": now.RepeatEvery, "repeat_on": now.RepeatOn, "weekend": now.Weekend,
		"starts_on": now.StartsOn, "due_day": now.DueDay, "ends_on": now.EndsOn,
	}
}

// made is a new bill.
func (v values) made(key string) models.Bill {
	b := models.Bill{FormKey: key, Name: v.name, AmountCents: v.cents, Currency: money.Currency, Subscription: v.sub, Pays: v.pays, Note: v.note}
	v.schedule(&b, v.due, v.due.Day)
	b.EndsOn = v.end(b, First(b))
	return b
}

// same tells whether a bill was made with the same values.
func same(a, b models.Bill) bool {
	return a.Name == b.Name && a.Subscription == b.Subscription && a.Pays == b.Pays && equal(a.AmountCents, b.AmountCents) &&
		equal(a.EndsOn, b.EndsOn) && equal(a.Note, b.Note) && sameSchedule(a, b)
}

func sameSchedule(a, b models.Bill) bool {
	return a.StartsOn == b.StartsOn && a.DueDay == b.DueDay && sameRepeat(a, b)
}

func sameRepeat(a, b models.Bill) bool {
	return a.RepeatUnit == b.RepeatUnit && a.RepeatEvery == b.RepeatEvery && equal(a.RepeatOn, b.RepeatOn) && a.Weekend == b.Weekend
}

func equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

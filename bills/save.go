package bills

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/cycle"
	"app/models"
	"app/support/money"
	"app/support/reason"
	"app/support/words"
)

// ErrChanged means that a due date is not what it was when the screen was opened.
var ErrChanged = reason.Problem("This bill has changed. Check it")

// Read loads bills with their dates, as of today. Without ids it loads every bill.
func Read(ctx context.Context, ids ...int64) ([]Bill, error) {
	rows := model.Query[models.Bill]().OrderBy("id")
	dues := model.Query[models.Due]().OrderBy("due_on")
	if len(ids) > 0 {
		rows, dues = rows.WhereIn("id", ids), dues.WhereIn("bill_id", ids)
	}
	all, err := rows.Get(ctx)
	if err != nil {
		return nil, err
	}
	found, err := dues.Get(ctx)
	if err != nil {
		return nil, err
	}
	byBill := map[int64][]models.Due{}
	for _, d := range found {
		byBill[d.BillID] = append(byBill[d.BillID], d)
	}
	out, today := make([]Bill, len(all)), cycle.Today(ctx)
	for i, b := range all {
		out[i] = New(b, byBill[b.ID], today)
	}
	return out, nil
}

// find loads one bill, or answers that it is not here any more.
func find(ctx context.Context, id int64) (Bill, error) {
	b, err := model.Find[models.Bill](ctx, id)
	if err != nil {
		return Bill{}, err
	}
	rows, err := model.Query[models.Due]().WhereEq("bill_id", id).Get(ctx)
	return New(b, rows, cycle.Today(ctx)), err
}

// Save adds a bill, or changes the one with an id.
func Save(ctx context.Context, id int64, f Form) (models.Bill, error) {
	if id == 0 {
		return add(ctx, f)
	}
	return edit(ctx, id, f)
}

// add makes a bill once, however often its form is sent.
func add(ctx context.Context, f Form) (models.Bill, error) {
	if !models.IsFormKey(f.Key) {
		return models.Bill{}, reason.Problem("The request could not be read")
	}
	f.DueWas = ""
	v := read(f, cycle.Today(ctx))
	if err := reason.All(v.reason); err != nil {
		return models.Bill{}, err
	}
	b := v.made(f.Key)
	made, err := model.Query[models.Bill]().WhereEq("form_key", f.Key).First(ctx)
	switch {
	case err == nil && same(b, made):
		return made, nil
	case err == nil:
		return made, reason.Problem("This form is saved already, with other values. Open the bill to change it")
	case !db.IsNotFound(err):
		return made, err
	}
	return b, model.Create(ctx, &b)
}

func edit(ctx context.Context, id int64, f Form) (models.Bill, error) {
	b, err := find(ctx, id)
	if err != nil {
		return models.Bill{}, err
	}
	v := read(f, b.today)
	if err := reason.All(v.reason); err != nil {
		return b.Bill, err
	}
	now, first := b.with(v, f.moves())
	if f.moves() && b.paidOn(first) {
		return b.Bill, reason.Field("due", words.Day(b.today, first)+" is paid already.")
	}
	// Written down first, with the amount from before: an edit never changes the past.
	if err := b.settle(ctx); err != nil {
		return b.Bill, err
	}
	now, err = b.reschedule(ctx, now)
	if err != nil {
		return b.Bill, err
	}
	if !equal(v.cents, b.AmountCents) {
		if _, err := b.unpaid().Update(ctx, db.Values{"amount_cents": v.cents}); err != nil {
			return b.Bill, err
		}
	}
	saved := b.Bill
	return saved, model.Update(ctx, &saved, v.columns(now))
}

func (b Bill) paidOn(due date.Date) bool {
	d, _ := b.On(due)
	return d.Status == Paid || d.Status == Assumed
}

// settle gives every assumed date its row.
func (b Bill) settle(ctx context.Context) error {
	var rows []models.Due
	for _, d := range b.dates(b.today) {
		if _, has := b.rows[d.On]; !has && d.Status == Assumed {
			rows = append(rows, b.assumed(d))
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return model.InsertMany(ctx, rows)
}

func (b Bill) assumed(d Date) models.Due {
	return models.Due{BillID: b.ID, DueOn: d.On, Status: models.DueAssumed, AmountCents: d.Cents, Currency: money.Currency, PaidOn: d.PaidOn, ByItself: true}
}

// with is the bill as a form would make it, and the due date that the form is about. The
// due date only counts when the owner moved it, or when the repeat changes: the new one
// then starts from there.
func (b Bill) with(v values, moved bool) (now models.Bill, from date.Date) {
	now, from = b.Bill, v.due
	start, day := v.due, v.due.Day
	if !moved {
		// The day of the month from before stays, also when the form shows 28 Feb for
		// the 31st, or a Monday for the Sunday before it.
		start = plainOf(b.Bill, v.due)
		if day = start.Day; b.RepeatUnit == models.Month && b.RepeatOn == nil {
			day = b.DueDay
		}
	}
	if v.schedule(&now, start, day); !moved && sameRepeat(now, b.Bill) {
		now.StartsOn, now.DueDay = b.StartsOn, b.DueDay
	} else {
		from = First(now)
	}
	if v.repeat == "once" && !moved && Once(b.Bill) {
		return now, from // its end is its only date, which can be paid already
	}
	now.EndsOn = v.end(now, from)
	return now, from
}

// drops tells whether a date that waits goes away with the new schedule.
func (b Bill) drops(now models.Bill, on date.Date) bool {
	if now.EndsOn != nil && on.After(*now.EndsOn) {
		return true
	}
	return !sameSchedule(now, b.Bill) && !gives(now, on)
}

// reschedule takes away the unpaid dates that the bill no longer has, and gives the bill
// as it goes on from here.
func (b Bill) reschedule(ctx context.Context, now models.Bill) (models.Bill, error) {
	if sameSchedule(now, b.Bill) && b.goesOn(now.EndsOn) {
		// It ended and goes on. Dates that still wait stay, and none is made up for
		// the time it was over.
		now.StartsOn = plainOf(b.Bill, b.resumesOn())
		return now, b.keepWaiting(ctx)
	}
	for on, row := range b.rows {
		if row.Status != models.DueUnpaid || !b.drops(now, on) {
			continue
		}
		if err := model.Delete(ctx, &row); err != nil {
			return now, err
		}
	}
	return now, nil
}

func (b Bill) goesOn(ends *date.Date) bool {
	return b.EndsOn != nil && b.EndsOn.Before(b.today) && (ends == nil || ends.After(*b.EndsOn))
}

func (b Bill) keepWaiting(ctx context.Context) error {
	var rows []models.Due
	for _, d := range b.Overdue() {
		if _, has := b.rows[d.On]; !has {
			rows = append(rows, models.Due{BillID: b.ID, DueOn: d.On, Status: models.DueUnpaid, AmountCents: d.Cents, Currency: money.Currency})
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return model.InsertMany(ctx, rows)
}

func (b Bill) unpaid() *model.Builder[models.Due] {
	return model.Query[models.Due]().WhereEq("bill_id", b.ID).WhereEq("status", models.DueUnpaid)
}

// planned reads the dates of a form that may be half filled in.
func planned(f Form, today date.Date) (values, bool) {
	v := read(f, today)
	bad := slices.ContainsFunc([]string{"due", "every", "on", "weekend", "times", "ends"}, func(field string) bool { return len(v.reason.Messages(field)) > 0 })
	return v, v.repeat != "" && !bad
}

// Planned is the schedule that a form makes, and the date it shows it from. b is nil for a
// new bill.
func Planned(today date.Date, b *Bill, f Form) (now models.Bill, from date.Date, ok bool) {
	v, ok := planned(f, today)
	switch {
	case !ok:
		return models.Bill{}, date.Date{}, false
	case b == nil:
		made := v.made("")
		return made, First(made), true
	}
	now, from = b.with(v, f.moves())
	return now, from, true
}

// Replaces is how many overdue dates go away when a form is saved. A form without a
// whole due date or a repeat replaces nothing.
func (b Bill) Replaces(f Form) int {
	v, ok := planned(f, b.today)
	if !ok {
		return 0
	}
	now, _ := b.with(v, f.moves())
	gone := 0
	for _, d := range b.Overdue() {
		if b.drops(now, d.On) {
			gone++
		}
	}
	return gone
}

// Delete removes a bill and everything that was paid on it.
func Delete(ctx context.Context, id int64) (models.Bill, error) {
	b, err := model.Find[models.Bill](ctx, id)
	if err != nil {
		return b, err
	}
	return b, model.Delete(ctx, &b)
}

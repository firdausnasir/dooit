package bills

import (
	"context"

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
	made, err := model.Query[models.Bill]().WhereEq("form_key", f.Key).First(ctx)
	switch {
	case err == nil && v.same(made):
		return made, nil
	case err == nil:
		return made, reason.Problem("This form is saved already, with other values. Open the bill to change it")
	case !db.IsNotFound(err):
		return made, err
	}
	b := models.Bill{
		FormKey: f.Key, Name: v.name, AmountCents: v.cents, Currency: money.Currency, Subscription: v.sub, Pays: v.pays,
		RepeatUnit: v.unit, RepeatEvery: v.every, StartsOn: v.due, DueDay: v.due.Day, EndsOn: v.ends, Note: v.note,
	}
	return b, model.Create(ctx, &b)
}

func edit(ctx context.Context, id int64, f Form) (models.Bill, error) {
	b, err := find(ctx, id)
	if err != nil {
		return models.Bill{}, err
	}
	v := read(f, b.today)
	if f.moves() && b.paidOn(v.due) {
		v.reason.Add("due", words.Day(b.today, v.due)+" is paid already.")
	}
	if err := reason.All(v.reason); err != nil {
		return b.Bill, err
	}
	// Written down first, with the amount from before: an edit never changes the past.
	if err := b.settle(ctx); err != nil {
		return b.Bill, err
	}
	columns := v.columns()
	if err := b.reschedule(ctx, v, f.moves(), columns); err != nil {
		return b.Bill, err
	}
	if !equal(v.cents, b.AmountCents) {
		if _, err := b.unpaid().Update(ctx, db.Values{"amount_cents": v.cents}); err != nil {
			return b.Bill, err
		}
	}
	saved := b.Bill
	return saved, model.Update(ctx, &saved, columns)
}

func (b Bill) paidOn(due date.Date) bool {
	if due.IsZero() {
		return false
	}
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

// with is the bill as a form would make it. The due date only counts when the owner
// moved it, or when the repeat changes: the new one then starts from there.
func (b Bill) with(v values, moved bool) models.Bill {
	now := b.Bill
	now.RepeatUnit, now.RepeatEvery, now.EndsOn = v.unit, v.every, v.ends
	if moved || v.unit != b.RepeatUnit || v.every != b.RepeatEvery {
		now.StartsOn = v.due
		if moved || b.RepeatUnit == models.Week {
			now.DueDay = v.due.Day
		}
	}
	return now
}

func (b Bill) keepsSchedule(now models.Bill) bool {
	return now.StartsOn == b.StartsOn && now.DueDay == b.DueDay && now.RepeatUnit == b.RepeatUnit && now.RepeatEvery == b.RepeatEvery
}

// drops tells whether a date that waits goes away with the new schedule.
func (b Bill) drops(now models.Bill, on date.Date) bool {
	if now.EndsOn != nil && on.After(*now.EndsOn) {
		return true
	}
	return !b.keepsSchedule(now) && !gives(now, on)
}

// reschedule puts the start of the schedule into the columns, and takes away the
// unpaid dates that the bill no longer has.
func (b Bill) reschedule(ctx context.Context, v values, moved bool, columns db.Values) error {
	now := b.with(v, moved)
	if b.keepsSchedule(now) && b.goesOn(v.ends) {
		// It ended and goes on. Dates that still wait stay, and none is made up for
		// the time it was over.
		if err := b.keepWaiting(ctx); err != nil {
			return err
		}
		columns["starts_on"] = b.resumesOn()
		return nil
	}
	columns["starts_on"], columns["due_day"] = now.StartsOn, now.DueDay
	for on, row := range b.rows {
		if row.Status != models.DueUnpaid || !b.drops(now, on) {
			continue
		}
		if err := model.Delete(ctx, &row); err != nil {
			return err
		}
	}
	return nil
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

// Replaces is how many overdue dates go away when a form is saved. A form without a
// whole due date or a repeat replaces nothing.
func (b Bill) Replaces(f Form) int {
	v := read(f, b.today)
	if v.due.IsZero() || v.unit == "" || v.every == 0 {
		return 0
	}
	now, gone := b.with(v, f.moves()), 0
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

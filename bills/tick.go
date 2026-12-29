package bills

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/cycle"
	"app/models"
	"app/support/money"
	"app/support/reason"
)

// Pick is one due date to mark paid.
type Pick struct {
	Bill  int64
	Due   date.Date
	Typed bool   // an amount was sent, which may be empty
	Cents *int64 // what was typed
}

// PaidOn is the day that ticked dates were paid on.
type PaidOn struct {
	OnDue bool // each on its own due date
	Day   date.Date
}

// ReadPaidOn reads "due", "today" or a date.
func ReadPaidOn(text string, today date.Date) (PaidOn, error) {
	switch text {
	case "due":
		return PaidOn{OnDue: true}, nil
	case "today":
		return PaidOn{Day: today}, nil
	}
	day, err := ReadPastDay(text, today)
	return PaidOn{Day: day}, err
}

// ReadPastDay reads the day of a payment. It is never after today.
func ReadPastDay(text string, today date.Date) (date.Date, error) {
	day, err := date.Parse(text)
	switch {
	case err != nil:
		return day, reason.Field("paidOn", "Pick a date.")
	case day.After(today):
		return day, reason.Field("paidOn", "Pick today or an earlier day.")
	}
	return day, nil
}

func (p PaidOn) of(due, today date.Date) date.Date {
	if !p.OnDue {
		return p.Day
	}
	if due.After(today) {
		return today // ticked early
	}
	return due
}

// Done is what one press marked paid.
type Done struct {
	Batch    string
	Payments int
	Bill     string // the name, when it was one bill
	Cents    *int64 // of a single payment
	PaidOn   date.Date
}

// Tick marks due dates paid, all of them or none. One that is paid already stays as it
// is and is no error: it is the same press again, or the same press on another device.
func Tick(ctx context.Context, picks []Pick, paidOn PaidOn) (Done, error) {
	if len(picks) == 0 {
		return Done{}, reason.Problem("Pick at least one date")
	}
	byID, err := picked(ctx, picks)
	if err != nil {
		return Done{}, err
	}
	batch, today := newBatch(), cycle.Today(ctx)
	var written, already []Date
	for _, p := range once(picks) {
		b := byID[p.Bill]
		d, _ := b.On(p.Due)
		switch {
		case d.Status == Paid:
			already = append(already, d)
			continue
		case !d.NeedsTick:
			return Done{}, ErrChanged
		}
		if p.Typed {
			d.Cents = p.Cents
		}
		d.PaidOn, d.Batch = new(paidOn.of(p.Due, today)), batch
		if err := b.pay(ctx, d); err != nil {
			return Done{}, err
		}
		written = append(written, d)
	}
	if len(written) == 0 {
		written = already
	}
	return done(written, byID), nil
}

// once leaves out a date that is picked a second time.
func once(picks []Pick) []Pick {
	var out []Pick
	for _, p := range picks {
		if !slices.ContainsFunc(out, func(q Pick) bool { return q.Bill == p.Bill && q.Due == p.Due }) {
			out = append(out, p)
		}
	}
	return out
}

func picked(ctx context.Context, picks []Pick) (map[int64]Bill, error) {
	var ids []int64
	for _, p := range picks {
		if !slices.Contains(ids, p.Bill) {
			ids = append(ids, p.Bill)
		}
	}
	found, err := Read(ctx, ids...)
	if err != nil {
		return nil, err
	}
	if len(found) != len(ids) {
		return nil, &db.NotFoundError{}
	}
	byID := make(map[int64]Bill, len(found))
	for _, b := range found {
		byID[b.ID] = b
	}
	return byID, nil
}

func done(dates []Date, byID map[int64]Bill) Done {
	out := Done{Batch: dates[0].Batch, Payments: len(dates), Cents: dates[0].Cents}
	if dates[0].PaidOn != nil {
		out.PaidOn = *dates[0].PaidOn
	}
	if len(byID) == 1 {
		for _, b := range byID {
			out.Bill = b.Name
		}
	}
	return out
}

func (b Bill) pay(ctx context.Context, d Date) error {
	now := date.Now(ctx).UTC()
	if row, has := b.rows[d.On]; has {
		return model.Update(ctx, &row, db.Values{"status": models.DuePaid, "amount_cents": d.Cents, "paid_on": d.PaidOn, "ticked_at": now, "batch": d.Batch})
	}
	return model.Create(ctx, &models.Due{BillID: b.ID, DueOn: d.On, Status: models.DuePaid, AmountCents: d.Cents, Currency: money.Currency,
		PaidOn: d.PaidOn, TickedAt: &now, Batch: &d.Batch})
}

func newBatch() string {
	key := make([]byte, 16)
	rand.Read(key) // never fails
	return hex.EncodeToString(key)
}

// Undone is what an undo took back.
type Undone struct {
	Payments int
	Bill     string // the name, when it was one bill
	Waits    bool   // the dates need a tick again
}

// UndoTick takes back a whole press, or with a bill the part of it that is that
// bill's. When nothing is left of it, it was undone already.
func UndoTick(ctx context.Context, batch string, bill int64) (Undone, error) {
	rows, err := pressed(ctx, batch, bill)
	if err != nil || len(rows) == 0 {
		return Undone{}, err
	}
	picks := make([]Pick, len(rows))
	for i, row := range rows {
		picks[i] = Pick{Bill: row.BillID}
	}
	byID, err := picked(ctx, picks)
	if err != nil {
		return Undone{}, err
	}
	out := Undone{Payments: len(rows)}
	for _, row := range rows {
		b := byID[row.BillID]
		if out.Bill = b.Name; len(byID) > 1 {
			out.Bill = ""
		}
		waits, err := b.unpay(ctx, row)
		if err != nil {
			return Undone{}, err
		}
		out.Waits = out.Waits || waits
	}
	return out, nil
}

func pressed(ctx context.Context, batch string, bill int64) ([]models.Due, error) {
	query := model.Query[models.Due]().WhereEq("batch", batch).WhereEq("status", models.DuePaid)
	if bill != 0 {
		if _, err := model.Find[models.Bill](ctx, bill); err != nil {
			return nil, err
		}
		query = query.WhereEq("bill_id", bill)
	}
	return query.OrderBy("id").Get(ctx)
}

// unpay puts a date back to how it was before its tick, and tells whether it waits
// for the owner again. The row only stays when the schedule alone would not bring
// the date back.
func (b Bill) unpay(ctx context.Context, row models.Due) (bool, error) {
	if !row.ByItself && gives(b.Bill, row.DueOn) {
		return b.fromSchedule(row.DueOn).NeedsTick, model.Delete(ctx, &row)
	}
	return true, model.Update(ctx, &row, db.Values{"status": models.DueUnpaid, "amount_cents": nil, "paid_on": nil, "ticked_at": nil, "batch": nil})
}

// Correct changes one past payment, and nothing else.
func Correct(ctx context.Context, bill int64, due date.Date, cents *int64, paidOn date.Date) (models.Bill, error) {
	b, d, err := dueOf(ctx, bill, due)
	if err != nil {
		return b.Bill, err
	}
	if d.Status != Paid && d.Status != Assumed {
		return b.Bill, ErrChanged
	}
	if row, has := b.rows[due]; has {
		return b.Bill, model.Update(ctx, &row, db.Values{"amount_cents": cents, "paid_on": paidOn})
	}
	d.Cents, d.PaidOn = cents, &paidOn
	return b.Bill, model.Create(ctx, new(b.assumed(d)))
}

// NotPaid says that a payment the app assumed did not happen. The date needs a tick
// from now on, and the next one is assumed as usual.
func NotPaid(ctx context.Context, bill int64, due date.Date) (models.Bill, error) {
	b, d, err := dueOf(ctx, bill, due)
	if err != nil || d.NeedsTick && d.ByItself {
		return b.Bill, err // the second time changes nothing
	}
	if d.Status != Assumed {
		return b.Bill, ErrChanged
	}
	if row, has := b.rows[due]; has {
		return b.Bill, model.Update(ctx, &row, db.Values{"status": models.DueUnpaid, "paid_on": nil, "by_itself": true})
	}
	return b.Bill, model.Create(ctx, &models.Due{BillID: b.ID, DueOn: due, Status: models.DueUnpaid, AmountCents: d.Cents, Currency: money.Currency, ByItself: true})
}

// AssumeAgain takes back NotPaid.
func AssumeAgain(ctx context.Context, bill int64, due date.Date) (models.Bill, error) {
	b, d, err := dueOf(ctx, bill, due)
	if err != nil || d.Status == Assumed {
		return b.Bill, err
	}
	row, has := b.rows[due]
	if !has || !d.NeedsTick || !d.ByItself {
		return b.Bill, ErrChanged
	}
	return b.Bill, model.Update(ctx, &row, db.Values{"status": models.DueAssumed, "amount_cents": d.Cents, "paid_on": due})
}

func dueOf(ctx context.Context, bill int64, due date.Date) (Bill, Date, error) {
	b, err := find(ctx, bill)
	if err != nil {
		return b, Date{}, err
	}
	d, ok := b.On(due)
	if !ok {
		return b, d, ErrChanged
	}
	return b, d, nil
}

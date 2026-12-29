// Package dues corrects one payment that is past.
package dues

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/bills"
	"app/cycle"
	"app/handlers/input"
	"app/handlers/state"
	"app/models"
	"app/support/reason"
	"app/view"
)

type payment struct {
	Amount string `json:"amount"` // empty is not known
	PaidOn string `json:"paidOn"`
}

// Update changes the amount and the day of one payment.
func Update(r *web.Request) *web.Response {
	body, err := input.Read[payment](r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	cents, err := bills.ReadAmount(body.Amount)
	if err != nil {
		return state.After(r, reason.Field("amount", err.Error()), view.Toast{})
	}
	paidOn, err := bills.ReadPastDay(body.PaidOn, cycle.Today(r))
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	return change(r, view.Corrected, func(ctx context.Context, bill int64, due date.Date) (models.Bill, error) {
		return bills.Correct(ctx, bill, due, cents, paidOn)
	})
}

// NotPaid says that a payment the app assumed did not happen.
func NotPaid(r *web.Request) *web.Response { return change(r, view.NotPaid, bills.NotPaid) }

// AssumeAgain takes that back.
func AssumeAgain(r *web.Request) *web.Response {
	return change(r, view.AssumedAgain, bills.AssumeAgain)
}

// change saves something about the due date in the address.
func change(r *web.Request, say func(b models.Bill, due date.Date) view.Toast, save func(ctx context.Context, bill int64, due date.Date) (models.Bill, error)) *web.Response {
	id, err := input.ID(r, "bill")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	due, err := input.Day(r, "due")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var b models.Bill
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		b, err = save(ctx, id, due)
		return err
	})
	return state.After(r, err, say(b, due))
}

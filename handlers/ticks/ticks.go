// Package ticks marks due dates paid, and takes that back.
package ticks

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/bills"
	"app/cycle"
	"app/handlers/input"
	"app/handlers/state"
	"app/support/reason"
	"app/view"
)

type tick struct {
	Dates []struct {
		Bill   int64     `json:"bill"`
		Due    date.Date `json:"due"`
		Amount *string   `json:"amount"` // the bill's own when it is not sent, and not known when it is empty
	} `json:"dates"`
	PaidOn string `json:"paidOn"`
}

func Store(r *web.Request) *web.Response {
	toast, err := store(r)
	return state.After(r, err, toast)
}

func store(r *web.Request) (view.Toast, error) {
	body, err := input.Read[tick](r)
	if err != nil {
		return view.Toast{}, err
	}
	picks, err := body.picks()
	if err != nil {
		return view.Toast{}, err
	}
	paidOn, err := bills.ReadPaidOn(body.PaidOn, cycle.Today(r))
	if err != nil {
		return view.Toast{}, err
	}
	var done bills.Done
	s, err := state.Write(r, func(ctx context.Context) (err error) {
		done, err = bills.Tick(ctx, picks, paidOn)
		return err
	})
	if err != nil {
		return view.Toast{}, err
	}
	return view.Ticked(s, done), nil
}

func (t tick) picks() ([]bills.Pick, error) {
	var invalid validation.Errors
	out := make([]bills.Pick, len(t.Dates))
	for i, d := range t.Dates {
		out[i] = bills.Pick{Bill: d.Bill, Due: d.Due, Typed: d.Amount != nil}
		if d.Amount == nil {
			continue
		}
		cents, err := bills.ReadAmount(*d.Amount)
		if err != nil {
			invalid.Add("dates."+strconv.Itoa(i)+".amount", err.Error())
		}
		out[i].Cents = cents
	}
	return out, reason.All(invalid)
}

// Destroy takes back a whole press.
func Destroy(r *web.Request) *web.Response { return undo(r, 0) }

// DestroyOfBill takes back what a press did to one bill.
func DestroyOfBill(r *web.Request) *web.Response {
	id, err := input.ID(r, "bill")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	return undo(r, id)
}

func undo(r *web.Request, bill int64) *web.Response {
	var undone bills.Undone
	_, err := state.Write(r, func(ctx context.Context) (err error) {
		undone, err = bills.UndoTick(ctx, r.PathValue("batch"), bill)
		return err
	})
	return state.After(r, err, view.Unticked(undone))
}

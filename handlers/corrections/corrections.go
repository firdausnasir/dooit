// Package corrections sets the balance of a pool to what it really is.
package corrections

import (
	"context"

	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/models"
	"app/pools"
	"app/view"
)

type correction struct {
	Balance string `json:"balance"`
	Seen    string `json:"seen"`
}

func Store(r *web.Request) *web.Response {
	id, err := input.ID(r, "pool")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	f, err := input.Read[correction](r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	balance, err := input.Amount("balance", f.Balance, "Enter the balance.")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	seen, err := pools.ReadSeen(f.Seen)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var done pools.Change
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		done, err = pools.CorrectTo(ctx, id, balance, seen)
		return err
	})
	return state.After(r, err, view.BalanceIs(done))
}

// Destroy removes the last correction.
func Destroy(r *web.Request) *web.Response {
	id, err := input.ID(r, "pool")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	entry, err := input.ID(r, "entry")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var done pools.Change
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		done, _, err = pools.Remove(ctx, id, entry, models.Correction)
		return err
	})
	return state.After(r, err, view.BalanceIs(done))
}

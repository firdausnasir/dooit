// Package amounts records money that was put into a pool.
package amounts

import (
	"context"

	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/models"
	"app/pools"
	"app/view"
)

type amount struct {
	Amount string `json:"amount"`
	Rest   bool   `json:"rest"` // skip the rest of this cycle in the same step
	Seen   string `json:"seen"`
}

func Store(r *web.Request) *web.Response {
	id, err := input.ID(r, "pool")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	f, err := input.Read[amount](r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	cents, seen, err := f.read()
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var done pools.Change
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		done, err = pools.PutIn(ctx, id, cents, f.Rest, seen)
		return err
	})
	return state.After(r, err, view.PutIn(done, cents, f.Rest))
}

func (f amount) read() (int64, pools.Seen, error) {
	cents, err := input.Amount("amount", f.Amount, "Enter an amount.")
	if err != nil {
		return 0, pools.Seen{}, err
	}
	seen, err := pools.ReadSeen(f.Seen)
	return cents, seen, err
}

type changed struct {
	Amount string `json:"amount"`
	Seen   string `json:"seen"`
}

// Update replaces an amount. It stays on its day.
func Update(r *web.Request) *web.Response {
	pool, entry, err := ids(r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	f, err := input.Read[changed](r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	cents, seen, err := amount{Amount: f.Amount, Seen: f.Seen}.read()
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var done pools.Change
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		done, err = pools.ChangeAmount(ctx, pool, entry, cents, seen)
		return err
	})
	return state.After(r, err, view.AmountChanged(done))
}

func Destroy(r *web.Request) *web.Response {
	pool, entry, err := ids(r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var done pools.Change
	var e models.PoolEntry
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		done, e, err = pools.Remove(ctx, pool, entry, models.PutIn)
		return err
	})
	return state.After(r, err, view.AmountRemoved(done, e.Cents))
}

func ids(r *web.Request) (pool, entry int64, err error) {
	if pool, err = input.ID(r, "pool"); err != nil {
		return 0, 0, err
	}
	entry, err = input.ID(r, "entry")
	return pool, entry, err
}

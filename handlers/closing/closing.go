// Package closing ends a pool, and opens it again.
package closing

import (
	"context"

	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/pools"
	"app/view"
)

func Store(r *web.Request) *web.Response { return change(r, pools.Close, view.PoolClosed) }

func Destroy(r *web.Request) *web.Response { return change(r, pools.Reopen, view.PoolReopened) }

func change(r *web.Request, save func(ctx context.Context, id int64) (pools.Pool, error), say func(pools.Pool) view.Toast) *web.Response {
	id, err := input.ID(r, "pool")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var p pools.Pool
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		p, err = save(ctx, id)
		return err
	})
	return state.After(r, err, say(p))
}

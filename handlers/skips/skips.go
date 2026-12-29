// Package skips lets a pool go without money, or without the rest of it, for one cycle.
package skips

import (
	"context"

	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/pools"
	"app/view"
)

type skip struct {
	Seen string `json:"seen"`
}

func Store(r *web.Request) *web.Response {
	id, err := input.ID(r, "pool")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	f, err := input.Read[skip](r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	seen, err := pools.ReadSeen(f.Seen)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	return change(r, view.Skipped, func(ctx context.Context) (pools.Change, error) { return pools.Skip(ctx, id, seen) })
}

func Destroy(r *web.Request) *web.Response {
	pool, err := input.ID(r, "pool")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	id, err := input.ID(r, "skip")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	return change(r, view.SkipRemoved, func(ctx context.Context) (pools.Change, error) { return pools.RemoveSkip(ctx, pool, id) })
}

func change(r *web.Request, say func(pools.Change) view.Toast, save func(ctx context.Context) (pools.Change, error)) *web.Response {
	var done pools.Change
	_, err := state.Write(r, func(ctx context.Context) (err error) {
		done, err = save(ctx)
		return err
	})
	return state.After(r, err, say(done))
}

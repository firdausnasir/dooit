// Package changes takes back a change to a pool.
package changes

import (
	"context"

	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/pools"
	"app/view"
)

// Destroy works while nothing else changed the pool after it.
func Destroy(r *web.Request) *web.Response {
	id, err := input.ID(r, "pool")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	version, err := input.ID(r, "version")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var p pools.Pool
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		p, err = pools.UndoChange(ctx, id, int(version))
		return err
	})
	return state.After(r, err, view.ChangeUndone(p))
}

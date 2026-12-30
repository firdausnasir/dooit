// Package pools shows the savings pools, and saves what a form has.
package pools

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/book"
	"app/handlers/input"
	"app/handlers/state"
	"app/models"
	"app/pools"
	"app/view"
)

func Index(r *web.Request) *web.Response {
	s, err := state.Now(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Pools/Index", inertia.Props{"list": view.Pools(s)})
}

func Show(r *web.Request) *web.Response {
	s, p, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Pools/Show", inertia.Props{"list": view.Pools(s), "pool": view.Pool(s, *p)})
}

func Create(r *web.Request) *web.Response {
	s, err := state.Now(r)
	if err != nil {
		return web.Fail(err)
	}
	return form(s, nil)
}

func Edit(r *web.Request) *web.Response {
	s, p, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	return form(s, p)
}

func form(s *book.State, p *pools.Pool) *web.Response {
	return inertia.Render("Pools/Form", inertia.Props{"list": view.Pools(s), "form": view.PoolFormOf(s, p)})
}

// find is the pool in the address.
func find(r *web.Request) (*book.State, *pools.Pool, error) {
	id, err := input.ID(r, "pool")
	if err != nil {
		return nil, nil, err
	}
	s, err := state.Now(r)
	if err != nil {
		return nil, nil, err
	}
	p := byID(s, id)
	if p == nil {
		return nil, nil, &web.Error{Status: http.StatusNotFound}
	}
	return s, p, nil
}

func byID(s *book.State, id int64) *pools.Pool {
	if i := slices.IndexFunc(s.Pools, func(p pools.Pool) bool { return p.ID == id }); i >= 0 {
		return &s.Pools[i]
	}
	return nil
}

type fields struct {
	view.PoolFields
	CyclesWas string `json:"cyclesWas"`
	Key       string `json:"key"`
}

func Store(r *web.Request) *web.Response {
	p, err := save(r, 0)
	return state.To(r, err, view.PoolSaved(p.Name), "pools.index")
}

func Update(r *web.Request) *web.Response {
	id, err := input.ID(r, "pool")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	p, err := save(r, id)
	return state.To(r, err, view.PoolSaved(p.Name), "pools.show", id)
}

func save(r *web.Request, id int64) (p models.Pool, err error) {
	f, err := input.Read[fields](r)
	if err != nil {
		return p, err
	}
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		p, err = pools.Save(ctx, id, pools.Form{Name: f.Name, Balance: f.Balance, Goal: f.Goal, Cycles: f.Cycles, CyclesWas: f.CyclesWas, Key: f.Key})
		return err
	})
	return p, err
}

func Destroy(r *web.Request) *web.Response {
	id, err := input.ID(r, "pool")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var p models.Pool
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		p, err = pools.Delete(ctx, id)
		return err
	})
	return state.To(r, err, view.Deleted(p.Name), "pools.index")
}

// Hint says what a goal and a number of cycles will ask for, while they are typed.
func Hint(r *web.Request) *web.Response {
	s, err := state.Now(r)
	if err != nil {
		return web.Fail(err)
	}
	q := r.URL.Query()
	id, _ := strconv.ParseInt(q.Get("pool"), 10, 64) // none for a new pool
	return web.JSON(view.PoolHintOf(s, byID(s, id), view.PoolFields{Balance: q.Get("balance"), Goal: q.Get("goal"), Cycles: q.Get("cycles")}, q.Get("cyclesWas")))
}

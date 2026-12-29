// Package home is the first screen: what is left to pay, and what to put in.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/state"
	"app/view"
)

// Index is another page while Dooit holds nothing at all.
func Index(r *web.Request) *web.Response {
	s, err := state.Now(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(s.Bills)+len(s.Pools) == 0 {
		return inertia.Render("Home/First", inertia.Props{"cycle": view.HomeFirst(s)})
	}
	h := view.Home(s)
	return inertia.Render("Home/Index", inertia.Props{
		"hero": h.Hero, "left": h.Left, "cycle": h.Cycle, "overdue": h.Overdue, "catchUp": h.CatchUp,
		"next": h.Next, "more": h.More, "savings": h.Savings, "auto": h.Auto,
	})
}

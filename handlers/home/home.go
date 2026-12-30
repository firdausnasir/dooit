// Package home is the first screen: the bills, and under them what to put in.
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
		return inertia.Render("Home/First", inertia.Props{"cycle": view.First(s)})
	}
	return inertia.Render("Bills/Index", inertia.Props{"list": view.Bills(s), "savings": view.SavingsOf(s)})
}

// Moved is the address that the bills had before they became the first screen.
func Moved(*web.Request) *web.Response { return web.Redirect("/") }

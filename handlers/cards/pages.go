package cards

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

// Index lists the cards, without their statements.
func Index(r *web.Request) *web.Response {
	v, err := services.From(r).Ledger.State(r)
	if err != nil {
		return web.Fail(err)
	}
	cards := append(v.Cards[:0:0], v.Cards...)
	for i := range cards {
		cards[i].Statements = nil
	}
	return inertia.Render("Cards/Index", inertia.Props{"cards": cards})
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("card")
	if err != nil {
		return web.Fail(err)
	}
	v, err := services.From(r).Ledger.State(r)
	if err != nil {
		return web.Fail(err)
	}
	card, ok := v.Card(id)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return inertia.Render("Cards/Show", inertia.Props{"card": card})
}

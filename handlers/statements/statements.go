package statements

import (
	"strconv"

	"go.laravel.com/web"

	"app/handlers/state"
	"app/services"
)

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("statement")
	if err != nil {
		return state.After(r, err, "")
	}
	s := services.From(r)
	if err := s.Imports.Delete(r, id); err != nil {
		return state.After(r, err, "")
	}
	v, err := s.Ledger.State(r)
	if err != nil {
		return web.Fail(err)
	}
	res := state.After(r, nil, "Deleted. "+v.NewTotal())
	// A card goes with its last statement, and its page with it.
	if card, err := strconv.ParseInt(r.URL.Query().Get("card"), 10, 64); err == nil {
		if _, ok := v.Card(card); !ok {
			return web.Redirect("/cards")
		}
	}
	return res
}

package categories

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/ledger"
	"app/services"
	"app/settings"
)

// Update moves a shop to another group, in every month. An empty category goes
// back to the automatic one.
func Update(r *web.Request) *web.Response {
	body, err := input.Read[struct {
		ID       int64  `json:"id"` // any transaction of that shop
		Category string `json:"category"`
	}](r)
	if err != nil {
		return state.After(r, err, "")
	}
	if body.Category != "" && !slices.Contains(ledger.CategoryNames, body.Category) {
		return state.After(r, input.Problem("That category does not exist"), "")
	}
	book := services.From(r).Ledger
	l, err := book.Ledger(r)
	if err != nil {
		return state.After(r, err, "")
	}
	shop, ok := l.Shop(body.ID)
	if !ok {
		return state.After(r, &db.NotFoundError{Table: "transactions"}, "")
	}
	usual, text := ledger.Categorise(shop), "Now in "+body.Category
	if body.Category == "" || body.Category == usual {
		body.Category, text = "", "Back in "+usual
	}
	return state.After(r, book.Write(r, func(ctx context.Context) error {
		return settings.SetAnswer(ctx, ledger.ShopKey(shop), body.Category)
	}), text)
}

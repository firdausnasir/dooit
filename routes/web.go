package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/answers"
	"app/handlers/cards"
	"app/handlers/categories"
	"app/handlers/cycle"
	"app/handlers/months"
	"app/handlers/passwords"
	"app/handlers/settings"
	"app/handlers/statements"
	"app/handlers/transactions"
)

// Web is every screen, and every change made on one. A change goes back to its
// screen, which then shows the new numbers.
func Web(route *routing.Router, _ *config.Config) {
	route = route.Limits(web.Limits{Body: 16 << 10})

	route.Get("/", months.Index).Name("months.index")

	route.Get("/cards", cards.Index).Name("cards.index")
	route.Get("/cards/{card}", cards.Show).Name("cards.show")
	route.Patch("/cards/{card}", cards.Update).Name("cards.update")
	route.Delete("/statements/{statement}", statements.Destroy).Name("statements.destroy")

	route.Get("/settings", settings.Index).Name("settings.index")
	route.Get("/settings/passwords", settings.Passwords).Name("passwords.index")
	route.Post("/settings/passwords", passwords.Store).Name("passwords.store")
	route.Delete("/settings/passwords", passwords.Clear).Name("passwords.clear")
	route.Delete("/settings/passwords/{password}", passwords.Destroy).Name("passwords.destroy")
	route.Get("/settings/shops", settings.Shops).Name("shops.index")
	route.Put("/settings/shops", categories.Update).Name("shops.update")
	route.Get("/settings/transfers", settings.Transfers).Name("answers.index")
	route.Put("/settings/transfers", answers.Store).Name("answers.store")
	route.Put("/settings/cycle", cycle.Update).Name("cycle.update")

	route.Get("/months/{month}", months.Show).Name("months.show")
	route.Get("/months/{month}/statements", months.Statements).Name("months.statements")
	route.Get("/months/{month}/compare", months.Compare).Name("months.compare")
	route.Get("/months/{month}/all", transactions.Index).Name("transactions.index")
	route.Get("/months/{month}/card/{card}", transactions.Index).Name("transactions.card")
	route.Get("/months/{month}/category/{category}", transactions.Index).Name("transactions.category")

	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}

package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/answers"
	"app/handlers/cards"
	"app/handlers/categories"
	"app/handlers/cycle"
	"app/handlers/login"
	"app/handlers/months"
	"app/handlers/passwords"
	"app/handlers/settings"
	"app/handlers/setup"
	"app/handlers/statements"
	"app/handlers/transactions"
)

// Web is every screen, and every change made on one. A change goes back to its
// screen, which then shows the new numbers.
func Web(route *routing.Router, _ *config.Config) {
	route = route.Limits(web.Limits{Body: 16 << 10})

	// The first run makes the owner. After that this screen is closed.
	route.Middleware(setup.Open{}).Group(func(route *routing.Router) {
		route.Get("/setup", setup.Show).Name("setup")
		route.Post("/setup", setup.Store).Name("setup.store")
	})

	route.Middleware(setup.Done{}, auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", login.Show).Name("login") // Laravel sends guests to this name
		route.Post("/login", login.Store).Name("login.store")
	})

	// Everything else is for the owner. A guest is sent to the login, which opens the
	// page they asked for afterwards.
	route.Middleware(setup.Done{}, login.Asked{}, auth.Authenticate{}).Group(owned)
}

func owned(route *routing.Router) {
	route.Post("/logout", login.Destroy).Name("logout")

	route.Get("/", months.Index).Name("home") // Laravel sends someone who is logged in to this name

	route.Get("/cards", cards.Index).Name("cards.index")
	route.Get("/cards/{card}", cards.Show).Name("cards.show")
	route.Patch("/cards/{card}", cards.Update).Name("cards.update")
	route.Delete("/statements/{statement}", statements.Destroy).Name("statements.destroy")

	route.Get("/settings", settings.Index).Name("settings.index")
	route.Put("/settings/password", account.UpdatePassword).Name("password.update") // the owner's own
	route.Get("/settings/passwords", settings.Passwords).Name("passwords.index")    // the ones that open PDFs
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

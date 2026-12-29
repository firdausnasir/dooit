package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/amounts"
	"app/handlers/bills"
	"app/handlers/changes"
	"app/handlers/closing"
	"app/handlers/corrections"
	"app/handlers/dues"
	"app/handlers/home"
	"app/handlers/login"
	"app/handlers/passkeys"
	"app/handlers/pools"
	"app/handlers/settings"
	"app/handlers/setup"
	"app/handlers/skips"
	"app/handlers/ticks"
)

// Web is every screen, and every change made on one. A change goes back to its
// screen, which then shows the new numbers.
func Web(route *routing.Router, _ *config.Config) {
	route = route.Limits(web.Limits{Body: 64 << 10}) // room for every date of a long Catch up

	// The first run makes the owner. After that this screen is closed.
	route.Middleware(setup.Open{}).Group(func(route *routing.Router) {
		route.Get("/setup", setup.Show).Name("setup")
		route.Post("/setup", setup.Store).Name("setup.store")
	})

	route.Middleware(setup.Done{}, auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", login.Show).Name("login") // Laravel sends guests to this name
		route.Post("/login", login.Store).Name("login.store")
		route.Post("/login/passkey/question", passkeys.Ask).Name("login.passkey.question")
		route.Post("/login/passkey", passkeys.Login).Name("login.passkey")
	})

	// Everything else is for the owner. A guest is sent to the login, which opens the
	// page they asked for afterwards.
	route.Middleware(setup.Done{}, login.Asked{}, auth.Authenticate{}).Group(owned)
}

func owned(route *routing.Router) {
	route.Post("/logout", login.Destroy).Name("logout")

	route.Get("/", home.Index).Name("home") // Laravel sends someone who is logged in to this name

	route.Get("/bills", bills.Index).Name("bills.index")
	route.Get("/bills/create", bills.Create).Name("bills.create")
	route.Post("/bills", bills.Store).Name("bills.store")
	route.Get("/bills/{bill}", bills.Show).Name("bills.show")
	route.Get("/bills/{bill}/edit", bills.Edit).Name("bills.edit")
	route.Put("/bills/{bill}", bills.Update).Name("bills.update")
	route.Delete("/bills/{bill}", bills.Destroy).Name("bills.destroy")

	// One press marks one date or many. It is one batch, and so is its Undo.
	route.Post("/ticks", ticks.Store).Name("ticks.store")
	route.Delete("/ticks/{batch}", ticks.Destroy).Name("ticks.destroy")
	route.Delete("/bills/{bill}/ticks/{batch}", ticks.DestroyOfBill).Name("bills.ticks.destroy")

	route.Patch("/bills/{bill}/dues/{due}", dues.Update).Name("dues.update")
	route.Post("/bills/{bill}/dues/{due}/not-paid", dues.NotPaid).Name("dues.not-paid")
	route.Delete("/bills/{bill}/dues/{due}/not-paid", dues.AssumeAgain).Name("dues.assume")

	route.Get("/pools", pools.Index).Name("pools.index")
	route.Get("/pools/create", pools.Create).Name("pools.create")
	route.Post("/pools", pools.Store).Name("pools.store")
	route.Get("/pools/{pool}", pools.Show).Name("pools.show")
	route.Get("/pools/{pool}/edit", pools.Edit).Name("pools.edit")
	route.Put("/pools/{pool}", pools.Update).Name("pools.update")
	route.Delete("/pools/{pool}", pools.Destroy).Name("pools.destroy")

	route.Post("/pools/{pool}/amounts", amounts.Store).Name("amounts.store")
	route.Patch("/pools/{pool}/amounts/{entry}", amounts.Update).Name("amounts.update")
	route.Delete("/pools/{pool}/amounts/{entry}", amounts.Destroy).Name("amounts.destroy")
	route.Post("/pools/{pool}/skips", skips.Store).Name("skips.store")
	route.Delete("/pools/{pool}/skips/{skip}", skips.Destroy).Name("skips.destroy")
	route.Post("/pools/{pool}/corrections", corrections.Store).Name("corrections.store")
	route.Delete("/pools/{pool}/corrections/{entry}", corrections.Destroy).Name("corrections.destroy")
	route.Post("/pools/{pool}/closing", closing.Store).Name("closing.store")
	route.Delete("/pools/{pool}/closing", closing.Destroy).Name("closing.destroy")
	route.Delete("/pools/{pool}/changes/{version}", changes.Destroy).Name("changes.destroy")

	route.Get("/settings", settings.Index).Name("settings.index")
	route.Put("/settings/cycle", settings.UpdateCycle).Name("cycle.update")
	route.Put("/settings/password", account.UpdatePassword).Name("password.update")
	route.Post("/settings/passkeys/question", passkeys.AskNew).Name("passkeys.question")
	route.Post("/settings/passkeys", passkeys.Store).Name("passkeys.store")
	route.Delete("/settings/passkeys/{passkey}", passkeys.Destroy).Name("passkeys.destroy")

	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}

package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/health"
)

// Bare is what needs no session.
func Bare(route *routing.Router, _ *config.Config) {
	route.Get("/healthz", health.Show).Name("health.show")

	// The service worker takes shared files (see public/sw.js). They only get here when
	// it is not running yet, and then the app opens without them.
	route.Post("/share", func(*web.Request) *web.Response { return web.Redirect("/").WithStatus(http.StatusSeeOther) }).Name("shares.store")
}

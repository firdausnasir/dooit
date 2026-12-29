package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/health"
)

// Bare is what needs no session.
func Bare(route *routing.Router, _ *config.Config) {
	route.Get("/healthz", health.Show).Name("health.show")
}

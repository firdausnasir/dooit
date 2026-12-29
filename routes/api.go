// Package routes lists every address of the app.
package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/bills"
	"app/handlers/offline"
	"app/handlers/pools"
)

// API is what is not a screen: what the service worker asks for, and the line that a
// form shows while a value is typed. All of it is for the owner. A guest gets a 401,
// which the interface understands.
func API(route *routing.Router, _ *config.Config) {
	route = route.Middleware(auth.Authenticate{}).Limits(web.Limits{Body: 16 << 10})
	route.Get("/offline", offline.Show).Name("offline.show")
	route.Get("/bill-hint", bills.Hint).Name("bills.hint")
	route.Get("/pool-hint", pools.Hint).Name("pools.hint")
}

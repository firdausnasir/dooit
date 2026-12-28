// Package routes lists every address of the app.
package routes

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/backups"
	"app/handlers/exports"
	"app/handlers/offline"
	"app/handlers/uploads"
)

// API is what is not a screen: files, and what the service worker asks for. All of it
// is for the owner. A guest gets a 401, which the interface understands.
func API(route *routing.Router, _ *config.Config) {
	route = route.Middleware(auth.Authenticate{})
	small := route.Limits(web.Limits{Body: 16 << 10})
	small.Get("/export.csv", exports.Show).Name("exports.show")
	small.Get("/backup", backups.Show).Name("backups.show")
	small.Get("/offline", offline.Show).Name("offline.show")

	// A phone away from home can need minutes to send a large file.
	route.Post("/upload", uploads.Store).Name("uploads.store").
		Limits(web.Limits{Uploads: 20 << 20, Files: 1}).Timeout(3 * time.Minute)
}

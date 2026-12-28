package health

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

// Show tells whether the app can reach its database.
func Show(r *web.Request) *web.Response {
	if _, err := db.SelectOne[int](r, "SELECT 1"); err != nil {
		return web.Text("database unavailable").WithStatus(http.StatusServiceUnavailable)
	}
	return web.Text("ok")
}

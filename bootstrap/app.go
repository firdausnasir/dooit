// Package bootstrap puts the application together.
package bootstrap

import (
	"cmp"
	"encoding/json/jsontext"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/handlers/state"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/assets"
	"app/support/compress"
	"app/support/security"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web:  routes.Web,
			API:  routes.API,
			Bare: routes.Bare,
		},
		Views: resources.Views,
		// This replaces Laravel's own list. Its CORS default lets any website read the
		// answers, which is not safe without a login. An empty text means something in
		// this app, so input is not changed on the way in. The app is opened by address
		// as well as by name, so it does not insist on one host.
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global = web.Stack{security.Headers{}, assets.Files{Dir: cfg.App.PublicPath()}, compress.Gzip{}, security.SameOrigin{}}
			// SameOrigin already covers what this checks. Its token would be refused after
			// every restart, because the session it belongs to is gone by then.
			m.Web.Remove(middleware.ValidateCSRFToken{})
			m.Web.Append(inertia.Middleware{Share: state.Shared, ErrorPage: "Error"})
		},
		Errors: web.Errors{Render: renderError},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Commands:   commands.All,
		Services:   laravel.BuildServices(services.New),
	}
}

func configure(cfg *config.Config, env *config.Env) {
	cfg.App.Name = "Dooit"
	cfg.Database.URL = "sqlite:" + services.DatabasePath(env)

	at := env.Value("DOOIT_ADDR", address{port: 8787}, parseAddress)
	cfg.Server.Host, cfg.Server.Port = at.host, at.port
	cfg.Server.ShutdownTimeout = 5 * time.Second

	// The session only carries a message to the next page. It is not worth a table, and
	// its key does not have to outlive the process.
	cfg.Session.Driver = "memory"
	if cfg.App.Key == "" {
		cfg.App.Key = crypt.GenerateKey(cfg.App.Cipher)
	}
}

type address struct {
	host string
	port int
}

// parseAddress reads an address such as ":8787" or "127.0.0.1:8787".
func parseAddress(text string) (address, error) {
	host, port, err := net.SplitHostPort(text)
	if err != nil {
		return address{}, err
	}
	number, err := strconv.ParseUint(port, 10, 16)
	return address{host, int(number)}, err
}

// renderError answers API requests with {"error": "..."}, which the interface shows.
func renderError(r *web.Request, err error) *web.Response {
	if !r.Route().JSON {
		return nil
	}
	status, message := web.StatusOf(err), web.PublicMessage(r, err)
	switch {
	case status >= http.StatusInternalServerError:
		message = "Something went wrong. See the server log"
	case status == http.StatusNotFound:
		message = state.Gone
	case status == http.StatusRequestEntityTooLarge && r.RouteIs("uploads.store"):
		message = "This file is larger than 20 MB"
	case status == http.StatusRequestEntityTooLarge, malformed(err):
		message = "The request could not be read"
	}
	return web.JSON(map[string]string{"error": cmp.Or(message, http.StatusText(status))}).WithStatus(status)
}

// malformed tells whether the framework refused a body before a handler saw it.
func malformed(err error) bool {
	_, ok := errors.AsType[*jsontext.SyntacticError](err)
	return ok
}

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
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/session"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/handlers/state"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/assets"
	"app/support/compress"
	"app/support/security"
)

func Options() laravel.Options {
	var keyProblem error
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) { keyProblem = configure(cfg, env) },
		Register: func(app *laravel.Registrar) error {
			if keyProblem != nil {
				return keyProblem
			}
			app.SessionStore(sessions, session.NewFileStore(services.SessionsPath(app.Env()), app.Config().Session.Lifetime))
			return nil
		},
		Routes: laravel.Routes{
			Web:  routes.Web,
			API:  routes.API,
			Bare: routes.Bare,
		},
		Views: resources.Views,
		// This replaces Laravel's own list. Its CORS default lets any website read the
		// answers, and a browser sends the owner's login along with what it asks. An
		// empty text means something in this app, so input is not changed on the way in.
		// The app is opened by address as well as by name, so it does not insist on one
		// host.
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global = web.Stack{security.Headers{}, assets.Files{Dir: cfg.App.PublicPath()}, compress.Gzip{}, security.SameOrigin{}}
			// The login form asks for the password only, so that field gets its errors.
			// The login is read before Inertia starts, so the error page knows the owner.
			m.Web.Append(auth.Session[models.User]{Username: "password"})
			m.Web.Append(inertia.Middleware{Share: state.Shared, ErrorPage: "Error", EncryptHistory: true}, state.History{})
			// The interface asks for files and the offline list with the same login.
			// Laravel allows that only while its own token check is in place. The check
			// works now that a session outlives a restart, and SameOrigin stays as well,
			// because it also covers the addresses that have no session.
			m.StatefulAPI = true
			// In front of the app stands a proxy that ends https, such as Tailscale serve
			// or a Cloudflare tunnel, and the app itself sees plain http. Without the
			// proxy's word for it, the address after a login or a logout would start
			// with http, and a browser on https refuses to follow that. Only the scheme
			// is taken from the proxy. The address a request came from is not, or
			// anyone could give a new one with every wrong password.
			m.TrustedProxies = []string{"*"}
			m.TrustedHeaders = []string{"X-Forwarded-Proto"}
		},
		Errors: web.Errors{Render: renderError},
		Users:  []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Commands:   commands.All,
		Services:   laravel.BuildServices(services.New),
	}
}

// sessions is the name of the session store that Options adds.
const sessions = "folder"

func configure(cfg *config.Config, env *config.Env) error {
	cfg.App.Name = "Dooit"
	cfg.Database.URL = "sqlite:" + services.DatabasePath(env)

	at := env.Value("DOOIT_ADDR", address{port: 8787}, parseAddress)
	cfg.Server.Host, cfg.Server.Port = at.host, at.port
	cfg.Server.ShutdownTimeout = 5 * time.Second

	// A login has to be there after a restart, and logging out has to end it on the
	// server. So a session is a file next to the database, sealed with the app key.
	// It is not a row in the database, because Backup sends that whole file away.
	if _, chosen := env.Lookup("SESSION_DRIVER"); !chosen {
		cfg.Session.Driver = sessions
	}
	cfg.Session.Encrypt = true

	// The login only travels over https. The app cannot go by the request: behind a
	// proxy that ends https, such as Tailscale serve, it sees plain http. A browser
	// makes an exception for localhost. Someone who opens the app over plain http from
	// another machine has to say so, with SESSION_SECURE_COOKIE=false.
	if _, chosen := env.Lookup("SESSION_SECURE_COOKIE"); !chosen {
		cfg.Session.Secure = config.SecureAlways
	}

	if cfg.App.Key != "" {
		return nil
	}
	key, err := appKey(services.AppKeyPath(env), cfg.App.Cipher)
	cfg.App.Key = key
	return err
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

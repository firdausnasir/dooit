// Package security guards the app against other websites. The login is Laravel's own,
// see bootstrap.
package security

import "go.laravel.com/web"

// Headers limits what a page of this app may load, and who may show or keep it.
type Headers struct{}

func (Headers) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	// Bar lengths are set from script through the style object, which this allows.
	res.Header.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	res.Header.Set("X-Content-Type-Options", "nosniff")
	res.Header.Set("Referrer-Policy", "same-origin")
	if res.Header.Get("Cache-Control") == "" {
		res.Header.Set("Cache-Control", "no-store")
	}
	return res
}

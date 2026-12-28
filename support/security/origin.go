package security

import (
	"net/http"

	"go.laravel.com/web"
)

// SameOrigin refuses writes sent from other websites. A browser sends the owner's
// login along with them, so the login alone does not stop them. It covers every
// address, also the ones that have no session for Laravel's token check.
type SameOrigin struct{}

var protection = http.NewCrossOriginProtection()

func (SameOrigin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := protection.Check(r.Request); err != nil {
		return web.Abortf(http.StatusForbidden, "This request came from another website")
	}
	return next(r)
}

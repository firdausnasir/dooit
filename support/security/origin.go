package security

import (
	"net/http"

	"go.laravel.com/web"
)

// SameOrigin refuses writes sent from other websites. There is no login, so this is
// the least it can do.
type SameOrigin struct{}

var protection = http.NewCrossOriginProtection()

func (SameOrigin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := protection.Check(r.Request); err != nil {
		return web.Abortf(http.StatusForbidden, "This request came from another website")
	}
	return next(r)
}

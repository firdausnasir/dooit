package login

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// Asked stands in front of the login check. Laravel keeps the address of every page a
// guest is turned away from, and the login opens it afterwards. A browser also asks
// for things nobody opened: an icon that is not there, a font, a page it fetches ahead
// of a click. Kept as well, the last of them would be where the owner lands after the
// password, on a page that is not there. So those are sent to the login without being
// kept, and only a page that a person opened is.
type Asked struct{}

func (Asked) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Method != http.MethodGet || auth.Check(r) || r.ExpectsJSON() || opened(r) {
		return next(r)
	}
	return web.RedirectRoute("login")
}

// opened tells whether a person opened this page: by its address, or by a link in the
// app. A browser says so on https and on localhost. On plain http from another
// machine it says nothing, and a page is then what asks for HTML.
func opened(r *web.Request) bool {
	if r.IsPrefetch() {
		return false
	}
	if r.Header.Get("X-Inertia") != "" {
		return true
	}
	if mode := r.Header.Get("Sec-Fetch-Mode"); mode != "" {
		return mode == "navigate"
	}
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

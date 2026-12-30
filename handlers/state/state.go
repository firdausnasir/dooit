// Package state reads what the screens show, and answers changes to it.
package state

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/book"
	"app/models"
	"app/services"
	"app/view"
)

// Gone is what the owner reads when something was deleted meanwhile.
const Gone = "This is not here any more"

// Now is what the screens show.
func Now(ctx context.Context) (*book.State, error) { return services.From(ctx).Book.State(ctx) }

// Write makes a change, and returns what the screens show after it.
func Write(ctx context.Context, change func(ctx context.Context) error) (*book.State, error) {
	if err := services.From(ctx).Book.Write(ctx, change); err != nil {
		return nil, err
	}
	return Now(ctx)
}

// After answers a change: back to the screen that asked, with a message.
func After(r *web.Request, err error, toast view.Toast) *web.Response {
	return answer(r, err, toast, web.Back())
}

// To answers a change that leads to another screen.
func To(r *web.Request, err error, toast view.Toast, route string, params ...any) *web.Response {
	return answer(r, err, toast, web.RedirectRoute(route, params...))
}

// ToBills answers a change that leads to the bills, the first screen.
func ToBills(r *web.Request, err error, toast view.Toast) *web.Response {
	return answer(r, err, toast, web.Redirect("/"))
}

func answer(r *web.Request, err error, toast view.Toast, next *web.Response) *web.Response {
	if err != nil {
		return refuse(r, err)
	}
	inertia.Flash(r, "toast", toast)
	return next
}

// refuse goes back with the reason, so that what the owner was doing stays on the
// screen. A reason stands under the name of its field, or under "problem". Something
// that is broken gets the error page.
func refuse(r *web.Request, err error) *web.Response {
	if invalid, ok := errors.AsType[*web.InputError](err); ok {
		return web.InvalidErrors(invalid.Fields)
	}
	switch status := web.StatusOf(err); {
	case status >= http.StatusInternalServerError:
		return web.Fail(err)
	case status == http.StatusNotFound:
		return web.Invalid("problem", Gone)
	}
	return web.Invalid("problem", web.PublicMessage(r, err))
}

// Shared is on every page. A guest gets nothing but the fact that nobody is logged in:
// the login page and the error page are shown to anyone.
func Shared(r *web.Request) (inertia.Props, error) {
	user := auth.User[models.User](r)
	if user == nil {
		return inertia.Props{"auth": inertia.Props{"user": nil}}, nil
	}
	return inertia.Props{"auth": inertia.Props{"user": inertia.Props{"name": user.Name}}}, nil
}

// History lets the browser seal the pages its back button keeps, so that logging out
// can throw them away. A browser can only do that on https and on localhost, and only
// there does it send this header. Asked to seal anywhere else, no page would open.
type History struct{}

func (History) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Header.Get("Sec-Fetch-Site") == "" {
		inertia.EncryptHistory(r, false)
	}
	return next(r)
}

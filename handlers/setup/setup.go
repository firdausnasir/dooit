// Package setup makes the owner, on the first run of the app.
package setup

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/owner"
)

// Open lets a request through to the first screen while the app has no owner. After
// that the screen is closed for good, and leads to the login.
type Open struct{}

func (Open) Handle(r *web.Request, next web.Next) *web.Response {
	switch done, err := owner.Exists(r); {
	case err != nil:
		return web.Fail(err)
	case done:
		return web.RedirectRoute("login")
	}
	return next(r)
}

// Done sends everyone to the first screen while the app has no owner. Someone who is
// logged in is the owner, so only a guest costs a look at the database.
type Done struct{}

func (Done) Handle(r *web.Request, next web.Next) *web.Response {
	if auth.Check(r) {
		return next(r)
	}
	switch done, err := owner.Exists(r); {
	case err != nil:
		return web.Fail(err)
	case !done:
		return web.RedirectRoute("setup")
	}
	return next(r)
}

func Show(*web.Request) *web.Response { return inertia.Render("Auth/Setup", inertia.Props{}) }

type form struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Password, rule.Required, rule.Min(owner.MinPassword), hash.Password, rule.Confirmed),
	)
}

// Store makes the owner and logs them in on this device.
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := owner.Create(r, f.Name, f.Password)
	if errors.Is(err, owner.ErrExists) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("home")
}

// Package account is what the owner changes about their own login.
package account

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/state"
	"app/owner"
	"app/support/reason"
	"app/view"
)

// tries is how often the password may be tried in a minute.
const tries = 5

type password struct {
	Current  string `json:"current_password"`
	Password string `json:"password"`
}

func (password) Authorize(r *web.Request) error { return auth.Authenticated(r) }

func (f *password) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Current, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(owner.MinPassword), hash.Password, rule.Confirmed),
	)
}

// UpdatePassword changes the password. This device stays logged in, and every other
// one is logged out.
func UpdatePassword(r *web.Request) *web.Response {
	if err := Try(r, "current_password"); err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[password]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, f.Password); err != nil {
		return web.Fail(err)
	}
	return state.After(r, nil, view.Toast{Strong: "Password changed."})
}

// Try counts a try at the password by someone who is logged in, and refuses the sixth in a
// minute. Someone at a device that was left logged in must not guess it at speed. Every
// form that asks for the password shares the count. field is where the reason stands.
func Try(r *web.Request, field string) error {
	var tooMany *rate.TooManyAttemptsError
	_, err := rate.Attempt(r, "password.update", rate.PerMinute(tries))
	if errors.As(err, &tooMany) {
		return reason.Field(field, "Too many tries. Wait a minute, then try again.")
	}
	return err
}

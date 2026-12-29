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
	"app/view"
)

// tries is how often the password may be changed, or tried, in a minute.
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
	// Someone at a device that was left logged in must not guess the password at speed.
	var tooMany *rate.TooManyAttemptsError
	if _, err := rate.Attempt(r, "password.update", rate.PerMinute(tries)); errors.As(err, &tooMany) {
		return web.Invalid("current_password", "Too many tries. Wait a minute, then try again.")
	} else if err != nil {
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

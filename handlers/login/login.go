// Package login lets the owner in, and out again.
package login

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/owner"
)

// Show asks for the password, and says nothing about the account. A guest does not
// get the owner's name either.
func Show(*web.Request) *web.Response { return inertia.Render("Auth/Login", inertia.Props{}) }

type form struct {
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

// Store checks the password. Laravel counts the attempts, and refuses for a while
// after five wrong ones in a minute from one network. Every refusal is worded the same
// way, whatever was wrong, so an answer never tells a guest how close they were.
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, owner.Login, f.Password, f.Remember); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntendedRoute("home")
}

// Destroy logs out here, and ends "remember this device" on every device. The pages
// that the back button kept are thrown away with it.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.RedirectRoute("login")
}

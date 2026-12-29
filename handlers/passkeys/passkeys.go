// Package passkeys adds and removes what the owner can log in with instead of the password,
// and logs in with it.
package passkeys

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/input"
	"app/handlers/state"
	"app/models"
	"app/owner"
	"app/support/reason"
	"app/view"
)

// The question that was asked last, for each of the two. An answer uses it up.
const (
	adding    = "passkey.adding"
	loggingIn = "passkey.logging-in"
)

// site is the address in the browser. A wrong one gets nobody in: the browser signs the
// real one, and a passkey answers only on the host it was made on.
func site(r *web.Request) owner.Site {
	scheme := "http://"
	if r.IsSecure() {
		scheme = "https://"
	}
	return owner.Site{Host: r.Hostname(), Origin: scheme + r.Host}
}

type password struct {
	Password string `json:"password"`
}

func (password) Authorize(r *web.Request) error { return auth.Authenticated(r) }

func (f *password) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

// AskNew starts to add a passkey. It asks for the password, because a passkey stays good
// after the owner logs out: someone at a device that was left logged in must not make one.
func AskNew(r *web.Request) *web.Response {
	if err := account.Try(r, "password"); err != nil {
		return web.Fail(err)
	}
	if _, err := r.Validate[password](); err != nil {
		return web.Fail(err)
	}
	question, asked, err := owner.AskNewPasskey(r, site(r), auth.User[models.User](r))
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Put(adding, asked)
	return web.JSON(question)
}

type answer struct {
	Credential string `json:"credential"`
}

func Store(r *web.Request) *web.Response {
	body, err := input.Read[answer](r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	asked, _ := r.Session().Pull[string](adding)
	_, err = state.Write(r, func(ctx context.Context) error {
		return owner.AddPasskey(ctx, site(r), auth.User[models.User](r), asked, body.Credential)
	})
	if errors.Is(err, owner.ErrPasskey) {
		err = reason.Problem("The passkey was not accepted. Try again")
	}
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	return state.After(r, nil, view.Toast{Strong: "Passkey added."})
}

func Destroy(r *web.Request) *web.Response {
	id, err := input.ID(r, "passkey")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	_, err = state.Write(r, func(ctx context.Context) error {
		key, err := model.Find[models.Passkey](ctx, id)
		if err != nil {
			return err
		}
		return model.Delete(ctx, &key)
	})
	return state.After(r, err, view.Toast{Strong: "Passkey removed."})
}

// Ask starts a login. It tells a guest nothing: not whether there is a passkey, and not
// whose it is.
func Ask(r *web.Request) *web.Response {
	question, asked, err := owner.AskPasskey(site(r))
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Put(loggingIn, asked)
	return web.JSON(question)
}

// Login lets the owner in, on a device that is remembered, as the login form does. Every
// refusal is worded the same way.
func Login(r *web.Request) *web.Response {
	body, err := input.Read[answer](r)
	if err != nil {
		return web.Invalid("credential", refused)
	}
	asked, _ := r.Session().Pull[string](loggingIn)
	user, err := owner.CheckPasskey(r, site(r), asked, body.Credential)
	if errors.Is(err, owner.ErrPasskey) {
		return web.Invalid("credential", refused)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntendedRoute("home")
}

const refused = "This passkey does not open Dooit. Use the password."

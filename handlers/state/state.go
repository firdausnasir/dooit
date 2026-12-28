// Package state reads what the screens show, and answers changes to it.
package state

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/ledger"
	"app/models"
	"app/services"
	"app/vault"
)

// Gone is what the owner reads when something was deleted meanwhile.
const Gone = "This is not here any more"

// After answers a change: back to the screen that asked, with a message. Without a
// text the message is what the newest month is now.
func After(r *web.Request, err error, text string) *web.Response {
	if err != nil {
		return refuse(r, err)
	}
	if text == "" {
		v, err := services.From(r).Ledger.State(r)
		if err != nil {
			return web.Fail(err)
		}
		text = v.NewTotal()
	}
	inertia.Flash(r, "toast", text)
	return web.Back()
}

// refuse goes back with the reason, so that what the owner was doing stays on the
// screen. Something that is broken gets the error page.
func refuse(r *web.Request, err error) *web.Response {
	switch status := web.StatusOf(err); {
	case status >= http.StatusInternalServerError:
		return web.Fail(err)
	case status == http.StatusNotFound:
		return web.Invalid("problem", Gone)
	}
	return web.Invalid("problem", web.PublicMessage(r, err))
}

// Shared is on every page, because statements can be added from every page. A guest
// gets none of the numbers: the login page and the error page are shown to anyone.
func Shared(r *web.Request) (inertia.Props, error) {
	user := auth.User[models.User](r)
	if user == nil {
		return inertia.Props{"auth": inertia.Props{"user": nil}, "questions": []any{}, "newTotal": ""}, nil
	}
	return inertia.Props{
		"auth": inertia.Props{"user": inertia.Props{"name": user.Name}},
		// Read after the handler, so that they follow what it changed.
		"questions": inertia.Lazy(func(ctx context.Context) (any, error) {
			v, err := services.From(ctx).Ledger.State(ctx)
			return v.Questions, err
		}),
		"newTotal": inertia.Lazy(func(ctx context.Context) (string, error) {
			v, err := services.From(ctx).Ledger.State(ctx)
			return v.NewTotal(), err
		}),
	}, nil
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

// Read adds the saved passwords to what the ledger shows.
func Read(ctx context.Context) (ledger.StateView, error) {
	s := services.From(ctx)
	v, err := s.Ledger.State(ctx)
	if err != nil {
		return v, err
	}
	saved, err := s.Vault.List(ctx)
	if errors.Is(err, vault.ErrKeyMissing) {
		v.KeyMissing = true
	} else if err != nil {
		return v, err
	}
	v.Passwords = make([]ledger.PasswordView, len(saved)) // its own list, because the rest is shared between requests
	for i, p := range saved {
		bank := cmp.Or(p.Bank, "Any bank")
		if at := slices.IndexFunc(v.PasswordFor, func(b ledger.BankView) bool { return b.ID == p.Bank }); at >= 0 {
			bank = v.PasswordFor[at].Name
		}
		v.Passwords[i] = ledger.PasswordView{ID: p.ID, Bank: bank, Text: "Saved " + ledger.LongDay(p.Created.In(ledger.Malaysia))}
	}
	return v, nil
}

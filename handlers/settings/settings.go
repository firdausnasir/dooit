// Package settings shows what the owner can set, and what they decided before.
package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/state"
	"app/ledger"
)

func Index(r *web.Request) *web.Response {
	return page(r, "Settings/Index", func(v ledger.StateView) inertia.Props {
		return inertia.Props{"cycleDay": v.CycleDay, "cycleText": v.CycleText, "stored": v.Stored, "keyMissing": v.KeyMissing,
			"passwords": len(v.Passwords), "shops": len(v.Shops), "transfers": len(v.Answers)}
	})
}

func Passwords(r *web.Request) *web.Response {
	return page(r, "Settings/Passwords", func(v ledger.StateView) inertia.Props {
		return inertia.Props{"passwords": v.Passwords, "keyMissing": v.KeyMissing, "banks": v.PasswordFor}
	})
}

func Shops(r *web.Request) *web.Response {
	return page(r, "Settings/Shops", func(v ledger.StateView) inertia.Props {
		return inertia.Props{"shops": v.Shops, "categories": v.Categories}
	})
}

func Transfers(r *web.Request) *web.Response {
	return page(r, "Settings/Transfers", func(v ledger.StateView) inertia.Props {
		return inertia.Props{"answers": v.Answers}
	})
}

func page(r *web.Request, component string, props func(ledger.StateView) inertia.Props) *web.Response {
	v, err := state.Read(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render(component, props(v))
}

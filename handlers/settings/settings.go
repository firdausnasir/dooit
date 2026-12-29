// Package settings is the screen with the owner's settings, and the day a cycle starts.
package settings

import (
	"context"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/cycle"
	"app/handlers/input"
	"app/handlers/state"
	"app/owner"
	"app/settings"
	"app/support/reason"
	"app/view"
)

func Index(r *web.Request) *web.Response {
	s, err := state.Now(r)
	if err != nil {
		return web.Fail(err)
	}
	keys, err := owner.Passkeys(r)
	if err != nil {
		return web.Fail(err)
	}
	page := view.Settings(s)
	return inertia.Render("Settings/Index", inertia.Props{"cycle": page.Cycle, "days": page.Days, "passkeys": view.Passkeys(s.Today, keys)})
}

type start struct {
	Day int `json:"day"`
}

// UpdateCycle moves the cycles. No due date, payment or balance changes with it.
func UpdateCycle(r *web.Request) *web.Response {
	body, err := input.Read[start](r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	day := strconv.Itoa(body.Day)
	if _, err := cycle.ParseDay(day); err != nil {
		return state.After(r, reason.Field("day", err.Error()), view.Toast{})
	}
	s, err := state.Write(r, func(ctx context.Context) error { return settings.Set(ctx, settings.CycleDay, day) })
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	return state.After(r, nil, view.CycleStarts(s))
}

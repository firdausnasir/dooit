package cycle

import (
	"context"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/ledger"
	"app/services"
	"app/settings"
)

// Update sets the day of the month that a cycle starts on.
func Update(r *web.Request) *web.Response {
	body, err := input.Read[struct {
		Day int `json:"day"`
	}](r)
	if err != nil {
		return state.After(r, err, "")
	}
	day := strconv.Itoa(body.Day)
	if _, err := ledger.ParseCycleDay(day); err != nil {
		return state.After(r, err, "")
	}
	return state.After(r, services.From(r).Ledger.Write(r, func(ctx context.Context) error {
		return settings.Set(ctx, settings.CycleDay, day)
	}), "")
}

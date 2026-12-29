// Package settings keeps the owner's settings, by name.
package settings

import (
	"context"

	"go.laravel.com/db"

	"app/cycle"
)

const (
	CycleDay = "cycle_day" // the day of the month a cycle starts on
	Started  = "started"   // when the bills and the pools began
	Cleaned  = "cleaned"   // when the file was rewritten without what the update deleted
)

// Get returns a setting, or nothing when it was never saved.
func Get(ctx context.Context, key string) (string, error) {
	value, err := db.Table("settings").WhereEq("key", key).Value[string](ctx, "value")
	if db.IsNotFound(err) {
		return "", nil
	}
	return value, err
}

func Set(ctx context.Context, key, value string) error {
	_, err := db.Table("settings").Upsert(ctx, []db.Values{{"key": key, "value": value}}, []string{"key"}, []string{"value"})
	return err
}

// StartDay is the day of the month that a cycle starts on.
func StartDay(ctx context.Context) (int, error) {
	text, err := Get(ctx, CycleDay)
	if err != nil {
		return 0, err
	}
	return cycle.ParseDay(text)
}

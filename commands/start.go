package commands

import (
	"context"
	"fmt"
	"os"
	"syscall"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/ledger"
	"app/services"
	"app/settings"
)

// Start is what the Docker image runs.
type Start struct{}

func (*Start) Name() string        { return "start" }
func (*Start) Description() string { return "Bring the database up to date, then serve the app" }
func (*Start) LongRunning() bool   { return true }

func (*Start) Run(ctx context.Context, c *console.Console) error {
	syscall.Umask(0o077) // the database is readable by its owner only
	s := services.From(ctx)
	if err := os.MkdirAll(s.DataDir, 0o700); err != nil {
		return err
	}
	if err := s.App.Call(ctx, c, "migrate", "--force"); err != nil {
		return err
	}
	if err := FirstStart(ctx); err != nil {
		return err
	}
	return s.App.Call(ctx, c, "serve")
}

// FirstStart takes the cycle day and passwords from the environment once. After
// that they are changed in Settings.
func FirstStart(ctx context.Context) error {
	if done, err := settings.Get(ctx, settings.Started); err != nil || done != "" {
		return err
	}
	s := services.From(ctx)
	if _, err := ledger.ParseCycleDay(s.First.CycleDay); err != nil {
		return fmt.Errorf("DOOIT_CYCLE_DAY: %w", err)
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := settings.Set(ctx, settings.CycleDay, s.First.CycleDay); err != nil {
			return err
		}
		for _, p := range s.First.Passwords {
			if err := s.Vault.Save(ctx, "", p); err != nil {
				return err
			}
		}
		return settings.Set(ctx, settings.Started, date.Now(ctx).UTC().Format(time.RFC3339))
	})
}

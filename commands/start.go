package commands

import (
	"context"
	"os"
	"syscall"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"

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
	if err := Clean(ctx); err != nil {
		c.Warnf("The database file was not cleaned, and the next start tries again: %v", err)
	}
	return s.App.Call(ctx, c, "serve")
}

// Clean makes sure that what the app deleted can no longer be read from its files. SQLite
// leaves deleted text where it was, so the first start rewrites the whole database: the
// version before this one kept bank statements. Every start empties the log next to it.
// Neither works inside a transaction, so a migration cannot do this.
func Clean(ctx context.Context) error {
	if err := rewrite(ctx); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "PRAGMA wal_checkpoint(TRUNCATE)")
	return err
}

func rewrite(ctx context.Context) error {
	done, err := settings.Get(ctx, settings.Cleaned)
	if err != nil || done != "" {
		return err
	}
	if _, err := db.Exec(ctx, "VACUUM"); err != nil {
		return err
	}
	return settings.Set(ctx, settings.Cleaned, date.Now(ctx).UTC().Format(time.RFC3339))
}

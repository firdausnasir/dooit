// Package services builds what the handlers and commands share.
package services

import (
	"context"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/book"
)

type Services struct {
	App  *laravel.App
	Book *book.Book
	// DataDir holds the database.
	DataDir string
}

// DatabasePath is where the database file is.
func DatabasePath(env *config.Env) string { return env.String("DOOIT_DB", "data/dooit.db") }

// KeyPath names a file that an earlier version kept. The app does not read it any more,
// but its folder is where the key of the logins lies. Another name or another default
// would lose that key, and with it every login.
func KeyPath(env *config.Env) string { return env.String("DOOIT_KEY", "key/dooit.key") }

// AppKeyPath is where the key that seals logins is.
func AppKeyPath(env *config.Env) string {
	return filepath.Join(filepath.Dir(KeyPath(env)), "app.key")
}

// SessionsPath is the folder with one file for each device that is logged in.
func SessionsPath(env *config.Env) string {
	return filepath.Join(filepath.Dir(DatabasePath(env)), "sessions")
}

func New(env *config.Env, app *laravel.App) *Services {
	return &Services{App: app, Book: &book.Book{}, DataDir: filepath.Dir(DatabasePath(env))}
}

func From(ctx context.Context) *Services { return laravel.ServicesOf[*Services](ctx) }

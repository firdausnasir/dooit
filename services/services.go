// Package services builds what the handlers and commands share.
package services

import (
	"context"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/imports"
	"app/ledger"
	"app/vault"
)

type Services struct {
	App     *laravel.App
	Ledger  *ledger.Book
	Vault   *vault.Vault
	Imports *imports.Importer
	// DataDir holds the database.
	DataDir string
	// First is read once, on the first start. After that, Settings in the app has them.
	First First
}

type First struct {
	CycleDay  string
	Passwords []string
}

// DatabasePath is where the database file is.
func DatabasePath(env *config.Env) string { return env.String("DOOIT_DB", "data/dooit.db") }

// KeyPath is where the key that seals saved PDF passwords is, apart from the data.
func KeyPath(env *config.Env) string { return env.String("DOOIT_KEY", "key/dooit.key") }

// AppKeyPath is where the key that seals logins is, next to the other key.
func AppKeyPath(env *config.Env) string {
	return filepath.Join(filepath.Dir(KeyPath(env)), "app.key")
}

// SessionsPath is the folder with one file for each device that is logged in.
func SessionsPath(env *config.Env) string {
	return filepath.Join(filepath.Dir(DatabasePath(env)), "sessions")
}

func New(env *config.Env, app *laravel.App) *Services {
	dir := filepath.Dir(DatabasePath(env))
	book, passwords := &ledger.Book{}, &vault.Vault{Path: KeyPath(env)}
	return &Services{
		App:     app,
		Ledger:  book,
		Vault:   passwords,
		Imports: &imports.Importer{Book: book, Vault: passwords, Unmatched: filepath.Join(dir, "unmatched")},
		DataDir: dir,
		First:   First{CycleDay: env.String("DOOIT_CYCLE_DAY", "1"), Passwords: env.List("DOOIT_PDF_PASSWORDS")},
	}
}

func From(ctx context.Context) *Services { return laravel.ServicesOf[*Services](ctx) }

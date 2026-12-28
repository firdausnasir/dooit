// Package tests starts the app for a test.
package tests

import (
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/services"
)

// New starts the app with an empty database in memory. Nothing it writes outlives
// the test.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return start(t, filepath.Join(t.TempDir(), "test.db"), append(with, laraveltest.RefreshDatabase))
}

// OnDisk starts the app with a database file, for what needs a real one.
func OnDisk(t testing.TB, path string, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return start(t, path, with)
}

func start(t testing.TB, path string, with []laraveltest.Option) *laraveltest.Client {
	t.Helper()
	env := laraveltest.Env(map[string]string{
		"DOOIT_DB":            path,
		"DOOIT_KEY":           filepath.Join(t.TempDir(), "sealing", "file"),
		"DOOIT_ADDR":          ":8787",
		"DOOIT_CYCLE_DAY":     "",
		"DOOIT_PDF_PASSWORDS": "",
	})
	return laraveltest.New(t, bootstrap.Options(), append([]laraveltest.Option{env}, with...)...)
}

// Services returns what the app under test was built with.
func Services(c *laraveltest.Client) *services.Services { return services.From(c.Context()) }

// On reads a day such as "2026-12-31".
func On(t testing.TB, day string) time.Time {
	t.Helper()
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

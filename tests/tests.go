// Package tests starts the app for a test.
package tests

import (
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/models"
	"app/services"
)

// Owner is who the tests are logged in as. The login is put on every request, so
// there is no such row in the database.
var Owner = models.User{ID: 1, Name: "Aina Tester"}

// New starts the app with an empty database in memory, logged in as the owner.
// Nothing it writes outlives the test.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return Guest(t, with...).ActingAs(&Owner)
}

// Guest starts the app like New, with nobody logged in and no owner made yet.
func Guest(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return start(t, filepath.Join(t.TempDir(), "test.db"), append(with, laraveltest.RefreshDatabase))
}

// OnDisk starts the app with a database file, for what needs a real one.
func OnDisk(t testing.TB, path string, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return GuestOnDisk(t, path, with...).ActingAs(&Owner)
}

// GuestOnDisk starts the app like OnDisk, with nobody logged in.
func GuestOnDisk(t testing.TB, path string, with ...laraveltest.Option) *laraveltest.Client {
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

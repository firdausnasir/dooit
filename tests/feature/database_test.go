package feature_test

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/commands"
	"app/database/migrations"
	"app/owner"
	"app/tests"
)

// marks are invented lines, as the earlier version kept them. The last one was deleted
// before the update: SQLite leaves such a line in the file, on a page that is free.
var marks = []string{"KEDAI-CONTOH-ALPHA", "contoh-fail-beta", "Kad Contoh Gamma", "sealed-contoh-delta", removed}

const removed = "KEDAI-CONTOH-EPSILON"

// server is the two folders of a real server: one with the data, and one apart from it.
type server struct{ path, sealed string }

func newServer(t *testing.T) server {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	return server{filepath.Join(dir, "data", "dooit.db"), filepath.Join(dir, "sealed", "file")}
}

func (s server) env() laraveltest.Option {
	return laraveltest.Env(map[string]string{"DOOIT_DB": s.path, "DOOIT_KEY": s.sealed, "APP_KEY": "", "SESSION_DRIVER": "", "DOOIT_ADDR": ":8787"})
}

// before starts the app as it was before this version: with the first two migrations.
func (s server) before(t *testing.T) *laraveltest.Client {
	t.Helper()
	options := bootstrap.Options()
	options.Migrations = migrations.All[:2]
	client := laraveltest.New(t, options, s.env())
	client.Command("migrate --force").AssertSuccessful()
	return client
}

// start does what "dooit start" does before it serves.
func (s server) start(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := tests.GuestOnDisk(t, s.path, s.env())
	client.Command("migrate --force").AssertSuccessful()
	if err := commands.Clean(client.Context()); err != nil {
		t.Fatal(err)
	}
	return client
}

// text is everything that can be read from the database file, and from what SQLite
// keeps next to it.
func (s server) text(t *testing.T) []byte {
	t.Helper()
	var all []byte
	for _, name := range []string{s.path, s.path + "-wal"} {
		text, err := os.ReadFile(name)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		all = append(all, text...)
	}
	return all
}

func (s server) expectClean(t *testing.T) {
	t.Helper()
	text := s.text(t)
	for _, mark := range marks {
		if bytes.Contains(text, []byte(mark)) {
			t.Errorf("the file still has %q", mark)
		}
	}
}

func run(t *testing.T, client *laraveltest.Client, sql string) {
	t.Helper()
	if _, err := db.Exec(client.Context(), sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func fill(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	run(t, client, `INSERT INTO accounts (id, bank, type, last4, name) VALUES (1, 'X', 'credit', '0001', 'Kad Contoh Gamma')`)
	run(t, client, `INSERT INTO statements VALUES (1, 1, 'contoh-fail-beta.pdf', 'abc', '2026-11-01', '2026-11-30', 1, '2026-12-01')`)
	for i := range 400 {
		name := marks[0]
		if i >= 200 {
			name = removed
		}
		run(t, client, fmt.Sprintf(`INSERT INTO transactions VALUES (%d, 1, 1, '2026-11-02', '%s %d', '12.50', 'MYR', 'debit', 0)`, i+1, name, i))
	}
	run(t, client, `INSERT INTO passwords VALUES (1, 'X', 'sealed-contoh-delta', '2026-12-01')`)
	run(t, client, `INSERT INTO settings VALUES ('cycle_day', '9')`)
	run(t, client, `INSERT INTO answers VALUES ('KEDAI-CONTOH-ALPHA', 'spent')`)
	run(t, client, `DELETE FROM transactions WHERE id > 200`)
}

func expectTables(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	has := func(name string) bool {
		n, err := db.SelectOne[int](client.Context(), `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name)
		if err != nil {
			t.Fatal(err)
		}
		return n == 1
	}
	for _, name := range []string{"users", "settings", "bills", "dues", "pools", "pool_entries", "pool_skips", "pool_plans", "passkeys"} {
		if !has(name) {
			t.Fatalf("there is no table %s", name)
		}
		if name != "users" && name != "settings" {
			client.AssertDatabaseEmpty(name)
		}
	}
	for _, name := range []string{"accounts", "statements", "transactions", "answers", "passwords", "sessions"} {
		if has(name) {
			t.Errorf("the table %s is there", name)
		}
	}
	client.AssertDatabaseCount("settings", 2).AssertDatabaseHas("settings", db.Values{"key": "started"}).AssertDatabaseHas("settings", db.Values{"key": "cleaned"})
}

func userRow(t *testing.T, client *laraveltest.Client) string {
	t.Helper()
	row, err := db.SelectOne[string](client.Context(), `SELECT quote(id) || quote(name) || quote(password) || quote(remember_token) || quote(created_at) || quote(updated_at) FROM users`)
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func TestUpdateOfAnEmptyFolder(t *testing.T) {
	client := newServer(t).start(t)
	expectTables(t, client)
	client.AssertDatabaseEmpty("users")
	client.WithoutRedirects().Get("/").AssertRedirect("/setup")
}

// The update drops what the earlier version kept, and the owner stays logged in.
func TestUpdate(t *testing.T) {
	s := newServer(t)
	old := s.before(t)
	if _, err := owner.Create(old.Context(), "Aina Tester", secret); err != nil {
		t.Fatal(err)
	}
	fill(t, old)
	name := config.From(old.Context()).Session.Cookie
	logIn(old.WithoutRedirects(), secret, false).AssertAuthenticated()
	cookie, _ := old.Cookie(name)
	user := userRow(t, old)
	for _, mark := range marks {
		if !bytes.Contains(s.text(t), []byte(mark)) {
			t.Fatalf("%q was never in the file, so this proves nothing", mark)
		}
	}

	client := s.start(t)
	expectTables(t, client)
	s.expectClean(t)
	if userRow(t, client) != user {
		t.Error("the row of the owner has changed")
	}
	client.WithoutRedirects().Get("/setup").AssertRedirect("/login")
	device := client.NewBrowser()
	device.SetCookie(name, cookie)
	device.Get("/").AssertOK().AssertInertia("Home/First").AssertProp("auth.user.name", "Aina Tester").AssertProp("cycle.day", 1)
	logIn(client.NewBrowser().WithoutRedirects(), secret, false).AssertRedirect("/").AssertAuthenticated()
}

// Databases from before the app used Laravel have the old tables at version 2, no list
// of migrations and no owner. An older one is refused, and stays as it is.
func TestUpdateFromBeforeLaravel(t *testing.T) {
	made := func() (server, *laraveltest.Client) {
		s := newServer(t)
		old := s.before(t)
		fill(t, old)
		run(t, old, "DROP TABLE migrations")
		run(t, old, "DROP TABLE users")
		return s, old
	}
	s, _ := made()
	client := s.start(t)
	expectTables(t, client)
	s.expectClean(t)
	client.AssertDatabaseEmpty("users")

	s, old := made()
	run(t, old, "PRAGMA user_version = 1")
	tests.GuestOnDisk(t, s.path, s.env()).Command("migrate --force").AssertFailed()
	old.AssertDatabaseCount("statements", 1)
}

// The reset happens once. Starting again never takes anything away.
func TestStartAgain(t *testing.T) {
	s := newServer(t)
	client := s.start(t).ActingAs(&tests.Owner)
	travel(t, client, today)
	tick(t, client, addBill(t, client, "Water", "2026-12-08", nil), "2026-12-08")
	pool := holiday(t, client)
	put(t, client, pool, "60", true)
	saved(t, client, http.MethodPut, "/settings/cycle", fields{"day": 25})
	want := rows(t, client)
	for range 2 {
		again := s.start(t).ActingAs(&tests.Owner)
		travel(t, again, today)
		if got := rows(t, again); got != want {
			t.Fatalf("after another start:\n%s\nwant\n%s", got, want)
		}
		if h := home(again); h.Hero.Count != 1 || h.Cycle.Day != 25 || poolPage(again, pool).Row.Balance != "560.00" {
			t.Errorf("home = %+v", h)
		}
	}
}

// The update that lets bills repeat freely makes their table again. Every bill, and every
// payment that belongs to one, is there after it.
func TestUpdateKeepsBillsAndPayments(t *testing.T) {
	s := newServer(t)
	options := bootstrap.Options()
	options.Migrations = migrations.All[:4]
	old := laraveltest.New(t, options, s.env())
	old.Command("migrate --force").AssertSuccessful()
	run(t, old, `INSERT INTO bills (id, form_key, name, amount_cents, currency, subscription, pays, repeat_unit, repeat_every, starts_on, due_day, ends_on, note, created_at, updated_at) VALUES
		(1, 'a', 'Water', 4000, 'MYR', 0, 'tick', 'month', 1, '2026-10-31', 31, NULL, NULL, '2026-10-01', '2026-10-01'),
		(2, 'b', 'Tuition', NULL, 'MYR', 1, 'auto', 'week', 1, '2026-12-25', 25, NULL, 'a note', '2026-10-01', '2026-10-01'),
		(3, 'c', 'Tax', 9000, 'MYR', 0, 'tick', 'month', 12, '2027-03-18', 18, '2030-03-18', NULL, '2026-10-01', '2026-10-01')`)
	run(t, old, `INSERT INTO dues (id, bill_id, due_on, status, amount_cents, currency, paid_on, ticked_at, batch, by_itself, created_at, updated_at) VALUES
		(1, 1, '2026-10-31', 'paid', 4000, 'MYR', '2026-10-31', '2026-10-31 04:00:00', 'x', 0, '2026-10-31', '2026-10-31')`)
	const columns = `id, form_key, name, amount_cents, currency, subscription, pays, repeat_unit, repeat_every, starts_on, due_day, ends_on, note, created_at, updated_at`
	kept := func(client *laraveltest.Client) string {
		text := ""
		for _, sql := range []string{`SELECT json_group_array(json_array(` + columns + `)) FROM bills`, `SELECT json_group_array(json_array(id, bill_id, due_on, status, amount_cents, paid_on, ticked_at, batch)) FROM dues`} {
			row, err := db.SelectOne[string](client.Context(), sql)
			if err != nil {
				t.Fatal(err)
			}
			text += row + "\n"
		}
		return text
	}
	want := kept(old)

	client := s.start(t).ActingAs(&tests.Owner)
	if got := kept(client); got != want {
		t.Errorf("after the update:\n%s\nwant\n%s", got, want)
	}
	client.AssertDatabaseCount("bills", 3).AssertDatabaseCount("dues", 1).AssertDatabaseHas("bills", db.Values{"id": 1, "weekend": "keep", "repeat_on": nil})
	travel(t, client, today)
	for id, want := range map[int64]string{1: "Monthly", 2: "Weekly", 3: "Yearly"} {
		if got := billPage(client, id).Row.Repeats; got != want {
			t.Errorf("bill %d repeats %q, want %q", id, got, want)
		}
	}
	// A payment still goes away with its bill, and a payment without a bill is refused.
	saved(t, client, http.MethodDelete, "/bills/1", nil)
	client.AssertDatabaseEmpty("dues")
	if _, err := db.Exec(client.Context(), `INSERT INTO dues (bill_id, due_on, status, currency, by_itself) VALUES (99, '2026-10-31', 'unpaid', 'MYR', 0)`); err == nil {
		t.Error("a payment without a bill was saved")
	}
}

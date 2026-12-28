package feature_test

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/commands"
	"app/settings"
	"app/support/money"
	"app/tests"
	"app/tests/samples"
)

// The Spent column adds up to the same totals as the app, month by month.
func TestCSVAddsUp(t *testing.T) {
	client := at(t, "2027-01-20")
	setCycle(t, client, 25)
	for _, name := range []string{"account", "card", "two_cards"} {
		save(t, client, name, parse(t, client, name))
	}
	res := client.Get("/api/export.csv").AssertOK().AssertDownload("dooit-2027-01-20.csv").AssertHeader("Content-Type", "text/csv; charset=utf-8")
	text, marked := bytes.CutPrefix([]byte(res.Body), []byte("\ufeff"))
	lines, err := csv.NewReader(bytes.NewReader(text)).ReadAll()
	if err != nil || !marked {
		t.Fatalf("marked %v, %v", marked, err)
	}
	client.AssertDatabaseCount("transactions", len(lines)-1)
	spent := map[string]int64{}
	for _, r := range lines[1:] {
		cents, err := money.Parse(r[8])
		if err != nil || r[9] != money.Currency {
			t.Fatalf("row %q: %v", r, err)
		}
		spent[r[1]] += cents
	}
	for _, m := range state(t, client).Months {
		if spent[m.Ref] != cents(t, m.Total) {
			t.Errorf("%s: the file has %d, the app %s", m.Ref, spent[m.Ref], m.Total)
		}
	}
}

func onDisk(t *testing.T, path string) *laraveltest.Client {
	t.Helper()
	client := tests.OnDisk(t, path)
	client.Command("migrate --force").AssertSuccessful()
	client.TravelTo(tests.On(t, "2027-01-20"))
	return client
}

// A backup opens as a database with the same totals, and leaves no copy behind.
func TestBackup(t *testing.T) {
	temp := t.TempDir()
	client := onDisk(t, filepath.Join(t.TempDir(), "first.db"))
	save(t, client, "a", parse(t, client, "account"))
	t.Setenv("TMPDIR", temp)
	res := client.Get("/api/backup").AssertOK().AssertDownload("dooit-2027-01-20.db").AssertHeader("Content-Type", "application/vnd.sqlite3")
	if left, err := os.ReadDir(temp); err != nil || len(left) != 0 {
		t.Errorf("%d files left in the temporary folder, %v", len(left), err)
	}
	path := filepath.Join(t.TempDir(), "copy.db")
	if err := os.WriteFile(path, []byte(res.Body), 0o600); err != nil {
		t.Fatal(err)
	}
	want, got := state(t, client), state(t, onDisk(t, path))
	if len(got.Months) == 0 || fmt.Sprint(got.Months) != fmt.Sprint(want.Months) {
		t.Errorf("the backup has %+v, want %+v", got.Months, want.Months)
	}
}

// Databases from before the app used Laravel have the same tables, at version 2. They
// have no owner yet.
func TestEarlierDatabases(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	run := func(client *laraveltest.Client, sql string) {
		t.Helper()
		if _, err := db.Exec(client.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}
	client := onDisk(t, path)
	save(t, client, "a", parse(t, client, "account"))
	want := state(t, client)
	run(client, "DROP TABLE migrations")
	run(client, "DROP TABLE users")

	client = onDisk(t, path)
	if got := state(t, client); len(got.Months) == 0 || fmt.Sprint(got.Months) != fmt.Sprint(want.Months) {
		t.Errorf("months = %+v, want %+v", got.Months, want.Months)
	}

	run(client, "DROP TABLE migrations")
	run(client, "DROP TABLE users")
	run(client, "PRAGMA user_version = 1")
	tests.OnDisk(t, path).Command("migrate --force").AssertFailed()
}

// The environment sets the cycle day and passwords once. Settings has them after that.
func TestFirstStart(t *testing.T) {
	first := laraveltest.Env(map[string]string{"DOOIT_CYCLE_DAY": "25", "DOOIT_PDF_PASSWORDS": "one,two"})
	client := at(t, "2027-01-20", first)
	for range 2 {
		if err := commands.FirstStart(client.Context()); err != nil {
			t.Fatal(err)
		}
		client.AssertDatabaseCount("passwords", 2)
	}
	if v := state(t, client); v.CycleDay != 25 {
		t.Errorf("cycle day = %d", v.CycleDay)
	}
	client.AssertDatabaseHas("settings", db.Values{"key": settings.Started, "value": "2027-01-20T04:00:00Z"})
	setCycle(t, client, 3)
	if err := commands.FirstStart(client.Context()); err != nil || state(t, client).CycleDay != 3 {
		t.Errorf("a second start changed the cycle day, %v", err)
	}

	wrong := at(t, "2027-01-20", laraveltest.Env(map[string]string{"DOOIT_CYCLE_DAY": "40"}))
	if err := commands.FirstStart(wrong.Context()); err == nil || err.Error() != "DOOIT_CYCLE_DAY: The day must be from 1 to 31" {
		t.Errorf("err = %v", err)
	}
}

func TestParseCommand(t *testing.T) {
	client := tests.New(t)
	path := filepath.Join(t.TempDir(), "a.pdf")
	if err := os.WriteFile(path, samples.Locked(), 0o600); err != nil {
		t.Fatal(err)
	}
	client.Command("parse " + path).AssertFailed()
	client.Command("parse --password secret " + path).AssertSuccessful().AssertOutputContains("CIMB")
	client.Command("parse -text -password secret " + path).AssertSuccessful().AssertOutputContains("CIMB BANK")
}

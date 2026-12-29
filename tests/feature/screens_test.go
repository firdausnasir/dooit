package feature_test

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

// Every screen opens, with nothing in it and with one of each.
func TestScreens(t *testing.T) {
	client := at(t, today)
	client.Get("/bills").AssertOK().AssertInertia("Bills/Index").AssertPropCount("list.next", 0).AssertProp("list.hero.kind", "none")
	client.Get("/bills/create").AssertOK().AssertInertia("Bills/Form").AssertProp("form.saved", "").AssertProp("form.dueMin", "2024-12-29").AssertPropCount("form.repeats", 25)
	client.Get("/pools").AssertOK().AssertInertia("Pools/Index").AssertPropCount("list.ask", 0).AssertProp("list.total", nil)
	client.Get("/pools/create").AssertOK().AssertInertia("Pools/Form").AssertProp("form.id", nil).AssertProp("form.today", today)

	bill, pool := addBill(t, client, "Water", "2026-12-08", nil), holiday(t, client)
	for path, page := range map[string]string{
		"/": "Home/Index", "/bills": "Bills/Index", billPath(bill): "Bills/Show", billPath(bill) + "/edit": "Bills/Form",
		"/pools": "Pools/Index", poolPath(pool): "Pools/Show", poolPath(pool) + "/edit": "Pools/Form", "/settings": "Settings/Index",
	} {
		client.Get(path).AssertOK().AssertInertia(page).AssertPropMissing("questions").AssertPropMissing("newTotal")
	}
	// The list stands beside a bill and a pool on a desktop.
	client.Get(billPath(bill)).AssertProp("list.overdue.0.name", "Water")
	client.Get(poolPath(pool)).AssertProp("list.ask.0.name", "Holiday")
}

// A message is shown once.
func TestMessages(t *testing.T) {
	client := at(t, today)
	send(client, "/settings", http.MethodPut, "/settings/cycle", fields{"day": 9}).AssertFlash("toast.strong", "Your cycle")
	client.Get("/settings").AssertFlashMissing("toast").AssertProp("cycle.day", 9)
	refused(t, client, http.MethodPut, "/settings/cycle", fields{"day": 32}, "day")
	client.Get("/settings").AssertPropMissing("errors.day")
}

// The service worker keeps these pages, and asks for them again when the stamp changes.
func TestOfflinePages(t *testing.T) {
	client := at(t, today)
	bill, pool := addBill(t, client, "Water", "2026-12-08", nil), holiday(t, client)
	type answer struct {
		Stamp string   `json:"stamp"`
		Pages []string `json:"pages"`
	}
	read := func() answer { return client.Get("/api/offline").AssertOK().JSON[answer]() }
	first := read()
	if want := []string{"/", "/bills", "/pools", "/settings", billPath(bill), poolPath(pool)}; first.Stamp == "" || !slices.Equal(first.Pages, want) {
		t.Fatalf("offline = %+v, want %q", first, want)
	}
	for _, path := range first.Pages {
		client.Get(path).AssertOK()
	}
	if again := read(); again.Stamp != first.Stamp {
		t.Errorf("the stamp went from %s to %s although nothing changed", first.Stamp, again.Stamp)
	}
	tick(t, client, bill, "2026-12-08")
	after := read()
	if after.Stamp == first.Stamp {
		t.Error("the stamp is the same after a change")
	}
	travel(t, client, "2026-12-30")
	if read().Stamp == after.Stamp {
		t.Error("the stamp is the same on a new day")
	}
}

// Files that Vite built are kept for good, and sent compressed when there is a small copy.
func TestBuiltFiles(t *testing.T) {
	base := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(base, "public", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("build/assets/app-1.js", "large")
	write("build/assets/app-1.js.gz", "small")
	write("sw.js", "worker")
	write("app.webmanifest", "{}")
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_BASE_PATH": base}))
	zipped := client.WithHeader("Accept-Encoding", "gzip")

	for _, c := range []struct {
		client     *laraveltest.Client
		path, body string
		kind, keep string
	}{
		{zipped, "/build/assets/app-1.js", "small", "text/javascript; charset=utf-8", "public, max-age=31536000, immutable"},
		{client, "/build/assets/app-1.js", "large", "text/javascript; charset=utf-8", "public, max-age=31536000, immutable"},
		{zipped, "/sw.js", "worker", "text/javascript; charset=utf-8", "no-cache"},
		{client, "/app.webmanifest", "{}", "application/manifest+json", "no-cache"},
	} {
		res := c.client.Get(c.path).AssertOK().AssertHeader("Content-Type", c.kind).AssertHeader("Cache-Control", c.keep).AssertHeader("X-Content-Type-Options", "nosniff")
		if res.Body != c.body {
			t.Errorf("%s = %q, want %q", c.path, res.Body, c.body)
		}
	}
	zipped.Get("/build/assets/app-1.js").AssertHeader("Content-Encoding", "gzip").AssertHeader("Vary", "Accept-Encoding")
	zipped.Get("/build/assets/other.js").AssertNotFound().AssertHeader("Cache-Control", "no-store")
	zipped.Get("/build/assets/../../../sw.js").AssertNotFound()
}

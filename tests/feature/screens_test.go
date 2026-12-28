package feature_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.laravel.com/laraveltest"

	"app/ledger"
	"app/statement"
	"app/tests"
)

// Every screen opens, with a full ledger and with an empty one.
func TestScreens(t *testing.T) {
	client := at(t, "2027-01-20")
	client.Get("/").AssertOK().AssertInertia("Months/Index").AssertPropMissing("month").AssertPropCount("questions", 0)
	client.Get("/cards").AssertOK().AssertInertia("Cards/Index").AssertPropCount("cards", 0)
	client.Get("/settings/shops").AssertOK().AssertInertia("Settings/Shops")
	client.Get("/settings/transfers").AssertOK().AssertInertia("Settings/Transfers")

	add(t, client, "1111", "2026-11-01", "2026-11-30", bought(t, "2026-11-10", "GROCER", 10000))
	add(t, client, "1111", "2026-12-01", "2026-12-31", bought(t, "2026-12-10", "GROCER", 7000),
		statement.Row{Date: tests.On(t, "2026-12-12"), Description: "PAYMENT RECEIVED", Cents: 10000, Direction: statement.MoneyIn})
	// Home is the newest month on the page of every month, so nothing but the numbers
	// changes on the way from one to the other.
	client.Get("/").AssertInertia("Months/Show").AssertProp("month.ref", "2026-12").AssertProp("months.1.total", "100.00").AssertPropMissing("months.0.cards").
		AssertProp("newTotal", "December 2026 is 70.00")
	client.Get("/months/2026-12").AssertOK().AssertInertia("Months/Show").AssertProp("month.before", "2026-11").AssertProp("month.after", "").
		AssertProp("month.cards.0.line", "Card 1111").
		// The reel on a month leads to every other month, so it gets their totals too.
		AssertPropCount("months", 2).AssertProp("months.1.total", "100.00").AssertPropMissing("months.0.cards").
		// Under the reel: the year of this month, and a usual month.
		AssertProp("year.year", "2026").AssertProp("year.total", "170.00").AssertProp("usual.average", "85.00").AssertProp("usual.full", 2)
	client.Get("/months/2026-12/statements").AssertOK().AssertInertia("Months/Statements").AssertProp("month.statements.0.name", "X").AssertPropMissing("months")
	client.Get("/months/2026-12/compare").AssertOK().AssertInertia("Months/Compare").AssertProp("month.compare.diff", "30.00 less")
	client.Get("/months/2026-11/compare").AssertNotFound().AssertInertia("Error") // there is no month before it
	client.Get("/cards").AssertProp("cards.0.name", "X").AssertPropCount("cards.0.statements", 0)
	client.Get("/cards/1").AssertOK().AssertInertia("Cards/Show").AssertPropCount("card.statements", 2)

	shop := list(client, "/months/2026-12/all").Rows[0]
	client.Get("/months/2026-12/category/"+url.PathEscape(shop.Group)).AssertOK().AssertProp("list.total", "70.00").AssertProp("category", shop.Group)

	// What is not counted is only sent when it is asked for.
	page := client.Get("/months/2026-12/all").AssertPropMissing("left").AssertProp("list.out", 1)
	left := page.ReloadOnly("left").AssertPropMissing("list").Prop[ledger.TransactionsView]("left")
	if len(left.Rows) != 1 || left.Rows[0].Group != "" || left.Rows[0].Amount != "100.00" {
		t.Errorf("not counted = %+v", left)
	}
}

// A card goes with its last statement. Its screen is gone then, so the list shows.
func TestDeletingTheLastStatement(t *testing.T) {
	client := at(t, "2027-01-20")
	add(t, client, "1111", "2026-11-01", "2026-11-30", bought(t, "2026-11-10", "GROCER", 10000))
	add(t, client, "1111", "2026-12-01", "2026-12-31", bought(t, "2026-12-10", "GROCER", 7000))
	from := client.From("/cards/1")
	from.Delete("/statements/1?card=1").AssertOK().AssertInertia("Cards/Show").AssertFlash("toast", "Deleted. December 2026 is 70.00")
	from.Delete("/statements/2?card=1").AssertOK().AssertInertia("Cards/Index").AssertFlash("toast", "Deleted. Saved")
}

// A message is shown once.
func TestMessages(t *testing.T) {
	client := at(t, "2027-01-20")
	change(client, http.MethodPut, "/settings/cycle", fields{"day": 9}).AssertFlash("toast", "Saved")
	client.Get("/settings").AssertFlashMissing("toast").AssertProp("cycleDay", 9)
	refused(t, client, http.MethodPut, "/settings/cycle", fields{"day": 32}, "The day must be from 1 to 31")
	client.Get("/settings").AssertPropMissing("errors.problem")
}

// The service worker keeps these pages, and asks for them again when the stamp changes.
func TestOfflinePages(t *testing.T) {
	client := at(t, "2027-01-20")
	add(t, client, "1111", "2026-12-01", "2026-12-31", bought(t, "2026-12-10", "GROCER", 7000))
	type answer struct {
		Stamp string   `json:"stamp"`
		Pages []string `json:"pages"`
	}
	read := func() answer { return client.Get("/api/offline").AssertOK().JSON[answer]() }
	first := read()
	if first.Stamp == "" || !slices.Contains(first.Pages, "/months/2026-12/all") {
		t.Fatalf("offline = %+v", first)
	}
	for _, path := range first.Pages {
		client.Get(path).AssertOK()
	}
	if again := read(); again.Stamp != first.Stamp {
		t.Errorf("the stamp went from %s to %s although nothing changed", first.Stamp, again.Stamp)
	}
	setCycle(t, client, 9)
	if after := read(); after.Stamp == first.Stamp {
		t.Error("the stamp is the same after a change")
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

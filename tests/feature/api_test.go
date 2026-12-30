package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
)

// Problems come back to the screen that asked, with a text for the owner.
func TestProblems(t *testing.T) {
	client := at(t, today)
	const gone, unreadable = "This is not here any more", "The request could not be read"
	for _, c := range []struct {
		what, method, path string
		body               fields
		text               string
	}{
		{"an unknown field", http.MethodPut, "/settings/cycle", fields{"day": 1, "extra": 1}, unreadable},
		{"a wrong type", http.MethodPut, "/settings/cycle", fields{"day": "one"}, unreadable},
		{"a wrong date", http.MethodPost, "/ticks", fields{"dates": []fields{{"bill": 1, "due": "soon"}}, "paidOn": "today"}, unreadable},
		{"a bill that is gone", http.MethodPut, "/bills/9", billForm("Water", today, nil), gone},
		{"a bill that is not a number", http.MethodPut, "/bills/x", billForm("Water", today, nil), gone},
		{"bill 0, which would be a new one", http.MethodPut, "/bills/0", billForm("Water", today, nil), gone},
		{"a due date that is none", http.MethodPost, "/bills/1/dues/x/not-paid", nil, gone},
		{"a payment of a bill that is gone", http.MethodPost, "/bills/9/dues/2026-12-01/not-paid", nil, gone},
		{"a pool that is gone", http.MethodPut, "/pools/9", fields{"name": "x", "goal": "", "cycles": ""}, gone},
		{"pool 0", http.MethodPut, "/pools/0", fields{"name": "x", "goal": "", "cycles": "", "key": formKey()}, gone},
		{"a pool to close that is gone", http.MethodPost, "/pools/9/closing", nil, gone},
		{"a skip that is gone", http.MethodDelete, "/pools/9/skips/1", nil, gone},
	} {
		t.Run(c.what, func(t *testing.T) {
			if got := refused(t, client, c.method, c.path, c.body, "problem"); got != c.text {
				t.Errorf("got %q, want %q", got, c.text)
			}
		})
	}
	if res := client.Get("/api/nothing").AssertNotFound(); res.JSON[map[string]string]()["error"] != gone {
		t.Errorf("a wrong address: %s", res.Body)
	}
	for _, path := range []string{"/nothing", "/bills/9", "/bills/x", "/bills/0", "/bills/9/edit", "/pools/9", "/pools/x", "/pools/-1"} {
		client.Get(path).AssertNotFound().AssertInertia("Error").AssertProp("error.status", http.StatusNotFound)
	}
	client.AssertNothingReported()
}

// What the earlier version had is gone.
func TestOldAddresses(t *testing.T) {
	client := at(t, today)
	for _, path := range []string{"/cards", "/cards/1", "/months/2026-12", "/months/2026-12/all", "/settings/passwords", "/settings/shops", "/settings/transfers", "/api/backup", "/api/export.csv", "/share"} {
		client.Get(path).AssertNotFound()
	}
	if res := client.PostBody("/api/upload", "text/plain", []byte("x")); res.Status != http.StatusNotFound {
		t.Errorf("/api/upload: %d", res.Status)
	}
	if res := client.PostBody("/share", "text/plain", []byte("x")); res.Status != http.StatusNotFound && res.Status != http.StatusMethodNotAllowed {
		t.Errorf("/share: %d", res.Status)
	}
}

// Other websites must not be able to change or read anything while the owner is logged in.
func TestOtherWebsites(t *testing.T) {
	client := at(t, today)
	addBill(t, client, "Water", today, nil)
	other := client.WithHeader("Origin", "https://evil.example").WithHeader("Sec-Fetch-Site", "cross-site")
	other.Delete("/bills/1").AssertForbidden()
	other.WithHeader("Sec-Fetch-Site", "").Delete("/bills/1").AssertForbidden() // an older browser
	other.PutJSON("/settings/cycle", fields{"day": 9}).AssertForbidden()
	other.PostJSON("/ticks", ticks("today", 1, today)).AssertForbidden()
	other.Get("/").AssertHeaderMissing("Access-Control-Allow-Origin")
	other.Get("/api/offline").AssertHeaderMissing("Access-Control-Allow-Origin")
	client.AssertDatabaseCount("bills", 1).AssertDatabaseEmpty("dues").AssertDatabaseMissing("settings", db.Values{"value": "9"})
	// A request can ask to be treated as another method in some Laravel apps. Not here.
	client.WithHeader("X-HTTP-Method-Override", "DELETE").Post("/bills/1", url.Values{"_method": {"DELETE"}}).AssertMethodNotAllowed()
	client.AssertDatabaseCount("bills", 1)
}

func TestHeaders(t *testing.T) {
	client := at(t, today)
	for _, path := range []string{"/", "/nothing", "/api/offline", "/api/nothing", "/healthz"} {
		client.Get(path).
			AssertHeader("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'").
			AssertHeader("X-Content-Type-Options", "nosniff").
			AssertHeader("Referrer-Policy", "same-origin")
	}
	client.Get("/").AssertHeader("Cache-Control", "no-store")
	client.Get("/missing.js").AssertNotFound()
	if res := client.Get("/healthz").AssertOK(); res.Body != "ok" {
		t.Errorf("health = %q", res.Body)
	}
}

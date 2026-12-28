package feature_test

import (
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/webtest"

	"app/handlers/uploads"
	"app/imports"
	"app/ledger"
	"app/tests"
	"app/tests/samples"
)

func TestEverythingTogether(t *testing.T) {
	client := at(t, "2027-01-20")
	unmatched := func() int {
		t.Helper()
		kept, err := filepath.Glob(filepath.Join(tests.Services(client).DataDir, "unmatched", "*.txt"))
		if err != nil {
			t.Fatal(err)
		}
		return len(kept)
	}
	upload := func(name string, pdf []byte, form ...string) uploads.View {
		t.Helper()
		values := url.Values{}
		for i := 0; i < len(form); i += 2 {
			values.Set(form[i], form[i+1])
		}
		return client.Upload("/api/upload", values, webtest.File{Field: "file", Name: name, Content: pdf}).AssertOK().JSON[uploads.View]()
	}

	if empty := state(t, client); len(empty.Months) != 0 || empty.CycleDay != 1 || empty.CycleText != "January 2027 is 1 to 31 Jan 2027" {
		t.Errorf("empty = %+v", empty)
	}

	two := upload("two.pdf", samples.PDF(samples.Text("two_cards")))
	if two.Status != imports.StatusSaved || len(two.Cards) != 2 || !two.Cards[0].New || two.Cards[0].Name == "" || len(state(t, client).Cards) != 2 {
		t.Errorf("two cards = %+v", two)
	}
	if again := upload("two.pdf", samples.PDF(samples.Text("two_cards"))); again.Status != imports.StatusReplaced || again.Cards[0].New {
		t.Errorf("again = %+v", again)
	}
	if v := upload("notes.pdf", []byte("<b>no</b>")); v.Status != imports.StatusFailed {
		t.Errorf("not a PDF = %+v", v)
	}
	bad := upload("bad.pdf", samples.PDF(strings.Replace(samples.Text("account"), "18.00-", "19.00-", 1)))
	differs := false
	for _, c := range state(t, client).Cards {
		differs = differs || c.Last4 == "5678" && c.Differs
	}
	if bad.Status != imports.StatusSaved || !differs {
		t.Errorf("a statement that does not add up = %+v", bad)
	}
	if kept := unmatched(); kept != 1 {
		t.Errorf("%d unmatched texts kept, want only the bad one", kept)
	}

	// A locked file: refused, wrong password, right password, then remembered.
	locked := samples.Locked()
	if v := upload("locked.pdf", locked); v.Status != imports.StatusLocked {
		t.Errorf("locked = %+v", v)
	}
	if v := upload("locked.pdf", locked, "password", "wrong", "remember", "1"); v.Status != imports.StatusLocked || len(state(t, client).Passwords) != 0 {
		t.Errorf("wrong password = %+v", v)
	}
	if v := upload("locked.pdf", locked, "password", "secret", "remember", "1"); v.Status == imports.StatusLocked {
		t.Errorf("right password = %+v", v.Status)
	}
	if saved := state(t, client).Passwords; len(saved) != 1 || saved[0].Bank != "CIMB" {
		t.Errorf("passwords = %+v", saved)
	}
	if v := upload("locked.pdf", locked); v.Status == imports.StatusLocked {
		t.Error("the saved password was not used")
	}

	// A card that was not used has nothing to list.
	unused := samples.PDF("MAYBANK CREDIT CARD STATEMENT\nStatement Date 14 JAN 27  Payment Due Date 03 FEB 27  Credit Limit 20,000.00\nAccount Number\n5400 **** **** 9876\nMinimum Payment 0.00\n")
	if v := upload("unused.pdf", unused); v.Status != imports.StatusUnused || !strings.Contains(v.Text, "9876") {
		t.Errorf("unused = %+v", v)
	}
	if v := upload("unused.pdf", unused, "unused", "1"); v.Status != imports.StatusSaved || len(v.Cards) != 1 {
		t.Errorf("confirmed unused = %+v", v)
	}

	before := state(t, client)
	card := before.Cards[0]
	path, month := "/cards/"+strconv.FormatInt(card.ID, 10), "/months/2026-12/card/"+strconv.FormatInt(card.ID, 10)
	edit := func(body fields) ledger.StateView {
		t.Helper()
		return saved(t, client, http.MethodPatch, path, body)
	}
	if named := edit(fields{"name": "  Daily   card "}); named.Cards[0].Name != "Daily card" || named.Cards[0].Bank != card.Bank {
		t.Errorf("named = %+v", named.Cards[0])
	}
	// A renamed bank shows on the card and in Settings.
	renamed := edit(fields{"name": "", "bank": " My  bank "})
	if c := renamed.Cards[0]; c.Name != "My bank" || c.Bank != "My bank" || c.Printed != card.Bank || !slices.Contains(renamed.PasswordFor, ledger.BankView{ID: card.Bank, Name: "My bank"}) {
		t.Errorf("renamed = %+v, %+v", c, renamed.PasswordFor)
	}
	if again := edit(fields{"bank": ""}); again.Cards[0].Bank != card.Bank || len(again.Cards) != len(before.Cards) {
		t.Errorf("the printed name did not come back: %+v", again.Cards[0])
	}
	refused(t, client, http.MethodPatch, path, fields{"bank": strings.Repeat("x", 41)}, "A name can have up to 40 letters")
	if off := edit(fields{"inUse": false}); off.Cards[0].InUse {
		t.Error("the card is still in use")
	}
	if v := setCycle(t, client, 1); v.CycleDay != 1 || !strings.HasPrefix(v.Months[0].Span, "1 to ") {
		t.Errorf("cycle day = %+v", v.Months[0])
	}
	refused(t, client, http.MethodPut, "/settings/cycle", fields{"day": 32}, "The day must be from 1 to 31")

	// The whole app follows the start day: each month's dates, its total and its list.
	for _, day := range []int{1, 10, 25, 31} {
		for _, m := range setCycle(t, client, day).Months {
			named, err := time.Parse("2006-01", m.Ref)
			if err != nil {
				t.Fatal(err)
			}
			list := list(client, "/months/"+m.Ref+"/all")
			if want := ledger.Span(ledger.MonthEndingIn(named.Year(), named.Month(), day)); m.Span != want || list.Total != m.Total {
				t.Errorf("day %d, %s: %s, total %s, list %s", day, m.Ref, m.Span, m.Total, list.Total)
			}
		}
	}
	setCycle(t, client, 25)

	client.Get(month).AssertProp("card.line", "Card 1111").AssertPropMissing("left")
	rows := list(client, month).Rows
	if len(rows) == 0 {
		t.Fatal("no transactions")
	}

	// A chosen category holds for the shop, and can be taken back.
	first := rows[0]
	moved := func(category string) ledger.TransactionView {
		t.Helper()
		saved(t, client, http.MethodPut, "/settings/shops", fields{"id": first.ID, "category": category})
		return list(client, month).Rows[0]
	}
	if row := moved("Education"); row.Group != "Education" || row.Own != "Education" || row.Amount != first.Amount {
		t.Errorf("moved = %+v", row)
	}
	if shops := state(t, client).Shops; len(shops) != 1 || shops[0].Category != "Education" || shops[0].Usual != first.Group {
		t.Errorf("shops = %+v", shops)
	}
	if row := moved(""); row != first {
		t.Errorf("moved back = %+v, want %+v", row, first)
	}
	refused(t, client, http.MethodPut, "/settings/shops", fields{"id": first.ID, "category": "Nonsense"}, "That category does not exist")

	seen := map[int64]bool{}
	for _, c := range state(t, client).Cards {
		for _, s := range c.Statements {
			if !seen[s.ID] {
				seen[s.ID] = true
				saved(t, client, http.MethodDelete, "/statements/"+strconv.FormatInt(s.ID, 10), nil)
			}
		}
	}
	if kept, left := unmatched(), len(state(t, client).Cards); kept != 0 || left != 0 {
		t.Errorf("%d unmatched texts and %d cards left", kept, left)
	}
}

// Problems come back to the screen that asked, with a text for the owner.
func TestProblems(t *testing.T) {
	client := at(t, "2027-01-20")
	const gone, unreadable = "This is not here any more", "The request could not be read"
	for _, c := range []struct {
		what, method, path string
		body               fields
		text               string
	}{
		{"an answer that is not offered", http.MethodPut, "/settings/transfers", fields{"id": "X", "answer": "maybe"}, "That is not one of the answers"},
		{"an unknown field", http.MethodPut, "/settings/cycle", fields{"day": 1, "extra": 1}, unreadable},
		{"a wrong type", http.MethodPut, "/settings/cycle", fields{"day": "one"}, unreadable},
		{"a card that is gone", http.MethodPatch, "/cards/9", fields{"name": "x"}, gone},
		{"a card that is not a number", http.MethodPatch, "/cards/x", fields{"name": "x"}, gone},
		{"a statement that is gone", http.MethodDelete, "/statements/9", nil, gone},
		{"a shop that is gone", http.MethodPut, "/settings/shops", fields{"id": 9, "category": ""}, gone},
	} {
		t.Run(c.what, func(t *testing.T) { refused(t, client, c.method, c.path, c.body, c.text) })
	}
	for _, c := range []struct {
		what   string
		res    *webtest.Response
		status int
		text   string
	}{
		{"a wrong address", client.Get("/api/nothing"), http.StatusNotFound, gone},
		{"no file", client.Upload("/api/upload", url.Values{"password": {"x"}}), http.StatusBadRequest, "No file was sent"},
		{"a file that is too large", client.Upload("/api/upload", nil, webtest.FakeFile("file", "big.pdf", 20<<10+1)), http.StatusRequestEntityTooLarge, "This file is larger than 20 MB"},
	} {
		if c.res.Status != c.status || c.res.JSON[map[string]string]()["error"] != c.text {
			t.Errorf("%s: %d %s, want %d %s", c.what, c.res.Status, c.res.Body, c.status, c.text)
		}
	}
	for _, path := range []string{"/nothing", "/months/2026-13", "/months/2026-12", "/months/2026-12/all", "/cards/9", "/cards/x"} {
		client.Get(path).AssertNotFound().AssertInertia("Error").AssertProp("error.status", http.StatusNotFound)
	}
	client.AssertNothingReported()
}

// Other websites must not be able to change or read anything while the owner is logged in.
func TestOtherWebsites(t *testing.T) {
	client := at(t, "2027-01-20")
	add(t, client, "0001", "2026-12-01", "2026-12-31", bought(t, "2026-12-14", "PARKING", 200))
	other := client.WithHeader("Origin", "https://evil.example").WithHeader("Sec-Fetch-Site", "cross-site")
	other.Delete("/statements/1").AssertForbidden()
	other.WithHeader("Sec-Fetch-Site", "").Delete("/statements/1").AssertForbidden() // an older browser
	other.PutJSON("/settings/cycle", fields{"day": 9}).AssertForbidden()
	other.Get("/").AssertHeaderMissing("Access-Control-Allow-Origin")
	client.AssertDatabaseCount("statements", 1)
	// A request can ask to be treated as another method in some Laravel apps. Not here.
	client.WithHeader("X-HTTP-Method-Override", "DELETE").Post("/statements/1", url.Values{"_method": {"DELETE"}}).AssertMethodNotAllowed()
	client.AssertDatabaseCount("statements", 1)
}

func TestSharedFilesWithoutTheWorker(t *testing.T) {
	client := at(t, "2027-01-20").WithoutRedirects()
	client.PostBody("/share", "text/plain", []byte("x")).AssertStatus(http.StatusSeeOther).AssertHeader("Location", "/")
}

func TestHeaders(t *testing.T) {
	client := at(t, "2027-01-20")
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

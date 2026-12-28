package feature_test

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"app/ledger"
	"app/settings"
	"app/tests"
)

func TestTransactionPages(t *testing.T) {
	client := at(t, "2026-07-01")
	save(t, client, "a", big("1111", tests.On(t, "2026-06-01"), 120))
	seen := map[string]bool{}
	var sizes []int
	for after, first := "", true; first || after != ""; first = false {
		page := list(client, "/months/2026-06/all?after="+url.QueryEscape(after))
		if page.Total != "191.40" { // 120 of 1.00, plus 0.00 to 1.19
			t.Errorf("total = %s", page.Total)
		}
		for _, r := range page.Rows {
			if seen[r.Title] {
				t.Errorf("%s is on two pages", r.Title)
			}
			seen[r.Title] = true
		}
		sizes = append(sizes, len(page.Rows))
		// Adding an earlier or later purchase between pages repeats nothing.
		if first {
			save(t, client, "b", big("2222", tests.On(t, "2026-07-01"), 3))
		}
		after = page.Next
	}
	if len(seen) != 120 || fmt.Sprint(sizes) != "[50 50 20]" {
		t.Errorf("%d transactions in pages of %v", len(seen), sizes)
	}
	client.Get("/months/2026-06/all?after=x").AssertBadRequest().AssertInertia("Error")
}

func TestLedgerFollowsChanges(t *testing.T) {
	client := at(t, "2026-07-01")
	ctx, app := client.Context(), tests.Services(client)
	read := func() *ledger.Ledger {
		t.Helper()
		l, err := app.Ledger.Ledger(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	save(t, client, "a", big("1111", tests.On(t, "2026-05-25"), 5))
	before := read()
	if read() != before {
		t.Error("worked out again although nothing changed")
	}
	id := state(t, client).Cards[0].Statements[0].ID
	// In this order: deleting the only statement of a card also removes the card.
	for _, step := range []struct {
		what   string
		change func()
	}{
		{"rename", func() { saved(t, client, http.MethodPatch, "/cards/1", fields{"name": "Daily"}) }},
		{"cycle day", func() { setCycle(t, client, 10) }},
		{"answer", func() {
			saved(t, client, http.MethodPut, "/settings/transfers", fields{"id": "K", "answer": ledger.AnswerOwn})
		}},
		{"category", func() { saved(t, client, http.MethodPut, "/settings/shops", fields{"id": 1, "category": "Education"}) }},
		{"import", func() { save(t, client, "b", big("1111", tests.On(t, "2026-06-25"), 5)) }},
		{"delete", func() { saved(t, client, http.MethodDelete, fmt.Sprintf("/statements/%d", id), nil) }},
		{"day", func() { client.TravelTo(tests.On(t, "2026-07-02")) }},
	} {
		before := read()
		step.change()
		if read() == before {
			t.Errorf("%s: still the old numbers", step.what)
		}
	}
	if answers, err := settings.Answers(ctx); err != nil || answers["K"] != ledger.AnswerOwn {
		t.Errorf("answers = %v, %v", answers, err)
	}
	// Passwords are added to a copy, never to the shared one.
	if err := app.Vault.Save(ctx, "CIMB", "invented"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if v := state(t, client); len(v.Passwords) != 1 {
			t.Errorf("%d passwords", len(v.Passwords))
		}
	}
}

func TestCompressedAnswers(t *testing.T) {
	client := at(t, "2026-07-01")
	zipped := client.WithHeader("Accept-Encoding", "gzip, br")
	res := zipped.Get("/api/offline").AssertOK().AssertHeader("Content-Encoding", "gzip").AssertHeader("Vary", "Accept-Encoding")
	zip, err := gzip.NewReader(strings.NewReader(res.Body))
	if err != nil {
		t.Fatal(err)
	}
	var v struct{ Pages []string }
	if err := json.NewDecoder(zip).Decode(&v); err != nil || len(v.Pages) == 0 {
		t.Errorf("offline = %+v, %v", v, err)
	}
	client.Get("/api/offline").AssertHeaderMissing("Content-Encoding").AssertJSONPath("pages.0", "/")
	zipped.Get("/months/2026-06/nothing").AssertNotFound().AssertHeader("Content-Encoding", "gzip")
	zipped.Get("/api/export.csv").AssertOK().AssertHeaderMissing("Content-Encoding")
}

// Five years, four cards, 60 purchases on each statement.
func BenchmarkState(b *testing.B) {
	client := at(b, "2027-01-20")
	for m := range 60 {
		for c := range 4 {
			st := big(fmt.Sprintf("%04d", c+1), tests.On(b, "2022-01-25").AddDate(0, m, 0), 60)
			save(b, client, fmt.Sprint(m, c), st)
		}
	}
	ctx, book := client.Context(), tests.Services(client).Ledger
	b.Run("after a change", func(b *testing.B) {
		for b.Loop() {
			err := book.Write(ctx, func(context.Context) error { return nil })
			if err != nil {
				b.Fatal(err)
			}
			if _, err := book.State(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("again", func(b *testing.B) {
		for b.Loop() {
			if _, err := book.State(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})
}

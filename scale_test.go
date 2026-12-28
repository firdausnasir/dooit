package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"
)

// bigStatement is an invented statement with n purchases of 1.00 or more, many
// of them on the same day.
func bigStatement(last4 string, start time.Time, n int) *Statement {
	st := &Statement{Bank: "CIMB", Type: accountCredit, Last4: last4, Start: start, End: start.AddDate(0, 1, -1), Verified: true}
	for i := range n {
		st.Rows = append(st.Rows, Row{Date: start.AddDate(0, 0, i%20), Description: fmt.Sprintf("SHOP %d", i), Cents: int64(100 + i), Direction: "debit"})
	}
	return st
}

func importBig(t testing.TB, store *Store, st *Statement) {
	t.Helper()
	name := st.Last4 + st.Start.Format(dateFormat)
	if _, err := store.Import(t.Context(), name, []byte(name), st); err != nil {
		t.Fatal(err)
	}
}

func getJSON(t *testing.T, h http.Handler, path string, v any) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s: %d %s", path, w.Code, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatal(err)
	}
}

func TestTransactionPages(t *testing.T) {
	store := newTestStore(t)
	importBig(t, store, bigStatement("1111", on(t, "2026-06-01"), 120))
	s := &server{store: store, vault: vault{store, filepath.Join(t.TempDir(), "k")}, today: func() time.Time { return on(t, "2026-07-01") }}
	seen := map[string]bool{}
	var sizes []int
	for after, first := "", true; first || after != ""; first = false {
		var page transactionsView
		getJSON(t, s.handler(), "/api/transactions?month=2026-06&after="+url.QueryEscape(after), &page)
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
			importBig(t, store, bigStatement("2222", on(t, "2026-07-01"), 3))
		}
		after = page.Next
	}
	if len(seen) != 120 || fmt.Sprint(sizes) != "[50 50 20]" {
		t.Errorf("%d transactions in pages of %v", len(seen), sizes)
	}
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/transactions?month=2026-06&after=x", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("a broken cursor: %d", w.Code)
	}
}

func TestSnapshotFollowsChanges(t *testing.T) {
	store := newTestStore(t)
	day := on(t, "2026-07-01")
	s := &server{store: store, vault: vault{store, filepath.Join(t.TempDir(), "k")}, today: func() time.Time { return day }}
	read := func() *snapshot {
		t.Helper()
		c, err := s.snapshot(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	importBig(t, store, bigStatement("1111", on(t, "2026-05-25"), 5))
	before := read()
	if read() != before {
		t.Error("worked out again although nothing changed")
	}
	name := "Daily"
	// In this order: deleting the only statement of a card also removes the card.
	for _, step := range []struct {
		what   string
		change func() error
	}{
		{"rename", func() error { return store.SetCard(t.Context(), 1, CardChange{Name: &name}) }},
		{"cycleDay", func() error { return store.SetSetting(t.Context(), settingCycleDay, "10") }},
		{"answer", func() error { return store.SetAnswer(t.Context(), "K", answerOwn) }},
		{"import", func() error { importBig(t, store, bigStatement("1111", on(t, "2026-06-25"), 5)); return nil }},
		{"delete", func() error { _, err := store.DeleteStatement(t.Context(), 1); return err }},
		{"day", func() error { day = day.AddDate(0, 0, 1); return nil }},
	} {
		before := read()
		if err := step.change(); err != nil {
			t.Fatal(err)
		}
		if read() == before {
			t.Errorf("%s: still the old numbers", step.what)
		}
	}
	// Passwords are added to a copy, never to the shared snapshot.
	if err := s.vault.save(t.Context(), "CIMB", "invented"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if v, err := s.state(t.Context()); err != nil || len(v.Passwords) != 1 {
			t.Errorf("passwords = %d, %v", len(v.Passwords), err)
		}
	}
}

func TestCompressedAnswers(t *testing.T) {
	store := newTestStore(t)
	s := &server{store: store, vault: vault{store, filepath.Join(t.TempDir(), "k")}, today: func() time.Time { return on(t, "2026-07-01") }}
	get := func(path, accept string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept-Encoding", accept)
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, r)
		return w
	}
	w := get("/api/state", "gzip, br")
	zip, err := gzip.NewReader(w.Body)
	if err != nil || w.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("not compressed: %v", err)
	}
	var v stateView
	if err := json.NewDecoder(zip).Decode(&v); err != nil {
		t.Error(err)
	}
	if w := get("/api/state", ""); w.Header().Get("Content-Encoding") != "" || !json.Valid(w.Body.Bytes()) {
		t.Error("compressed for a client that did not ask")
	}
	if w := get("/api/transactions?month=x", "gzip"); w.Code != http.StatusBadRequest {
		t.Errorf("a compressed error has status %d", w.Code)
	}
}

// Five years, four cards, 60 purchases on each statement.
func BenchmarkState(b *testing.B) {
	store, err := openStore(filepath.Join(b.TempDir(), "b.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()
	for m := range 60 {
		for c := range 4 {
			importBig(b, store, bigStatement(fmt.Sprintf("%04d", c+1), date(2022, 1, 25).AddDate(0, m, 0), 60))
		}
	}
	s := &server{store: store, today: func() time.Time { return date(2027, 1, 20) }}
	b.Run("after a change", func(b *testing.B) {
		for b.Loop() {
			store.version.Add(1)
			s.snapshot(b.Context())
		}
	})
	b.Run("again", func(b *testing.B) {
		for b.Loop() {
			s.snapshot(b.Context())
		}
	})
}

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := openStore(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func importSample(t *testing.T, store *Store, name string) {
	t.Helper()
	if _, err := store.Import(t.Context(), name+".pdf", []byte(name), parseSample(t, name)); err != nil {
		t.Fatal(err)
	}
}

func on(t *testing.T, day string) time.Time {
	t.Helper()
	d, err := time.Parse(dateFormat, day)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func ledgerOf(t *testing.T, store *Store, today string, cycleDay int) *ledger {
	t.Helper()
	s := &server{store: store, today: func() time.Time { return on(t, today) }}
	if err := store.SetSetting(t.Context(), settingCycleDay, strconv.Itoa(cycleDay)); err != nil {
		t.Fatal(err)
	}
	l, err := s.ledger(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func expectTotal(t *testing.T, store *Store, day, want string) month {
	t.Helper()
	m := ledgerOf(t, store, "2027-02-20", 25).month(monthOf(on(t, day), 25))
	if got := decimal(m.Cents); got != want {
		t.Errorf("month with %s = %s, want %s", day, got, want)
	}
	addsUp(t, m)
	return m
}

func addsUp(t *testing.T, m month) {
	t.Helper()
	var cards, categories int64
	for _, c := range m.Cards {
		cards += c.Cents
	}
	for _, c := range m.Categories {
		categories += c.Cents
	}
	if cards != m.Cents || categories != m.Cents {
		t.Errorf("%s: total %d, but cards %d, categories %d", monthName(m.Period), m.Cents, cards, categories)
	}
}

// Statement dates do not line up with cycleDay, and paying the card or moving money
// between accounts must not be counted on top of the purchases.
func TestMonthTotals(t *testing.T) {
	for _, order := range [][]string{{"card", "account", "columns"}, {"columns", "account", "card"}} {
		store := newTestStore(t)
		for _, name := range order {
			importSample(t, store, name)
		}
		// Card 25.50 + 88.40 + 399.00, account 45.90 + 18.00, columns 60 + 100 + 1.
		// The 300.00 transfer and 1,000.00 card payment are left out.
		m := expectTotal(t, store, "2026-12-01", "737.80")
		expectTotal(t, store, "2027-01-01", "627.50") // 12.50 + 700.00 less an 85.00 refund
		if m.Status != statusMissing || m.First == nil {
			t.Errorf("nothing covers 25 to 30 Nov but the month is %q", m.Status)
		}
	}
}

func TestCardsAreSavedAndGrouped(t *testing.T) {
	store := newTestStore(t)
	first, err := store.Import(t.Context(), "a.pdf", []byte("a"), parseSample(t, "two_cards"))
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Cards) != 2 || !first.Cards[0].New || !first.Cards[1].New {
		t.Errorf("cards = %+v", first.Cards)
	}
	got := map[string]int64{}
	for _, c := range expectTotal(t, store, "2026-12-01", "160.00").Cards {
		got[c.Last4] = c.Cents
	}
	if got["1111"] != 6000 || got["2222"] != 10000 {
		t.Errorf("by card = %v", got)
	}
	expectTotal(t, store, "2026-11-24", "40.00")

	// The same file again replaces the first result and adds no card.
	again, err := store.Import(t.Context(), "a.pdf", []byte("a"), parseSample(t, "two_cards"))
	if err != nil || !again.Replaced || again.Cards[0].New || again.Cards[1].New {
		t.Errorf("again = %+v, %v", again, err)
	}
	expectTotal(t, store, "2026-12-01", "160.00")
}

// Cards wrongly saved as one are split when the same file is read again.
func TestReimportSplitsCards(t *testing.T) {
	store := newTestStore(t)
	merged := parseSample(t, "two_cards")
	for i := range merged.Rows {
		merged.Rows[i].Last4 = ""
	}
	for _, st := range []*Statement{merged, parseSample(t, "two_cards")} {
		if _, err := store.Import(t.Context(), "a.pdf", []byte("a"), st); err != nil {
			t.Fatal(err)
		}
	}
	if m := expectTotal(t, store, "2026-12-01", "160.00"); len(m.Cards) != 2 {
		t.Errorf("%d cards", len(m.Cards))
	}
}

func TestImportIsIdempotent(t *testing.T) {
	store := newTestStore(t)
	importSample(t, store, "card")
	importSample(t, store, "card")
	if _, err := store.Import(t.Context(), "again.pdf", []byte("same statement, different bytes"), parseSample(t, "card")); err != errAlreadyImported {
		t.Errorf("err = %v", err)
	}
	expectTotal(t, store, "2026-12-20", "512.90")
	if statements, _ := store.Statements(t.Context()); len(statements) != 1 {
		t.Errorf("%d statements", len(statements))
	}
}

func TestRepeatedPurchases(t *testing.T) {
	parking := Row{Date: on(t, "2026-12-14"), Description: "PARKING", Cents: 200, Direction: moneyOut}
	store := newTestStore(t)
	add(t, store, "X", accountCredit, "0001", "2026-11-15", "2026-12-14", parking, parking)
	expectTotal(t, store, "2026-12-14", "4.00")
	// The next statement posts a third purchase made on the closing day.
	add(t, store, "X", accountCredit, "0001", "2026-12-15", "2026-12-31", parking)
	expectTotal(t, store, "2026-12-14", "6.00")
	// An overlapping statement repeats two of them.
	add(t, store, "X", accountCredit, "0001", "2026-12-01", "2026-12-20", parking, parking, out(t, "2026-12-02", "NEW", 100))
	expectTotal(t, store, "2026-12-14", "7.00")
}

func TestDeleteStatement(t *testing.T) {
	store := newTestStore(t)
	importSample(t, store, "two_cards")
	statements, _ := store.Statements(t.Context())
	if _, err := store.DeleteStatement(t.Context(), statements[0].ID); err != nil {
		t.Fatal(err)
	}
	txns, _ := store.Txns(t.Context())
	accounts, _ := store.Accounts(t.Context())
	if len(txns) != 0 || len(accounts) != 0 {
		t.Errorf("%d transactions and %d cards left", len(txns), len(accounts))
	}
}

func TestOlderDatabaseIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	store, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	store.db.Exec("PRAGMA user_version = 0")
	store.Close()
	if _, err := openStore(path); err == nil {
		t.Error("an older database was opened")
	}
}

func TestPasswordsAreSealed(t *testing.T) {
	store := newTestStore(t)
	v := vault{store, filepath.Join(t.TempDir(), "key", "file")}
	ctx := t.Context()
	for _, bank := range []string{"", "CIMB", "CIMB"} { // the second gives the first its bank
		if err := v.save(ctx, bank, "opensesame"); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := v.list(ctx)
	if err != nil || len(saved) != 1 || saved[0].Text != "opensesame" || saved[0].Bank != "CIMB" {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	var sealed []byte
	if err := store.db.QueryRow("SELECT sealed FROM passwords").Scan(&sealed); err != nil || bytes.Contains(sealed, []byte("opensesame")) {
		t.Errorf("the password is readable in the database, %v", err)
	}
	// Without its key nothing is lost silently, and no new key replaces it.
	lost := vault{store, filepath.Join(t.TempDir(), "other")}
	if saved, err := lost.list(ctx); !errors.Is(err, errKeyMissing) || len(saved) != 1 {
		t.Errorf("missing key: %v", err)
	}
	if err := lost.save(ctx, "CIMB", "another"); !errors.Is(err, errKeyMissing) {
		t.Errorf("save with a missing key: %v", err)
	}
	if err := lost.clear(ctx); err != nil {
		t.Fatal(err)
	}
	if err := lost.save(ctx, "CIMB", "another"); err != nil {
		t.Errorf("save after clearing: %v", err)
	}
}

func TestAPI(t *testing.T) {
	store := newTestStore(t)
	unmatched := filepath.Join(t.TempDir(), "unmatched")
	app := &server{store: store, vault: vault{store, filepath.Join(t.TempDir(), "key", "file")}, unmatched: unmatched, today: func() time.Time { return on(t, "2027-01-20") }}
	handler := app.handler()
	send := func(method, path, contentType string, body []byte, want int, into any) {
		t.Helper()
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		r.Header.Set("Content-Type", contentType)
		r.Header.Set("Origin", "http://example.com")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
		if into != nil {
			if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
				t.Fatal(err)
			}
		}
	}
	post := func(path, body string, want int) (v stateView) {
		t.Helper()
		send("POST", path, "application/json", []byte(body), want, &v)
		return v
	}
	upload := func(name string, pdf []byte, fields ...string) (v uploadView) {
		t.Helper()
		var form bytes.Buffer
		mw := multipart.NewWriter(&form)
		part, _ := mw.CreateFormFile("file", name)
		part.Write(pdf)
		for i := 0; i < len(fields); i += 2 {
			mw.WriteField(fields[i], fields[i+1])
		}
		mw.Close()
		send("POST", "/api/upload", mw.FormDataContentType(), form.Bytes(), http.StatusOK, &v)
		return v
	}

	var empty stateView
	send("GET", "/api/state", "", nil, http.StatusOK, &empty)
	if len(empty.Months) != 0 || empty.CycleDay != 1 || empty.CycleText != "January 2027 is 1 to 31 Jan 2027" {
		t.Errorf("empty = %+v", empty)
	}

	two := upload("two.pdf", makePDF(sample(t, "two_cards")))
	if two.Status != uploadSaved || len(two.Cards) != 2 || !two.Cards[0].New || len(two.State.Cards) != 2 {
		t.Errorf("two cards = %+v", two)
	}
	if again := upload("two.pdf", makePDF(sample(t, "two_cards"))); again.Status != uploadReplaced || again.Cards[0].New {
		t.Errorf("again = %+v", again)
	}
	if v := upload("notes.pdf", []byte("<b>no</b>")); v.Status != uploadFailed {
		t.Errorf("not a PDF = %+v", v)
	}
	if v := upload("bad.pdf", makePDF(strings.Replace(sample(t, "account"), "18.00-", "19.00-", 1))); v.Status != uploadSaved || !v.State.Cards[slices.IndexFunc(v.State.Cards, func(c cardView) bool { return c.Last4 == "5678" })].Differs {
		t.Errorf("a statement that does not add up = %+v", v)
	}
	if kept, _ := filepath.Glob(unmatched + "/*.txt"); len(kept) != 1 {
		t.Errorf("%d unmatched texts kept, want only the bad one", len(kept))
	}

	// A locked file: refused, wrong password, right password, then remembered.
	locked := lockedSample(t)
	if v := upload("locked.pdf", locked); v.Status != uploadLocked {
		t.Errorf("locked = %+v", v)
	}
	if v := upload("locked.pdf", locked, "password", "wrong", "remember", "1"); v.Status != uploadLocked || len(v.State.Passwords) != 0 {
		t.Errorf("wrong password = %+v", v)
	}
	if v := upload("locked.pdf", locked, "password", "secret", "remember", "1"); v.Status == uploadLocked || len(v.State.Passwords) != 1 || v.State.Passwords[0].Bank != "CIMB" {
		t.Errorf("right password = %+v, passwords %+v", v.Status, v.State.Passwords)
	}
	if v := upload("locked.pdf", locked); v.Status == uploadLocked {
		t.Error("the saved password was not used")
	}

	// A card that was not used has nothing to list.
	unused := "MAYBANK CREDIT CARD STATEMENT\nStatement Date 14 JAN 27  Payment Due Date 03 FEB 27  Credit Limit 20,000.00\nAccount Number\n5400 **** **** 9876\nMinimum Payment 0.00\n"
	if v := upload("unused.pdf", makePDF(unused)); v.Status != uploadUnused || !strings.Contains(v.Text, "9876") {
		t.Errorf("unused = %+v", v)
	}
	if v := upload("unused.pdf", makePDF(unused), "unused", "1"); v.Status != uploadSaved || len(v.Cards) != 1 {
		t.Errorf("confirmed unused = %+v", v)
	}

	var state stateView
	send("GET", "/api/state", "", nil, http.StatusOK, &state)
	card := state.Cards[0]
	named := post("/api/cards/"+strconv.FormatInt(card.ID, 10), `{"name":"  Daily   card "}`, http.StatusOK)
	if named.Cards[0].Name != "Daily card" || named.Cards[0].Bank != card.Bank {
		t.Errorf("named = %+v", named.Cards[0])
	}
	// A renamed bank shows on the card and in Settings.
	renamed := post("/api/cards/"+strconv.FormatInt(card.ID, 10), `{"name":"","bank":" My  bank "}`, http.StatusOK)
	if c := renamed.Cards[0]; c.Name != "My bank" || c.Bank != "My bank" || c.Printed != card.Bank || !slices.Contains(renamed.PasswordFor, bankView{card.Bank, "My bank"}) {
		t.Errorf("renamed = %+v, %+v", c, renamed.PasswordFor)
	}
	if again := post("/api/cards/"+strconv.FormatInt(card.ID, 10), `{"bank":""}`, http.StatusOK); again.Cards[0].Bank != card.Bank || len(again.Cards) != len(state.Cards) {
		t.Errorf("the printed name did not come back: %+v", again.Cards[0])
	}
	post("/api/cards/"+strconv.FormatInt(card.ID, 10), `{"bank":"`+strings.Repeat("x", 41)+`"}`, http.StatusBadRequest)
	if off := post("/api/cards/"+strconv.FormatInt(card.ID, 10), `{"inUse":false}`, http.StatusOK); off.Cards[0].InUse {
		t.Error("the card is still in use")
	}
	if v := post("/api/cycle", `{"day":1}`, http.StatusOK); v.CycleDay != 1 || !strings.HasPrefix(v.Months[0].Span, "1 to ") {
		t.Errorf("cycleDay = %+v", v.Months[0])
	}
	post("/api/cycle", `{"day":32}`, http.StatusBadRequest)
	// The whole app follows the start day: each month's dates, its total and its list.
	for _, day := range []int{1, 10, 25, 31} {
		v := post("/api/cycle", fmt.Sprintf(`{"day":%d}`, day), http.StatusOK)
		for _, m := range v.Months {
			at, _ := time.Parse("2006-01", m.Ref)
			var list transactionsView
			send("GET", "/api/transactions?month="+m.Ref, "", nil, http.StatusOK, &list)
			if want := monthEndingIn(at.Year(), at.Month(), day); m.Span != span(want) || list.Total != m.Total {
				t.Errorf("day %d, %s: %s, total %s, list %s", day, m.Ref, m.Span, m.Total, list.Total)
			}
		}
	}
	post("/api/answers", `{"id":"X","answer":"maybe"}`, http.StatusBadRequest)
	post("/api/cycle", `{"day":25}`, http.StatusOK)

	var list transactionsView
	send("GET", "/api/transactions?month=2026-12&card="+strconv.FormatInt(card.ID, 10), "", nil, http.StatusOK, &list)
	if len(list.Rows) == 0 || list.Total == "" {
		t.Errorf("transactions = %+v", list)
	}

	// A chosen category holds for the shop, and can be taken back.
	first := list.Rows[0]
	moved := func(category string) (row transactionView) {
		post("/api/category", fmt.Sprintf(`{"id":%d,"category":%q}`, first.ID, category), http.StatusOK)
		send("GET", "/api/transactions?month=2026-12&card="+strconv.FormatInt(card.ID, 10), "", nil, http.StatusOK, &list)
		return list.Rows[0]
	}
	if row := moved("Education"); row.Group != "Education" || row.Own != "Education" || row.Amount != first.Amount {
		t.Errorf("moved = %+v", row)
	}
	send("GET", "/api/state", "", nil, http.StatusOK, &state)
	if len(state.Shops) != 1 || state.Shops[0].Category != "Education" || state.Shops[0].Usual != first.Group {
		t.Errorf("shops = %+v", state.Shops)
	}
	if row := moved(""); row != first {
		t.Errorf("moved back = %+v, want %+v", row, first)
	}
	post("/api/category", fmt.Sprintf(`{"id":%d,"category":"Nonsense"}`, first.ID), http.StatusBadRequest)

	r := httptest.NewRequest("DELETE", "/api/statements/1", nil)
	r.Header.Set("Origin", "https://evil.example")
	w := httptest.NewRecorder()
	if handler.ServeHTTP(w, r); w.Code != http.StatusForbidden {
		t.Errorf("write from another site: %d", w.Code)
	}
	statements, _ := store.Statements(t.Context())
	for _, s := range statements {
		send("DELETE", "/api/statements/"+strconv.FormatInt(s.ID, 10), "", nil, http.StatusOK, &state)
	}
	if kept, _ := filepath.Glob(unmatched + "/*.txt"); len(kept) != 0 || len(state.Cards) != 0 {
		t.Errorf("%d unmatched texts and %d cards left", len(kept), len(state.Cards))
	}
	send("GET", "/api/nothing", "", nil, http.StatusNotFound, nil)
}

func TestSharedFilesWithoutTheWorker(t *testing.T) {
	app := &server{store: newTestStore(t), today: today}
	w := httptest.NewRecorder()
	app.handler().ServeHTTP(w, httptest.NewRequest("POST", "/share", strings.NewReader("x")))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("got %d to %q", w.Code, w.Header().Get("Location"))
	}
}

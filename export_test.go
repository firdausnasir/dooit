package main

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func get(t *testing.T, store *Store, path string) *httptest.ResponseRecorder {
	t.Helper()
	app := &server{store: store, vault: vault{store, filepath.Join(t.TempDir(), "file")}, today: func() time.Time { return on(t, "2027-01-20") }}
	w := httptest.NewRecorder()
	app.handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Disposition"), "dooit-2027-01-20.") {
		t.Fatalf("%s: %d %v", path, w.Code, w.Header())
	}
	return w
}

// The Spent column adds up to the same totals as the app, month by month.
func TestCSVAddsUp(t *testing.T) {
	store := newTestStore(t)
	for _, name := range []string{"account", "card", "two_cards"} {
		importSample(t, store, name)
	}
	l := ledgerOf(t, store, "2027-01-20", 25)
	text, marked := bytes.CutPrefix(get(t, store, "/api/export.csv").Body.Bytes(), []byte("\ufeff"))
	rows, err := csv.NewReader(bytes.NewReader(text)).ReadAll()
	if err != nil || !marked || len(rows) != len(l.txns)+1 {
		t.Fatalf("%d rows for %d transactions, marked %v, %v", len(rows), len(l.txns), marked, err)
	}
	spent := map[string]int64{}
	for _, r := range rows[1:] {
		cents, err := parseCents(r[8])
		if err != nil || r[9] != currency {
			t.Fatalf("row %q: %v", r, err)
		}
		spent[r[1]] += cents
	}
	for _, m := range l.months() {
		if spent[ref(m.Period)] != m.Cents {
			t.Errorf("%s: the file has %d, the app %d", ref(m.Period), spent[ref(m.Period)], m.Cents)
		}
	}
}

func TestPlainCell(t *testing.T) {
	for in, want := range map[string]string{"": "", "KEDAI KOPI": "KEDAI KOPI", "=1+1": "'=1+1", "@SUM(A1)": "'@SUM(A1)", "-5": "'-5", "+6": "'+6"} {
		if got := plainCell(in); got != want {
			t.Errorf("plainCell(%q) = %q, want %q", in, got, want)
		}
	}
}

// A backup opens as a database with the same totals, and leaves no copy behind.
func TestBackup(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	store := newTestStore(t)
	importSample(t, store, "account")
	path := filepath.Join(t.TempDir(), "copy.db")
	if err := os.WriteFile(path, get(t, store, "/api/backup").Body.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(temp); len(left) != 0 {
		t.Errorf("%d files left in the temporary folder", len(left))
	}
	saved, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	want, got := ledgerOf(t, store, "2027-01-20", 1).months(), ledgerOf(t, saved, "2027-01-20", 1).months()
	if len(got) == 0 || len(got) != len(want) || got[0].Cents != want[0].Cents {
		t.Errorf("%d months in the backup, want %d", len(got), len(want))
	}
}

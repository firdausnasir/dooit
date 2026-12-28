package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// The owner's copies of their data: a spreadsheet of every transaction, and the
// database itself.

func attachment(w http.ResponseWriter, contentType, name string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
}

func (s *server) exportCSV(w http.ResponseWriter, r *http.Request) {
	l, err := s.ledger(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	attachment(w, "text/csv; charset=utf-8", "dooit-"+l.today.Format(dateFormat)+".csv")
	// Without this mark Excel does not read the file as UTF-8.
	io.WriteString(w, "\ufeff")
	l.writeCSV(w)
}

// writeCSV lists every transaction, newest first. Amount is as printed, with money in
// as a minus. Spent is what it adds to the month, so that column sums to the app's totals.
func (l *ledger) writeCSV(w io.Writer) error {
	out := csv.NewWriter(w)
	out.Write([]string{"Date", "Month", "Bank", "Card", "Number", "Description", "Category", "Amount", "Spent", "Currency"})
	for _, t := range l.txns {
		card, _ := l.account(t.AccountID)
		amount, spent, category := t.Cents, effect(t), t.Category
		if t.Direction != moneyOut {
			amount = -amount
		}
		if spent == 0 {
			category = leftOut[t.Kind]
		}
		out.Write([]string{t.Date.Format(dateFormat), ref(monthOf(t.Date, l.cycleDay)), plainCell(card.BankLabel()), plainCell(card.Label()), card.Last4,
			plainCell(t.Description), category, decimal(amount), decimal(spent), currency})
	}
	out.Flush()
	return out.Error()
}

// plainCell keeps a spreadsheet from running a text as a formula.
func plainCell(text string) string {
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
		return "'" + text
	}
	return text
}

// backup sends a complete copy of the database. Saved passwords stay sealed in it,
// because their key is in another file.
func (s *server) backup(w http.ResponseWriter, r *http.Request) {
	dir, err := os.MkdirTemp("", "backup")
	if err != nil {
		s.fail(w, err)
		return
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "dooit.db")
	if _, err := s.store.db.ExecContext(r.Context(), `VACUUM INTO ?`, path); err != nil {
		s.fail(w, err)
		return
	}
	file, err := os.Open(path)
	if err != nil {
		s.fail(w, err)
		return
	}
	defer file.Close()
	attachment(w, "application/vnd.sqlite3", "dooit-"+s.today().Format(dateFormat)+".db")
	io.Copy(w, file)
}

package ledger

import (
	"encoding/csv"
	"io"
	"strings"
	"time"

	"app/statement"
	"app/support/money"
)

// WriteCSV lists every transaction, newest first. Amount is as printed, with money in
// as a minus. Spent is what it adds to the month, so that column sums to the app's totals.
func (l *Ledger) WriteCSV(w io.Writer) error {
	// Without this mark Excel does not read the file as UTF-8.
	if _, err := io.WriteString(w, "\ufeff"); err != nil {
		return err
	}
	out := csv.NewWriter(w)
	out.Write([]string{"Date", "Month", "Bank", "Card", "Number", "Description", "Category", "Amount", "Spent", "Currency"})
	for _, t := range l.txns {
		card, _ := l.Account(t.AccountID)
		amount, spent, category := t.Cents, effect(t), t.Category
		if t.Direction != statement.MoneyOut {
			amount = -amount
		}
		if spent == 0 {
			category = leftOut[t.Kind]
		}
		out.Write([]string{t.Date.Format(time.DateOnly), ref(MonthOf(t.Date, l.cycleDay)), plainCell(card.BankLabel()), plainCell(card.Label()), card.Last4,
			plainCell(t.Description), category, money.Decimal(amount), money.Decimal(spent), money.Currency})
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

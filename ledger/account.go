package ledger

import (
	"cmp"
	"strings"
	"time"

	"app/statement"
)

type Account struct {
	ID    int64
	Bank  string
	Type  string
	Last4 string
	Name  string // empty shows the bank
	// BankName is the owner's name for the bank. Bank stays as printed, because the
	// next statement is matched by it.
	BankName string
	Closed   time.Time // zero while in use
	Asked    time.Time
}

// Label is the name shown for a card.
func (a Account) Label() string { return cmp.Or(a.Name, a.BankLabel()) }

// BankLabel is the name shown for its bank.
func (a Account) BankLabel() string { return cmp.Or(a.BankName, a.Bank) }

// Line tells which card it is: "UOB card 1111", or "Card 1111" when its name already
// says the bank.
func (a Account) Line() string {
	kind := "card "
	if a.Type == statement.Debit {
		kind = "account "
	}
	line := kind + cmp.Or(a.Last4, "without a number")
	if !strings.Contains(strings.ToLower(a.Label()), strings.ToLower(a.BankLabel())) {
		return a.BankLabel() + " " + line
	}
	return strings.ToUpper(line[:1]) + line[1:]
}

type Statement struct {
	ID         int64
	AccountID  int64 // the first card on the statement
	Bank       string
	Start, End time.Time
	Verified   bool
	Cards      []int64 // every card with a transaction on it, plus AccountID
	Rows       int     // transactions saved from it, set by the ledger
}

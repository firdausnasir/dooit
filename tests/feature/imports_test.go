package feature_test

import (
	"errors"
	"net/http"
	"testing"

	"app/imports"
	"app/statement"
	"app/tests"
)

// Statement dates do not line up with the cycle, and paying the card or moving money
// between accounts must not be counted on top of the purchases.
func TestMonthTotals(t *testing.T) {
	for _, order := range [][]string{{"card", "account", "columns"}, {"columns", "account", "card"}} {
		client := at(t, "2027-02-20")
		setCycle(t, client, 25)
		for _, name := range order {
			save(t, client, name, parse(t, client, name))
		}
		// Card 25.50 + 88.40 + 399.00, account 45.90 + 18.00, columns 60 + 100 + 1.
		// The 300.00 transfer and 1,000.00 card payment are left out.
		expectTotal(t, client, "2026-12-01", "737.80")
		expectTotal(t, client, "2027-01-01", "627.50") // 12.50 + 700.00 less an 85.00 refund
		for _, m := range state(t, client).Months {
			if m.Ref == "2026-12" && m.Status != "missing" {
				t.Errorf("nothing covers 25 to 30 Nov but the month is %q", m.Status)
			}
		}
	}
}

func TestCardsAreSavedAndGrouped(t *testing.T) {
	client := at(t, "2027-02-20")
	setCycle(t, client, 25)
	first := save(t, client, "a", parse(t, client, "two_cards"))
	if len(first.Cards) != 2 || !first.Cards[0].New || !first.Cards[1].New {
		t.Errorf("cards = %+v", first.Cards)
	}
	if by := expectTotal(t, client, "2026-12-01", "160.00"); by["1111"] != "60.00" || by["2222"] != "100.00" {
		t.Errorf("by card = %v", by)
	}
	expectTotal(t, client, "2026-11-24", "40.00")

	// The same file again replaces the first result and adds no card.
	again := save(t, client, "a", parse(t, client, "two_cards"))
	if !again.Replaced || again.Cards[0].New || again.Cards[1].New {
		t.Errorf("again = %+v", again)
	}
	expectTotal(t, client, "2026-12-01", "160.00")
}

// Cards wrongly saved as one are split when the same file is read again.
func TestReimportSplitsCards(t *testing.T) {
	client := at(t, "2027-02-20")
	setCycle(t, client, 25)
	merged := parse(t, client, "two_cards")
	for i := range merged.Rows {
		merged.Rows[i].Last4 = ""
	}
	save(t, client, "a", merged)
	save(t, client, "a", parse(t, client, "two_cards"))
	if by := expectTotal(t, client, "2026-12-01", "160.00"); len(by) != 2 {
		t.Errorf("%d cards", len(by))
	}
}

func TestImportIsIdempotent(t *testing.T) {
	client := at(t, "2027-02-20")
	setCycle(t, client, 25)
	save(t, client, "card", parse(t, client, "card"))
	save(t, client, "card", parse(t, client, "card"))
	other := []byte("same statement, different bytes")
	if _, err := imports.Save(client.Context(), tests.Services(client).Ledger, "again.pdf", other, parse(t, client, "card")); !errors.Is(err, imports.ErrAlreadyImported) {
		t.Errorf("err = %v", err)
	}
	expectTotal(t, client, "2026-12-20", "512.90")
	client.AssertDatabaseCount("statements", 1)
}

func TestRepeatedPurchases(t *testing.T) {
	client := at(t, "2027-02-20")
	setCycle(t, client, 25)
	parking := bought(t, "2026-12-14", "PARKING", 200)
	add(t, client, "0001", "2026-11-15", "2026-12-14", parking, parking)
	expectTotal(t, client, "2026-12-14", "4.00")
	// The next statement posts a third purchase made on the closing day.
	add(t, client, "0001", "2026-12-15", "2026-12-31", parking)
	expectTotal(t, client, "2026-12-14", "6.00")
	// An overlapping statement repeats two of them.
	add(t, client, "0001", "2026-12-01", "2026-12-20", parking, parking, bought(t, "2026-12-02", "NEW", 100))
	expectTotal(t, client, "2026-12-14", "7.00")
}

func TestDeleteStatement(t *testing.T) {
	client := at(t, "2027-02-20")
	save(t, client, "a", parse(t, client, "two_cards"))
	id := state(t, client).Cards[0].Statements[0].ID
	if err := tests.Services(client).Imports.Delete(client.Context(), id); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseEmpty("statements").AssertDatabaseEmpty("transactions").AssertDatabaseEmpty("accounts")
}

// A newer statement puts a card back in use.
func TestNewStatementReopensCard(t *testing.T) {
	client := at(t, "2026-08-25")
	id := add(t, client, "4417", "2026-04-13", "2026-05-12", bought(t, "2026-04-26", "SHOP A", 100)).Cards[0].ID
	saved(t, client, http.MethodPatch, "/cards/1", fields{"inUse": false})
	client.AssertDatabaseHas("accounts", map[string]any{"id": id, "closed_on": "2026-05-12"})
	add(t, client, "4417", "2026-05-13", "2026-06-12", bought(t, "2026-06-01", "SHOP A", 100))
	if c := state(t, client).Cards[0]; !c.InUse {
		t.Error("the card is still marked as not in use")
	}
}

// Every value the database checks must be refused, not skipped.
func TestBadRowIsAnError(t *testing.T) {
	client := at(t, "2027-02-20")
	bad := &statement.Statement{Bank: "X", Type: statement.Credit, Last4: "0001", Start: tests.On(t, "2026-12-01"), End: tests.On(t, "2026-12-31"),
		Rows: []statement.Row{{Date: tests.On(t, "2026-12-02"), Description: "SHOP", Cents: 100, Direction: "sideways"}}}
	if _, err := imports.Save(client.Context(), tests.Services(client).Ledger, "a.pdf", []byte("a"), bad); err == nil || errors.Is(err, imports.ErrAlreadyImported) {
		t.Errorf("err = %v", err)
	}
	client.AssertDatabaseEmpty("statements").AssertDatabaseEmpty("accounts")
}

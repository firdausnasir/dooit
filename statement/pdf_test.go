package statement_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"app/statement"
	"app/support/money"
	"app/tests"
	"app/tests/samples"
)

func parseSample(t testing.TB, name string) *statement.Statement {
	t.Helper()
	ctx := tests.New(t).Context()
	text, _, err := statement.ReadPDF(ctx, samples.PDF(samples.Text(name)), nil)
	if err != nil {
		t.Fatal(err)
	}
	st, err := statement.Parse(text, "")
	if err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	return st
}

func describe(st *statement.Statement) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s|%s|%s|%s|%t\n", st.Bank, st.Type, st.Last4, st.Start.Format(time.DateOnly), st.End.Format(time.DateOnly), st.Verified)
	for _, r := range st.Rows {
		fmt.Fprintf(&b, "%s|%s|%s|%s\n", r.Date.Format(time.DateOnly), r.Direction, money.Decimal(r.Cents), r.Description)
	}
	return b.String()
}

func TestParseLayouts(t *testing.T) {
	want := map[string]string{
		"card": `Maybank|credit|1234|2026-12-15|2027-01-14|true
2026-12-16|debit|25.50|GRAB*RIDE KUALA LUMPUR MY
2026-12-19|debit|88.40|ANTHROPIC SAN FRANCISCO US USD 20.00
2026-12-21|debit|399.00|NEW BALANCE MID VALLEY KL
2026-12-28|credit|1000.00|PAYMENT RECEIVED - THANK YOU
2026-12-31|debit|12.50|7-ELEVEN 1021 PJ
2027-01-03|debit|700.00|SHOPEE MALAYSIA
2027-01-07|credit|85.00|SHOPEE MALAYSIA REFUND
`,
		"account": `CIMB|debit|5678|2026-12-01|2026-12-31|true
2026-12-01|credit|5000.00|SALARY ACME SDN BHD
2026-12-03|debit|45.90|DEBIT CARD PAYMENT VILLAGE GROCER BANGSAR
2026-12-10|debit|300.00|DUITNOW TRANSFER MY OTHER ACCOUNT
2026-12-15|debit|18.00|DUITNOW QR NASI KANDAR PELITA *6789
2026-12-27|debit|1000.00|JOMPAY 5678
`,
		"columns": `Public Bank|debit|6789|2026-12-01|2026-12-31|true
2026-12-10|credit|300.00|DUITNOW TRSF CR
2026-12-10|debit|60.00|MYDEBIT SHELL
2026-12-20|debit|100.00|ATM WITHDRAWAL
2026-12-20|debit|1.00|SERVICE FEE
`,
		"newest_first": `GXBank|debit|2345|2026-12-01|2026-12-31|true
2026-12-02|credit|500.00|Top up from bank
2026-12-05|debit|50.00|Zus Coffee
2026-12-12|debit|30.00|Zus Coffee
2026-12-30|credit|0.50|Interest earned
`,
	}
	for name, expected := range want {
		t.Run(name, func(t *testing.T) {
			if got := describe(parseSample(t, name)); got != expected {
				t.Errorf("got:\n%s\nwant:\n%s", got, expected)
			}
		})
	}
}

// One PDF, two cards, with the first card's number repeated on top of page two.
func TestSeveralCardsInOneStatement(t *testing.T) {
	st := parseSample(t, "two_cards")
	var got []string
	for _, r := range st.Rows {
		got = append(got, r.Last4+" "+money.Decimal(r.Cents)+" "+r.Description)
	}
	want := []string{"1111 40.00 ZUS COFFEE", "1111 100.00 PAYMENT RECEIVED - THANK YOU", "1111 60.00 SHELL", "2222 75.00 AEON MID VALLEY", "2222 25.00 WATSONS"}
	if strings.Join(got, "|") != strings.Join(want, "|") || !st.Verified {
		t.Errorf("verified %t, got %q", st.Verified, got)
	}
}

// Numbers between stars, names that wrap in a narrow column, and totals in a
// table whose heading takes several lines.
func TestCardsBetweenStars(t *testing.T) {
	st := parseSample(t, "starred_cards")
	var got []string
	for _, r := range st.Rows {
		got = append(got, r.Last4+" "+money.Decimal(r.Cents)+" "+r.Description)
	}
	want := []string{"1111 200.00 PAYMENT RECD WITH THANKS", "1111 5.00 CASH REBATE", "1111 60.00 CONTOH CAFE KUALA LUMPUR MY", "1111 21.00 CONTOH APP SINGAPORE SG",
		"4444 100.00 PAYMENT RECD WITH THANKS", "4444 150.00 CONTOH SOFA 07/12", "4444 40.00 CONTOH BOOKS KUALA LUMPUR MY"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q", got)
	}
	if !st.Verified {
		t.Error("the totals were not checked")
	}
	if st.Names["1111"] != "One Platinum Visa" || st.Names["4444"] != "Preferred Mastercard" {
		t.Errorf("names %q", st.Names)
	}
}

func TestExtractText(t *testing.T) {
	ctx := tests.New(t).Context()
	locked := samples.Locked()
	if _, _, err := statement.ReadPDF(ctx, locked, []string{"wrong"}); err != statement.ErrLocked {
		t.Errorf("wrong password: %v", err)
	}
	if text, opened, err := statement.ReadPDF(ctx, locked, []string{"wrong", "secret"}); err != nil || opened != "secret" || !strings.Contains(text, "CIMB BANK") {
		t.Errorf("right password: %v", err)
	}
	if _, _, err := statement.ReadPDF(ctx, samples.PDF(""), nil); err != statement.ErrScanned {
		t.Errorf("empty PDF: %v", err)
	}
	if _, _, err := statement.ReadPDF(ctx, []byte("hello"), nil); err != statement.ErrNotPDF {
		t.Errorf("not a PDF: %v", err)
	}
}

// TestWriteSamples writes the sample PDFs to a folder for trying the app by hand.
func TestWriteSamples(t *testing.T) {
	dir := os.Getenv("DOOIT_WRITE_SAMPLES")
	if dir == "" {
		t.Skip("set DOOIT_WRITE_SAMPLES to a folder")
	}
	for _, name := range []string{"card", "two_cards", "account", "columns", "newest_first"} {
		if err := os.WriteFile(dir+"/"+name+".pdf", samples.PDF(samples.Text(name)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

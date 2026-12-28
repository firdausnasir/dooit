package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func sample(t testing.TB, name string) string {
	t.Helper()
	text, err := os.ReadFile("testdata/" + name + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// makePDF lays text out in a fixed-width font, so tests go through a real PDF.
// A form feed starts a new page.
func makePDF(text string) []byte {
	escape := strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`)
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "", "<< /Type /Font /Subtype /Type1 /BaseFont /Courier >>"}
	var kids []string
	for _, page := range strings.Split(text, "\f") {
		var content strings.Builder
		content.WriteString("BT /F1 8 Tf 10 TL 20 800 Td\n")
		for _, line := range strings.Split(page, "\n") {
			fmt.Fprintf(&content, "(%s) Tj T*\n", escape.Replace(line))
		}
		content.WriteString("ET")
		number := len(objects) + 1
		kids = append(kids, fmt.Sprintf("%d 0 R", number))
		objects = append(objects,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", number+1),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", content.Len(), content.String()))
	}
	objects[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(kids))
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	var offsets []int
	for i, body := range objects {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer << /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return out.Bytes()
}

func parseSample(t testing.TB, name string) *Statement {
	t.Helper()
	text, _, err := extractText(t.Context(), makePDF(sample(t, name)), nil)
	if err != nil {
		t.Fatal(err)
	}
	st, err := parseStatement(text, "")
	if err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	return st
}

func describe(st *Statement) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s|%s|%s|%s|%t\n", st.Bank, st.Type, st.Last4, st.Start.Format(dateFormat), st.End.Format(dateFormat), st.Verified)
	for _, r := range st.Rows {
		fmt.Fprintf(&b, "%s|%s|%s|%s\n", r.Date.Format(dateFormat), r.Direction, decimal(r.Cents), r.Description)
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

// A misread amount must never be reported as verified.
func TestTamperedStatementIsNotVerified(t *testing.T) {
	for name, change := range map[string][2]string{
		"card":         {"399.00", "398.00"},
		"account":      {"18.00-", "19.00-"},
		"columns":      {" 60.00", " 61.00"},
		"newest_first": {" 50.00", " 51.00"},
	} {
		st, err := parseStatement(strings.Replace(sample(t, name), change[0], change[1], 1), "")
		if err != nil {
			t.Fatal(err)
		}
		if st.Verified {
			t.Errorf("%s: verified after changing an amount", name)
		}
	}
}

// One PDF, two cards, with the first card's number repeated on top of page two.
func TestSeveralCardsInOneStatement(t *testing.T) {
	st := parseSample(t, "two_cards")
	var got []string
	for _, r := range st.Rows {
		got = append(got, r.Last4+" "+decimal(r.Cents)+" "+r.Description)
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
		got = append(got, r.Last4+" "+decimal(r.Cents)+" "+r.Description)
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

func TestCardLast4(t *testing.T) {
	for line, want := range map[string]string{
		"VISA GOLD 4111 1111 1111 1111": "1111",
		"VISA GOLD 4111 1111 1111 1112": "", // fails the checksum
		"**** **** **** 9876":           "9876",
		"5400-12XX-XXXX-4321 JOHN":      "4321",
		"**4111-1111-1111-1111** NAME":  "1111",
		"**4111-1111-1111-1112** NAME":  "",
		"3782 822463 10005":             "0005",
		"Card ending in 5566":           "5566",
		"Tel 03-1234 5678":              "",
	} {
		if got := cardLast4(line); got != want {
			t.Errorf("%q: got %q, want %q", line, got, want)
		}
	}
}

func TestMaskText(t *testing.T) {
	in := "Account 7012345678\n01-12-2026 02-12-2026 SHOP 601234567890 12.30\n03/12 SAMPLE CAFE 1234567 12.30"
	want := "Account XXXXXX5678\n01-12-2026 02-12-2026 SHOP XXXXXXXX7890 12.30\n03/12 SAMPLE CAFE 1234567 12.30"
	if got := maskText(in); got != want {
		t.Errorf("got %q", got)
	}
}

func TestLeadingDates(t *testing.T) {
	end := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	for line, want := range map[string]string{
		"14/12 7-11 MART 5.00":          "2026-12-14/7-11 MART 5.00",
		"14 DEC 15 DEC SHOP 5.00":       "2026-12-14,2026-12-15/SHOP 5.00",
		"14 DEC 26   SHOP 5.00":         "2026-12-14/SHOP 5.00",
		"14 DEC 24 HOUR GYM 5.00":       "2026-12-14/24 HOUR GYM 5.00",
		"14DEC SHOP 5.00":               "2026-12-14/SHOP 5.00",
		"03 OGOS 2026 KEDAI 5.00":       "2026-08-03/KEDAI 5.00",
		"2026-12-01 SHOP 5.00":          "2026-12-01/SHOP 5.00",
		"01-Dec-26 02-Dec-26 SHOP 5.00": "2026-12-01,2026-12-02/SHOP 5.00",
		"31/02 NOT A DATE 5.00":         "/31/02 NOT A DATE 5.00",
		"MARKET 14/12 5.00":             "/MARKET 14/12 5.00",
	} {
		dates, rest := leadingDates(line)
		var got []string
		for _, d := range dates {
			got = append(got, d.resolve(end).Format(dateFormat))
		}
		if s := strings.Join(got, ",") + "/" + strings.TrimSpace(line[rest:]); s != want {
			t.Errorf("%q: got %s, want %s", line, s, want)
		}
	}
}

func TestAmounts(t *testing.T) {
	for line, want := range map[string]string{
		"SHOP 1,234.50":      "1234.50",
		"SHOP 1234.50CR":     "1234.50+",
		"SHOP 85.00      CR": "85.00+",
		"SHOP 12.00 DR":      "12.00-",
		"SHOP (12.00)":       "12.00-",
		"SHOP -12.00":        "12.00-",
		"SHOP RM12.00":       "12.00",
		"SHOP .50":           "0.50",
		"RATE 8.00%":         "",
		"IP 10.20.30":        "",
		"SHOP 5.00 IN TOTAL": "",
		"SHOP 5.00 1,000.00": "5.00 1000.00",
	} {
		var got []string
		for _, a := range trailingAmounts(line) {
			got = append(got, decimal(a.cents)+a.mark)
		}
		if s := strings.Join(got, " "); s != want {
			t.Errorf("%q: got %q, want %q", line, s, want)
		}
	}
}

func TestMoney(t *testing.T) {
	for text, cents := range map[string]int64{"0.05": 5, "1,234,567.89": 123456789, "-3.10": -310} {
		if got, err := parseCents(text); err != nil || got != cents {
			t.Errorf("parseCents(%q) = %d, %v", text, got, err)
		}
		if got := displayMoney(cents); got != text {
			t.Errorf("displayMoney(%d) = %q", cents, got)
		}
	}
	for _, bad := range []string{"", "1", "1.5", "1.234", "a.00", "12345678901234.00"} {
		if _, err := parseCents(bad); err == nil {
			t.Errorf("parseCents(%q) should fail", bad)
		}
	}
}

func TestCycleStart(t *testing.T) {
	for end, want := range map[string]string{"2026-12-14": "2026-11-15", "2026-12-31": "2026-12-01", "2026-02-28": "2026-02-01", "2026-03-30": "2026-03-01", "2027-01-05": "2026-12-06"} {
		d, _ := time.Parse(dateFormat, end)
		if got := cycleStart(d).Format(dateFormat); got != want {
			t.Errorf("cycleStart(%s) = %s, want %s", end, got, want)
		}
	}
}

func TestExtractText(t *testing.T) {
	locked := lockedSample(t)
	if _, _, err := extractText(t.Context(), locked, []string{"wrong"}); err != errLocked {
		t.Errorf("wrong password: %v", err)
	}
	if text, opened, err := extractText(t.Context(), locked, []string{"wrong", "secret"}); err != nil || opened != "secret" || !strings.Contains(text, "CIMB BANK") {
		t.Errorf("right password: %v", err)
	}
	if _, _, err := extractText(t.Context(), makePDF(""), nil); err != errScanned {
		t.Errorf("empty PDF: %v", err)
	}
	if _, _, err := extractText(t.Context(), []byte("hello"), nil); err != errNotPDF {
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
		if err := os.WriteFile(dir+"/"+name+".pdf", makePDF(sample(t, name)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

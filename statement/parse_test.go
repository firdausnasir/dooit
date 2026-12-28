package statement

import (
	"strings"
	"testing"
	"time"

	"app/support/money"
	"app/tests/samples"
)

// A misread amount must never be reported as verified.
func TestTamperedStatementIsNotVerified(t *testing.T) {
	for name, change := range map[string][2]string{
		"card":         {"399.00", "398.00"},
		"account":      {"18.00-", "19.00-"},
		"columns":      {" 60.00", " 61.00"},
		"newest_first": {" 50.00", " 51.00"},
	} {
		st, err := Parse(strings.Replace(samples.Text(name), change[0], change[1], 1), "")
		if err != nil {
			t.Fatal(err)
		}
		if st.Verified {
			t.Errorf("%s: verified after changing an amount", name)
		}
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
	if got := Mask(in); got != want {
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
			got = append(got, d.resolve(end).Format(time.DateOnly))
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
			got = append(got, money.Decimal(a.cents)+a.mark)
		}
		if s := strings.Join(got, " "); s != want {
			t.Errorf("%q: got %q, want %q", line, s, want)
		}
	}
}

func TestCycleStart(t *testing.T) {
	for end, want := range map[string]string{"2026-12-14": "2026-11-15", "2026-12-31": "2026-12-01", "2026-02-28": "2026-02-01", "2026-03-30": "2026-03-01", "2027-01-05": "2026-12-06"} {
		d, _ := time.Parse(time.DateOnly, end)
		if got := cycleStart(d).Format(time.DateOnly); got != want {
			t.Errorf("cycleStart(%s) = %s, want %s", end, got, want)
		}
	}
}

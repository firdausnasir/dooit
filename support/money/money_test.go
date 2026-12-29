package money

import "testing"

func TestDisplay(t *testing.T) {
	for cents, text := range map[int64]string{0: "0.00", 5: "0.05", 145000: "1,450.00", 123456789: "1,234,567.89", -310: "-3.10"} {
		if got := Display(cents); got != text {
			t.Errorf("Display(%d) = %q, want %q", cents, got, text)
		}
	}
}

// resources/js/lib/cents.ts follows the same table.
func TestParseTyped(t *testing.T) {
	for text, cents := range map[string]int64{
		"12": 1200, "12.5": 1250, "12.50": 1250, ".50": 50, " 1,250.50 ": 125050, "1250.50": 125050, "0": 0, "0.00": 0,
		"99,999,999.99": Max, "1,234,567": 123456700, "0012": 1200, "12.": 1200,
	} {
		if got, err := ParseTyped(text); err != nil || got != cents {
			t.Errorf("ParseTyped(%q) = %d, %v, want %d", text, got, err, cents)
		}
	}
	for text, reason := range map[string]string{
		"100000000":               "99,999,999.99 at most.",
		"99999999999999999999999": "99,999,999.99 at most.",
		"12.345":                  "Two decimals at most, like 12.35.",
		"-5":                      "An amount cannot have a minus.",
		"\u22125":                 "An amount cannot have a minus.",
		"12a":                     "Only numbers, like 12.35.",
		"1e3":                     "Only numbers, like 12.35.",
		".":                       "Only numbers, like 12.35.",
		"1.2.3":                   "Only numbers, like 12.35.",
		"":                        "Only numbers, like 12.35.",
		"1 000":                   "Only numbers, like 12.35.",
		"\u0661\u0662":            "Only numbers, like 12.35.",
		"12,5":                    "Use a dot for the cents, like 12.35.",
		"1,25":                    "Use a dot for the cents, like 12.35.",
		"12,34.00":                "Use a dot for the cents, like 12.35.",
		"1234,567":                "Use a dot for the cents, like 12.35.",
		",500":                    "Use a dot for the cents, like 12.35.",
		"1.50,000":                "Use a dot for the cents, like 12.35.",
	} {
		if got, err := ParseTyped(text); err == nil || err.Error() != reason {
			t.Errorf("ParseTyped(%q) = %d, %v, want %q", text, got, err, reason)
		}
	}
}

package main

import (
	"fmt"
	"strings"
)

// Amounts are stored as exact decimal text ("1234.50") plus a currency code.
// Arithmetic happens in integer cents parsed from that text, never in floats.

func parseCents(s string) (int64, error) {
	clean := strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	negative := strings.HasPrefix(clean, "-")
	clean = strings.TrimPrefix(clean, "-")
	whole, frac, ok := strings.Cut(clean, ".")
	if !ok || len(frac) != 2 || len(whole) > 13 {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	var cents int64
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid amount %q", s)
		}
		cents = cents*10 + int64(r-'0')
	}
	if negative {
		cents = -cents
	}
	return cents, nil
}

func decimal(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

// displayMoney formats cents with thousands separators: 123456 -> "1,234.56".
func displayMoney(cents int64) string {
	text := decimal(cents)
	sign := ""
	if text[0] == '-' {
		sign, text = "-", text[1:]
	}
	whole, frac, _ := strings.Cut(text, ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	return sign + whole + "." + frac
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

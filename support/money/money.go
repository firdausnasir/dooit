// Package money does exact arithmetic on amounts. They are integer cents next to a
// currency code, read from the text that was typed, and never a float.
package money

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Currency is the code of every amount in the app.
const Currency = "MYR"

// Max is the largest amount that can be typed.
const Max int64 = 99_999_999_99

// What the owner reads next to an amount that is refused.
var (
	errLarge    = errors.New("99,999,999.99 at most.")
	errDecimals = errors.New("Two decimals at most, like 12.35.")
	errMinus    = errors.New("An amount cannot have a minus.")
	errNumber   = errors.New("Only numbers, like 12.35.")
	errComma    = errors.New("Use a dot for the cents, like 12.35.")
)

// ParseTyped reads an amount as a person types it, such as "1,250.5", as cents. A
// comma only counts in front of three digits, so "12,5" is refused and never 125.
func ParseTyped(text string) (int64, error) {
	text = strings.TrimSpace(text)
	if strings.ContainsAny(text, "-\u2212") {
		return 0, errMinus
	}
	if strings.Trim(text, "0123456789.,") != "" || strings.Count(text, ".") > 1 || !strings.ContainsAny(text, "0123456789") {
		return 0, errNumber
	}
	whole, decimals, _ := strings.Cut(text, ".")
	if strings.Contains(decimals, ",") || !grouped(whole) {
		return 0, errComma
	}
	if len(decimals) > 2 {
		return 0, errDecimals
	}
	digits := strings.TrimLeft(strings.ReplaceAll(whole, ",", ""), "0")
	if len(digits) > 8 {
		return 0, errLarge
	}
	return strconv.ParseInt("0"+digits+(decimals + "00")[:2], 10, 64)
}

// grouped tells whether every comma stands in front of three digits.
func grouped(whole string) bool {
	groups := strings.Split(whole, ",")
	if len(groups) == 1 {
		return true
	}
	if len(groups[0]) < 1 || len(groups[0]) > 3 {
		return false
	}
	for _, group := range groups[1:] {
		if len(group) != 3 {
			return false
		}
	}
	return true
}

// Display writes cents with thousands separators: 123456 -> "1,234.56".
func Display(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	whole := strconv.FormatInt(cents/100, 10)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	return fmt.Sprintf("%s%s.%02d", sign, whole, cents%100)
}

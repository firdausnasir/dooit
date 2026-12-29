package models

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// CleanName is a name as it is saved, or the reason why it cannot be one. Bills and
// pools follow the same rule.
func CleanName(text string) (string, error) {
	name := strings.Join(strings.Fields(text), " ")
	switch {
	case name == "":
		return "", errors.New("Give it a name.")
	case utf8.RuneCountInString(name) > 60:
		return "", errors.New("60 letters at most.")
	}
	return name, nil
}

// IsFormKey tells whether a text can be the key that the browser makes for a new form.
func IsFormKey(text string) bool {
	return len(text) >= 16 && len(text) <= 40 && strings.Trim(text, "0123456789abcdefABCDEF-") == ""
}

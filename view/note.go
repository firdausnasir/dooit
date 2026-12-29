package view

import (
	"net/url"
	"regexp"
	"strings"
)

func note(text *string) *Note {
	if text == nil {
		return nil
	}
	n := &Note{Text: *text}
	if address := link(*text); address != "" {
		n.Link = &address
	}
	return n
}

// host is a name with a dot in it that ends in letters, and maybe a port.
var host = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}(:[0-9]{1,5})?$`)

// link is the address that a note opens, or nothing when it is only text. The whole
// note has to be one web address. Any other kind of address, "javascript:" above all,
// stays text.
func link(text string) string {
	if text == "" || strings.ContainsFunc(text, func(r rune) bool { return r <= ' ' || r == 0x7f || r == '\\' }) {
		return ""
	}
	address := text
	if before, _, _ := strings.Cut(text, "/"); host.MatchString(before) {
		address = "https://" + text
	}
	u, err := url.Parse(address)
	if err != nil || !opens(u) {
		return ""
	}
	return u.String()
}

func opens(u *url.URL) bool {
	return (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil
}

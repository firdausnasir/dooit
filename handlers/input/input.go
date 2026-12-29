// Package input reads what the interface sends.
package input

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/support/money"
	"app/support/reason"
)

// Unreadable is for a request that the interface would not send.
var Unreadable = reason.Problem("The request could not be read")

// Read decodes the body. A field that is not expected is an error, so a mistake in
// the interface does not go unnoticed.
func Read[T any](r *web.Request) (T, error) {
	var v T
	body, err := io.ReadAll(r.Body)
	if err == nil {
		err = json.Unmarshal(body, &v, json.RejectUnknownMembers(true))
	}
	if err != nil {
		return v, Unreadable
	}
	return v, nil
}

// ID reads an id from the address. Anything that cannot be one is a 404.
func ID(r *web.Request, name string) (int64, error) {
	id, err := r.PathInt(name)
	if err != nil || id < 1 {
		return 0, &web.Error{Status: http.StatusNotFound}
	}
	return id, nil
}

// Day reads a date from the address.
func Day(r *web.Request, name string) (date.Date, error) {
	day, err := date.Parse(r.PathValue(name))
	if err != nil {
		return day, &web.Error{Status: http.StatusNotFound}
	}
	return day, nil
}

// Amount reads an amount that has to be there. empty is what the owner reads when it
// is not.
func Amount(field, text, empty string) (int64, error) {
	if strings.TrimSpace(text) == "" {
		return 0, reason.Field(field, empty)
	}
	cents, err := money.ParseTyped(text)
	if err != nil {
		return 0, reason.Field(field, err.Error())
	}
	return cents, nil
}

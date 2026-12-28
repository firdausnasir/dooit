// Package input reads what the interface sends.
package input

import (
	"encoding/json/v2"
	"io"
	"net/http"

	"go.laravel.com/web"
)

// Read decodes the body. A field that is not expected is an error, so a mistake in
// the interface does not go unnoticed.
func Read[T any](r *web.Request) (T, error) {
	var v T
	body, err := io.ReadAll(r.Body)
	if err == nil {
		err = json.Unmarshal(body, &v, json.RejectUnknownMembers(true))
	}
	if err != nil {
		return v, Problem("The request could not be read")
	}
	return v, nil
}

// Problem is an error whose text is meant for the owner.
func Problem(text string) error { return &web.Error{Status: http.StatusBadRequest, Message: text} }

// Package reason makes the errors whose text is meant for the owner. A text never
// repeats what was typed.
package reason

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Field is a reason that stands next to a field.
func Field(field, text string) error {
	return All(validation.Errors{{Field: field, Messages: []string{text}}})
}

// Problem is a reason that belongs to no field.
func Problem(text string) error { return Field("problem", text) }

// All is every reason of a form, or nil when there is none.
func All(fields validation.Errors) error {
	if len(fields) == 0 {
		return nil
	}
	return &web.InputError{Fields: fields}
}

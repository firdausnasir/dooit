package models

import "go.laravel.com/model"

// Password opens the PDFs of a bank. See the vault package.
type Password struct {
	model.Model

	ID        int64
	Bank      string // empty until it first opens a file
	Sealed    []byte
	CreatedAt string // RFC 3339, which every version of the app can read
}

package models

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
)

// Statement is one PDF that was read.
type Statement struct {
	model.Model

	ID          int64
	AccountID   int64 // the first card on it
	Filename    string
	SHA256      string `db:"sha256"`
	PeriodStart date.Date
	PeriodEnd   date.Date
	Verified    bool
	CreatedAt   string // RFC 3339, which every version of the app can read
}

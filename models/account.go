// Package models holds the rows of the database.
package models

import "go.laravel.com/model"

// Account is a card or a bank account.
type Account struct {
	model.Model

	ID    int64
	Bank  string // as printed, because the next statement is matched by it
	Type  string
	Last4 string `db:"last4"`
	Name  string // starts as the name on the statement. Empty shows the bank

	// Both are days as text, or empty. See the migration.
	ClosedOn string
	AskedTo  string
}

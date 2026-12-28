package models

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
)

// Transaction is one line of a statement.
type Transaction struct {
	model.Model

	ID          int64
	StatementID int64
	AccountID   int64
	TxDate      date.Date
	Description string
	Amount      string // exact decimal text, never a float
	Currency    string
	Direction   string
	Seq         int64 // counts equal purchases on one day
}

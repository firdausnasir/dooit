package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// Pool is money put aside for something. Its balance is the sum of its entries.
type Pool struct {
	model.Model

	ID        int64
	FormKey   string
	Name      string
	GoalCents *int64
	Currency  string
	ByOn      *date.Date
	ClosedOn  *date.Date
	Version   int // one more with every change
	CreatedOn date.Date
	CreatedAt time.Time
	UpdatedAt time.Time
}

type EntryKind string

const (
	PutIn      EntryKind = "put_in"
	Correction EntryKind = "correction"
)

// PoolEntry changes the balance of a pool. One that is removed or replaced stays,
// with the moment and the version it went.
type PoolEntry struct {
	model.Model

	ID          int64
	PoolID      int64
	Kind        EntryKind
	Cents       int64 // a correction can be below zero
	Currency    string
	Opening     bool // the balance typed when the pool was made
	OnDay       date.Date
	MadeAt      time.Time // an edit keeps it
	MadeVersion int
	WrittenAt   time.Time
	GoneAt      *time.Time
	GoneVersion *int
}

// PoolSkip says that a pool gets nothing more in the cycle that holds its day.
type PoolSkip struct {
	model.Model

	ID          int64
	PoolID      int64
	OnDay       date.Date
	MadeAt      time.Time
	MadeVersion int
	GoneAt      *time.Time
	GoneVersion *int
}

// PoolPlan is the goal and the date of a pool from a moment on.
type PoolPlan struct {
	model.Model

	ID        int64
	PoolID    int64
	GoalCents *int64
	ByOn      *date.Date
	Closed    bool
	Since     time.Time
}

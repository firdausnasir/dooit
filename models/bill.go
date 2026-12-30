// Package models holds the rows of the database.
package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// Pays is how a bill gets paid.
type Pays string

const (
	ByTick Pays = "tick" // the owner ticks it
	Itself Pays = "auto" // it is assumed paid on its due date
)

type Unit string

const (
	Day   Unit = "day"
	Week  Unit = "week"
	Month Unit = "month" // a year is twelve of them
)

// Weekend is where a due date goes that falls on a Saturday or a Sunday.
type Weekend string

const (
	KeepWeekend   Weekend = "keep"
	BeforeWeekend Weekend = "before" // the Friday
	AfterWeekend  Weekend = "after"  // the Monday
)

// Bill is a bill or a subscription. Its due dates are worked out from StartsOn, see
// the bills package.
type Bill struct {
	model.Model

	ID           int64
	FormKey      string
	Name         string
	AmountCents  *int64 // nil varies
	Currency     string
	Subscription bool
	Pays         Pays
	RepeatUnit   Unit
	RepeatEvery  int
	RepeatOn     *string // set days of a month, see bills.ReadDays. nil is DueDay
	Weekend      Weekend
	StartsOn     date.Date // before a weekend moves it
	DueDay       int       // 31 stays 31 when a short month moved the date
	EndsOn       *date.Date
	Note         *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type DueStatus string

const (
	DuePaid    DueStatus = "paid"    // the owner ticked it
	DueAssumed DueStatus = "assumed" // it paid by itself
	DueUnpaid  DueStatus = "unpaid"  // it needs a tick, although its bill may pay by itself
)

// Due is a due date that something happened to. Every other due date has no row.
type Due struct {
	model.Model

	ID          int64
	BillID      int64
	DueOn       date.Date
	Status      DueStatus
	AmountCents *int64 // nil is not known
	Currency    string
	PaidOn      *date.Date
	TickedAt    *time.Time
	Batch       *string // the dates of one press share it
	ByItself    bool    // the bill paid this date by itself when it came
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

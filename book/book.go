// Package book is the way to what is saved. It works everything out once, and keeps it
// until something changes or a new day begins.
package book

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/bills"
	"app/cycle"
	"app/pools"
	"app/settings"
)

// Book keeps the last State until it is old.
type Book struct {
	// version moves with every write.
	version atomic.Int64

	mu     sync.Mutex
	latest *State
}

// State is everything that the screens show, as of one day. Requests share it, so
// nothing may change it after it is made.
type State struct {
	Today date.Date
	Day   int // of the month a cycle starts on
	Cycle cycle.Cycle
	Bills []bills.Bill
	Pools []pools.Pool

	version int64
}

// Write runs a change in a transaction. Every change to what the screens show goes
// through it, so that the next request works everything out again.
func (b *Book) Write(ctx context.Context, change func(ctx context.Context) error) error {
	defer b.version.Add(1)
	return db.Transaction(ctx, change)
}

// State is what the screens show now.
func (b *Book) State(ctx context.Context) (*State, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Read before the data: a write in between makes this copy old, never wrong.
	version, today := b.version.Load(), cycle.Today(ctx)
	if s := b.latest; s != nil && s.version == version && s.Today == today {
		return s, nil
	}
	s, err := read(ctx, today)
	if err != nil {
		return nil, err
	}
	s.version = version
	b.latest = s
	return s, nil
}

func read(ctx context.Context, today date.Date) (*State, error) {
	day, err := settings.StartDay(ctx)
	if err != nil {
		return nil, err
	}
	s := &State{Today: today, Day: day, Cycle: cycle.Of(day, today)}
	if s.Bills, err = bills.Read(ctx); err != nil {
		return nil, err
	}
	s.Pools, err = pools.Read(ctx)
	return s, err
}

// Stamp changes whenever a screen could look different: after a write, on a new day,
// and after a restart, which can bring other code.
func (b *Book) Stamp(ctx context.Context) (string, error) {
	s, err := b.State(ctx)
	if err != nil {
		return "", err
	}
	return started + "." + strconv.FormatInt(s.version, 10) + "." + s.Today.String(), nil
}

var started = strconv.FormatInt(time.Now().UnixNano(), 36)

package pools

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/money"
	"app/support/reason"
)

// ErrChanged means that the pool is not what it was when the screen was opened.
var ErrChanged = reason.Field("changed", "This pool has changed. Check the amount")

var (
	errClosed  = reason.Problem("This pool is closed. Reopen it first")
	errCovered = reason.Problem("A corrected balance covers this amount. Correct the balance again")
	errNotLast = reason.Problem("Only the last corrected balance can be removed")
	errOpening = reason.Problem("The first balance cannot be removed. Correct it instead")
)

// Seen is what the owner saw of a pool when a change was made. It travels to the
// browser and back as one text.
type Seen struct {
	Version int
	Cycle   date.Date // its first day
}

func (p Pool) Seen() Seen { return Seen{p.Version, p.Cycle.Start} }

func (s Seen) String() string { return strconv.Itoa(s.Version) + "." + s.Cycle.String() }

func ReadSeen(text string) (Seen, error) {
	version, start, _ := strings.Cut(text, ".")
	n, err := strconv.Atoi(version)
	day, bad := date.Parse(start)
	if err != nil || bad != nil {
		return Seen{}, reason.Problem("The request could not be read")
	}
	return Seen{n, day}, nil
}

// Change is a pool after a change, and the version that Undo takes back.
type Change struct {
	Pool    Pool
	Version int
}

// change writes to a pool that is still as the owner saw it. When it is not, the same
// change may be there already: a second tap, or the same one on another device. That
// is a success without a write. Anything else is refused.
func change(ctx context.Context, id int64, seen Seen, already func(p Pool, version int) bool, write func(p Pool, version int) error) (Change, error) {
	p, err := find(ctx, id)
	if err != nil {
		return Change{}, err
	}
	if p.Seen() != seen {
		if already(p, seen.Version+1) {
			return Change{p, seen.Version + 1}, nil
		}
		return Change{Pool: p}, ErrChanged
	}
	return p.next(ctx, write)
}

// next writes one change and raises the version with it.
func (p Pool) next(ctx context.Context, write func(p Pool, version int) error) (Change, error) {
	if p.ClosedOn != nil {
		return Change{Pool: p}, errClosed
	}
	version := p.Version + 1
	if err := write(p, version); err != nil {
		return Change{Pool: p}, err
	}
	if err := p.set(ctx, db.Values{}); err != nil {
		return Change{Pool: p}, err
	}
	after, err := find(ctx, p.ID)
	return Change{after, version}, err
}

// PutIn records an amount. With rest, the rest of this cycle is skipped in the same
// step: both are saved, or neither is.
func PutIn(ctx context.Context, id, cents int64, rest bool, seen Seen) (Change, error) {
	if cents <= 0 {
		p, err := find(ctx, id)
		if err == nil {
			err = errNothing(p)
		}
		return Change{Pool: p}, err
	}
	return change(ctx, id, seen, func(p Pool, version int) bool {
		e, ok := p.made(version)
		return ok && e.Kind == models.PutIn && e.Cents == cents && p.skippedAt(version) == rest
	}, func(p Pool, version int) error {
		if rest && cents >= p.Still {
			return reason.Field("amount", "This is all that is asked for this cycle.")
		}
		if err := p.write(ctx, models.PutIn, cents, version); err != nil || !rest {
			return err
		}
		return p.writeSkip(ctx, version)
	})
}

// errNothing points to the skip, when there is something to skip.
func errNothing(p Pool) error {
	if p.State == Put {
		return reason.Field("amount", "More than 0.00. For nothing, skip this cycle.")
	}
	return reason.Field("amount", "More than 0.00.")
}

// Skip says that nothing more goes into the pool in this cycle.
func Skip(ctx context.Context, id int64, seen Seen) (Change, error) {
	return change(ctx, id, seen, func(p Pool, version int) bool {
		_, amount := p.made(version)
		return !amount && p.skippedAt(version)
	}, func(p Pool, version int) error {
		if p.Still == 0 {
			return reason.Problem("Nothing is left to put in this cycle")
		}
		return p.writeSkip(ctx, version)
	})
}

// CorrectTo sets the balance. What it adds or takes does not count as put in.
func CorrectTo(ctx context.Context, id, balance int64, seen Seen) (Change, error) {
	return change(ctx, id, seen, func(p Pool, version int) bool {
		e, ok := p.made(version)
		return ok && e.Kind == models.Correction && p.balanceAt(version) == balance
	}, func(p Pool, version int) error {
		return p.write(ctx, models.Correction, balance-p.Balance, version)
	})
}

// ChangeAmount replaces an amount. The new one belongs to the day of the old one.
func ChangeAmount(ctx context.Context, id, entry, cents int64, seen Seen) (Change, error) {
	if cents <= 0 {
		return Change{}, reason.Field("amount", "More than 0.00.")
	}
	return change(ctx, id, seen, func(p Pool, version int) bool {
		e, ok := p.made(version)
		return ok && e.Kind == models.PutIn && e.Cents == cents && p.entry(entry) == nil
	}, func(p Pool, version int) error {
		e := p.entry(entry)
		if e == nil {
			return &db.NotFoundError{}
		}
		if !p.CanChange(*e) {
			return errCovered
		}
		if err := goes(ctx, e, version); err != nil {
			return err
		}
		return model.Create(ctx, &models.PoolEntry{PoolID: p.ID, Kind: models.PutIn, Cents: cents, Currency: money.Currency,
			OnDay: e.OnDay, MadeAt: e.MadeAt, MadeVersion: version, WrittenAt: date.Now(ctx).UTC()})
	})
}

// Remove takes an amount or the last correction out. It answers with the entry.
func Remove(ctx context.Context, id, entry int64, kind models.EntryKind) (Change, models.PoolEntry, error) {
	e, err := model.Query[models.PoolEntry]().WhereEq("pool_id", id).WhereEq("kind", kind).Find(ctx, entry)
	if err != nil {
		return Change{}, e, err
	}
	p, err := find(ctx, id)
	if err != nil {
		return Change{}, e, err
	}
	if e.GoneVersion != nil {
		return Change{p, *e.GoneVersion}, e, nil // the second tap changes nothing
	}
	done, err := p.next(ctx, func(p Pool, version int) error {
		switch {
		case e.Opening:
			return errOpening
		case !p.CanRemove(e) && kind == models.Correction:
			return errNotLast
		case !p.CanRemove(e) || p.Balance < e.Cents:
			return errCovered
		}
		return goes(ctx, &e, version)
	})
	return done, e, err
}

// RemoveSkip lets the pool ask again. An amount that came with the skip stays.
func RemoveSkip(ctx context.Context, id, skip int64) (Change, error) {
	s, err := model.Query[models.PoolSkip]().WhereEq("pool_id", id).Find(ctx, skip)
	if err != nil {
		return Change{}, err
	}
	p, err := find(ctx, id)
	if err != nil {
		return Change{}, err
	}
	if s.GoneVersion != nil {
		return Change{p, *s.GoneVersion}, nil
	}
	return p.next(ctx, func(_ Pool, version int) error {
		return model.Update(ctx, &s, db.Values{"gone_at": date.Now(ctx).UTC(), "gone_version": version})
	})
}

// UndoChange takes one version back: the rows it made go, and the rows it removed are
// there again. It works only while nothing else changed the pool after it.
func UndoChange(ctx context.Context, id int64, version int) (Pool, error) {
	p, err := find(ctx, id)
	if err != nil {
		return p, err
	}
	if version == 1 { // it made the pool
		return p, errOpening
	}
	left, err := p.did(ctx, version)
	switch {
	case err != nil:
		return p, err
	case !left && p.Version == version+1:
		return p, nil // undone already
	case !left || p.Version != version:
		return p, ErrChanged
	}
	done, err := p.next(ctx, func(_ Pool, now int) error {
		for _, table := range changing {
			if _, err := p.madeBy(table, version).Update(ctx, db.Values{"gone_at": date.Now(ctx).UTC(), "gone_version": now}); err != nil {
				return err
			}
			if _, err := p.removedBy(table, version).Update(ctx, db.Values{"gone_at": nil, "gone_version": nil}); err != nil {
				return err
			}
		}
		return nil
	})
	return done.Pool, err
}

// changing are the tables that a change writes to.
var changing = []string{"pool_entries", "pool_skips"}

func (p Pool) madeBy(table string, version int) *db.Query {
	return db.Table(table).WhereEq("pool_id", p.ID).WhereEq("made_version", version).WhereNull("gone_at")
}

func (p Pool) removedBy(table string, version int) *db.Query {
	return db.Table(table).WhereEq("pool_id", p.ID).WhereEq("gone_version", version)
}

// did tells whether anything of what a version did still stands.
func (p Pool) did(ctx context.Context, version int) (bool, error) {
	for _, table := range changing {
		for _, query := range []*db.Query{p.madeBy(table, version), p.removedBy(table, version)} {
			if some, err := query.Exists(ctx); some || err != nil {
				return some, err
			}
		}
	}
	return false, nil
}

func (p Pool) write(ctx context.Context, kind models.EntryKind, cents int64, version int) error {
	now := date.Now(ctx).UTC()
	return model.Create(ctx, &models.PoolEntry{PoolID: p.ID, Kind: kind, Cents: cents, Currency: money.Currency, OnDay: p.today, MadeAt: now, MadeVersion: version, WrittenAt: now})
}

func (p Pool) writeSkip(ctx context.Context, version int) error {
	return model.Create(ctx, &models.PoolSkip{PoolID: p.ID, OnDay: p.today, MadeAt: date.Now(ctx).UTC(), MadeVersion: version})
}

func goes(ctx context.Context, e *models.PoolEntry, version int) error {
	return model.Update(ctx, e, db.Values{"gone_at": date.Now(ctx).UTC(), "gone_version": version})
}

func (p Pool) entry(id int64) *models.PoolEntry {
	if i := slices.IndexFunc(p.Entries, func(e models.PoolEntry) bool { return e.ID == id }); i >= 0 {
		return &p.Entries[i]
	}
	return nil
}

// made is the entry that a version made.
func (p Pool) made(version int) (models.PoolEntry, bool) {
	for _, e := range p.Entries {
		if e.MadeVersion == version {
			return e, true
		}
	}
	return models.PoolEntry{}, false
}

func (p Pool) skippedAt(version int) bool {
	return slices.ContainsFunc(p.Skips, func(s models.PoolSkip) bool { return s.MadeVersion == version })
}

func (p Pool) balanceAt(version int) int64 {
	var sum int64
	for _, e := range p.Entries {
		if e.MadeVersion <= version {
			sum += e.Cents
		}
	}
	return sum
}

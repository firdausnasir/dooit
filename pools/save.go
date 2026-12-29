package pools

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/cycle"
	"app/models"
	"app/settings"
	"app/support/money"
	"app/support/reason"
	"app/support/words"
)

// Read loads every pool with its rows, as of today.
func Read(ctx context.Context) ([]Pool, error) {
	day, err := settings.StartDay(ctx)
	if err != nil {
		return nil, err
	}
	all, err := model.Query[models.Pool]().OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := model.Query[models.PoolEntry]().WhereNull("gone_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	skips, err := model.Query[models.PoolSkip]().WhereNull("gone_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	entriesOf, skipsOf := map[int64][]models.PoolEntry{}, map[int64][]models.PoolSkip{}
	for _, e := range entries {
		entriesOf[e.PoolID] = append(entriesOf[e.PoolID], e)
	}
	for _, s := range skips {
		skipsOf[s.PoolID] = append(skipsOf[s.PoolID], s)
	}
	out, today := make([]Pool, len(all)), cycle.Today(ctx)
	for i, p := range all {
		out[i] = New(p, entriesOf[p.ID], skipsOf[p.ID], day, today)
	}
	return out, nil
}

// find loads one pool, or answers that it is not here any more.
func find(ctx context.Context, id int64) (Pool, error) {
	day, err := settings.StartDay(ctx)
	if err != nil {
		return Pool{}, err
	}
	p, err := model.Find[models.Pool](ctx, id)
	if err != nil {
		return Pool{}, err
	}
	entries, err := model.Query[models.PoolEntry]().WhereEq("pool_id", id).WhereNull("gone_at").Get(ctx)
	if err != nil {
		return Pool{}, err
	}
	skips, err := model.Query[models.PoolSkip]().WhereEq("pool_id", id).WhereNull("gone_at").Get(ctx)
	return New(p, entries, skips, day, cycle.Today(ctx)), err
}

// Form is a pool as the form has it: every value as it was typed.
type Form struct {
	Name    string
	Balance string // only for a new pool
	Goal    string
	By      string
	Key     string // of a new pool
}

// yearsAhead is how far away the date of a pool can be.
const yearsAhead = 50

type values struct {
	name    string
	balance int64
	goal    *int64
	by      *date.Date
}

func read(f Form, today date.Date, added bool) (values, error) {
	var v values
	var invalid validation.Errors
	var err error
	if v.name, err = models.CleanName(f.Name); err != nil {
		invalid.Add("name", err.Error())
	}
	if strings.TrimSpace(f.Balance) != "" {
		if v.balance, err = money.ParseTyped(f.Balance); err != nil {
			invalid.Add("balance", err.Error())
		}
	}
	if v.goal, err = ReadGoal(f.Goal); err != nil {
		invalid.Add("goal", err.Error())
	}
	if v.by, err = readBy(f.By, today, added); err != nil {
		invalid.Add("by", err.Error())
	}
	return v, reason.All(invalid)
}

// Save adds a pool, or changes the one with an id. The balance of a pool that is
// there is never part of it: that is Correct balance.
func Save(ctx context.Context, id int64, f Form) (models.Pool, error) {
	if id == 0 {
		return add(ctx, f)
	}
	p, err := find(ctx, id)
	if err != nil {
		return p.Pool, err
	}
	f.Balance = ""
	v, err := read(f, p.today, false)
	if err != nil {
		return p.Pool, err
	}
	planned := !equal(v.goal, p.GoalCents) || !equal(v.by, p.ByOn)
	if v.name == p.Name && !planned {
		return p.Pool, nil
	}
	err = p.set(ctx, db.Values{"name": v.name, "goal_cents": v.goal, "by_on": v.by})
	if err == nil && planned {
		err = p.plan(ctx)
	}
	return p.Pool, err
}

// add makes a pool once, however often its form is sent.
func add(ctx context.Context, f Form) (models.Pool, error) {
	if !models.IsFormKey(f.Key) {
		return models.Pool{}, reason.Problem("The request could not be read")
	}
	now, today := date.Now(ctx).UTC(), cycle.Today(ctx)
	v, err := read(f, today, true)
	if err != nil {
		return models.Pool{}, err
	}
	made, err := model.Query[models.Pool]().WhereEq("form_key", f.Key).First(ctx)
	if err == nil {
		return made, again(ctx, made, v)
	}
	if !db.IsNotFound(err) {
		return made, err
	}
	p := Pool{Pool: models.Pool{FormKey: f.Key, Name: v.name, GoalCents: v.goal, Currency: money.Currency, ByOn: v.by, Version: 1, CreatedOn: today}}
	if err := model.Create(ctx, &p.Pool); err != nil {
		return p.Pool, err
	}
	if err := p.plan(ctx); err != nil {
		return p.Pool, err
	}
	// The balance it starts with is its first correction, also when it is 0.00.
	return p.Pool, model.Create(ctx, &models.PoolEntry{PoolID: p.ID, Kind: models.Correction, Cents: v.balance, Currency: money.Currency,
		Opening: true, OnDay: today, MadeAt: now, MadeVersion: 1, WrittenAt: now})
}

// again answers a form that made its pool already. The same values are the same send.
func again(ctx context.Context, made models.Pool, v values) error {
	opening, err := model.Query[models.PoolEntry]().WhereEq("pool_id", made.ID).WhereEq("opening", true).First(ctx)
	if err != nil {
		return err
	}
	if made.Name == v.name && equal(made.GoalCents, v.goal) && equal(made.ByOn, v.by) && opening.Cents == v.balance {
		return nil
	}
	return reason.Problem("This form is saved already, with other values. Open the pool to change it")
}

// ReadGoal reads a goal. An empty one means that there is none.
func ReadGoal(text string) (*int64, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	cents, err := money.ParseTyped(text)
	if err != nil {
		return nil, err
	}
	if cents == 0 {
		return nil, errGoal
	}
	return &cents, nil
}

func readBy(text string, today date.Date, added bool) (*date.Date, error) {
	if text = strings.TrimSpace(text); text == "" {
		return nil, nil
	}
	by, err := date.Parse(text)
	first, last := today.AddYears(-yearsAhead), today.AddYears(yearsAhead)
	switch {
	case err != nil:
		return nil, errDate
	case added && by.Before(today):
		return nil, errPast
	case by.Before(first) || by.After(last):
		return nil, errorText("Pick a date between " + words.Full(first) + " and " + words.Full(last) + ".")
	}
	return &by, nil
}

// errorText is a reason that stands next to a field.
type errorText string

func (e errorText) Error() string { return string(e) }

const (
	errGoal errorText = "A goal is more than 0.00."
	errDate errorText = "Pick a date."
	errPast errorText = "Pick a date from today on."
)

// Delete removes a pool and its history for good.
func Delete(ctx context.Context, id int64) (models.Pool, error) {
	p, err := model.Find[models.Pool](ctx, id)
	if err != nil {
		return p, err
	}
	return p, model.Delete(ctx, &p)
}

// Close ends a pool. It keeps its balance and its history.
func Close(ctx context.Context, id int64) (Pool, error) {
	p, err := find(ctx, id)
	if err != nil || p.ClosedOn != nil {
		return p, err // the second time changes nothing
	}
	if err := p.set(ctx, db.Values{"closed_on": p.today}); err != nil {
		return p, err
	}
	return p, p.plan(ctx)
}

func Reopen(ctx context.Context, id int64) (Pool, error) {
	p, err := find(ctx, id)
	if err != nil || p.ClosedOn == nil {
		return p, err
	}
	if err := p.set(ctx, db.Values{"closed_on": nil}); err != nil {
		return p, err
	}
	return p, p.plan(ctx)
}

// set changes a pool, which raises its version.
func (p *Pool) set(ctx context.Context, values db.Values) error {
	values["version"] = p.Version + 1
	return model.Update(ctx, &p.Pool, values)
}

// plan writes down what the pool aims for from now on.
func (p *Pool) plan(ctx context.Context) error {
	return model.Create(ctx, &models.PoolPlan{PoolID: p.ID, GoalCents: p.GoalCents, ByOn: p.ByOn, Closed: p.ClosedOn != nil, Since: date.Now(ctx).UTC()})
}

func equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

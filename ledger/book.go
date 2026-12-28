package ledger

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/settings"
	"app/support/money"
)

// ErrCycleDay is shown to the owner.
var ErrCycleDay error = &web.Error{Status: http.StatusBadRequest, Message: "The day must be from 1 to 31"}

// Book keeps what was worked out from the database until something changes.
type Book struct {
	// version moves with every write.
	version atomic.Int64

	mu     sync.Mutex
	latest *snapshot
}

// snapshot is everything worked out from one version of the database. Requests
// share it, so nothing may change it after it is made.
type snapshot struct {
	version int64
	ledger  *Ledger
	view    StateView
}

// Write runs a change in a transaction. Every change to what the screens show
// goes through it, so that the next request works everything out again.
func (b *Book) Write(ctx context.Context, change func(ctx context.Context) error) error {
	defer b.version.Add(1)
	return db.Transaction(ctx, change)
}

// Ledger returns the ledger as it is now.
func (b *Book) Ledger(ctx context.Context) (*Ledger, error) {
	s, err := b.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	return s.ledger, nil
}

// State returns what the screens show, without the saved passwords.
func (b *Book) State(ctx context.Context) (StateView, error) {
	s, err := b.snapshot(ctx)
	if err != nil {
		return StateView{}, err
	}
	return s.view, nil
}

// Stamp changes whenever a screen could look different: after a write, on a new day,
// and after a restart, which can bring other code.
func (b *Book) Stamp(ctx context.Context) (string, error) {
	s, err := b.snapshot(ctx)
	if err != nil {
		return "", err
	}
	return started + "." + strconv.FormatInt(s.version, 10) + "." + s.ledger.today.Format(time.DateOnly), nil
}

var started = strconv.FormatInt(time.Now().UnixNano(), 36)

// snapshot works everything out again only after a write or on a new day.
func (b *Book) snapshot(ctx context.Context) (*snapshot, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Read before the data: a write in between makes this copy old, never wrong.
	version, day := b.version.Load(), Today(ctx)
	if s := b.latest; s != nil && s.version == version && s.ledger.today.Equal(day) {
		return s, nil
	}
	r, err := read(ctx)
	if err != nil {
		return nil, err
	}
	l, err := r.ledger(day)
	if err != nil {
		return nil, err
	}
	b.latest = &snapshot{version, l, l.view()}
	return b.latest, nil
}

// Today is the date in Malaysia.
func Today(ctx context.Context) time.Time { return date.TodayIn(ctx, Malaysia).In(time.UTC) }

// rows is what the database holds.
type rows struct {
	accounts     []models.Account     // by type, bank and number
	statements   []models.Statement   // oldest first
	transactions []models.Transaction // newest first
	settings     map[string]string
	answers      map[string]string
}

func read(ctx context.Context) (r rows, err error) {
	var errs [5]error
	r.accounts, errs[0] = model.Query[models.Account]().OrderBy("type").OrderBy("bank").OrderBy("last4").Get(ctx)
	r.statements, errs[1] = model.Query[models.Statement]().OrderBy("id").Get(ctx)
	r.transactions, errs[2] = model.Query[models.Transaction]().OrderByDesc("tx_date").OrderBy("id").Get(ctx)
	r.settings, errs[3] = settings.All(ctx)
	r.answers, errs[4] = settings.Answers(ctx)
	return r, errors.Join(errs[:]...)
}

func (r rows) ledger(day time.Time) (*Ledger, error) {
	cycleDay, err := ParseCycleDay(r.settings[settings.CycleDay])
	if err != nil {
		return nil, err
	}
	accounts, byID := make([]Account, len(r.accounts)), make(map[int64]Account, len(r.accounts))
	for i, c := range r.accounts {
		a := Account{ID: c.ID, Bank: c.Bank, Type: c.Type, Last4: c.Last4, Name: c.Name, BankName: r.settings[settings.BankName+c.Bank]}
		a.Closed, _ = time.Parse(time.DateOnly, c.ClosedOn) // empty is zero
		a.Asked, _ = time.Parse(time.DateOnly, c.AskedTo)
		accounts[i], byID[c.ID] = a, a
	}
	txns := make([]Txn, len(r.transactions))
	cards := map[int64][]int64{} // of each statement
	for i, t := range r.transactions {
		cents, err := money.Parse(t.Amount)
		if err != nil {
			return nil, err
		}
		txns[i] = Txn{ID: t.ID, StatementID: t.StatementID, AccountID: t.AccountID, AccountType: byID[t.AccountID].Type,
			Date: t.TxDate.In(time.UTC), Description: t.Description, Cents: cents, Direction: t.Direction}
		if !slices.Contains(cards[t.StatementID], t.AccountID) {
			cards[t.StatementID] = append(cards[t.StatementID], t.AccountID)
		}
	}
	statements := make([]Statement, len(r.statements))
	for i, s := range r.statements {
		on := cards[s.ID]
		if !slices.Contains(on, s.AccountID) {
			on = append(on, s.AccountID)
		}
		slices.Sort(on)
		statements[i] = Statement{ID: s.ID, AccountID: s.AccountID, Bank: byID[s.AccountID].Bank,
			Start: s.PeriodStart.In(time.UTC), End: s.PeriodEnd.In(time.UTC), Verified: s.Verified, Cards: on}
	}
	slices.SortStableFunc(statements, func(a, b Statement) int { return cmp.Or(b.End.Compare(a.End), strings.Compare(a.Bank, b.Bank)) })
	return New(day, cycleDay, txns, accounts, statements, r.answers), nil
}

// ParseCycleDay reads a saved start day. Nothing saved means the 1st.
func ParseCycleDay(text string) (int, error) {
	if text == "" {
		return 1, nil
	}
	day, err := strconv.Atoi(text)
	if err != nil || day < 1 || day > 31 {
		return 0, ErrCycleDay
	}
	return day, nil
}

// CardChange is what the owner decides about a card. A nil field is left alone.
type CardChange struct {
	Name     *string
	BankName *string // for every card of its bank. Empty goes back to the printed name
	Closed   *string // a day, or empty for in use
	Asked    *string
}

// ChangeCard saves a change to a card.
func (b *Book) ChangeCard(ctx context.Context, id int64, c CardChange) error {
	return b.Write(ctx, func(ctx context.Context) error {
		account, err := model.Find[models.Account](ctx, id)
		if err != nil {
			return err
		}
		values := db.Values{}
		for column, value := range map[string]*string{"name": c.Name, "closed_on": c.Closed, "asked_to": c.Asked} {
			if value != nil {
				values[column] = *value
			}
		}
		if len(values) > 0 {
			if err := model.Update(ctx, &account, values); err != nil {
				return err
			}
		}
		switch {
		case c.BankName == nil:
			return nil
		case *c.BankName == "":
			return settings.Remove(ctx, settings.BankName+account.Bank)
		}
		return settings.Set(ctx, settings.BankName+account.Bank, *c.BankName)
	})
}

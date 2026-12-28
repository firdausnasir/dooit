package imports

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ledger"
	"app/models"
	"app/statement"
	"app/support/money"
)

var ErrAlreadyImported = errors.New("already imported, nothing changed")

type Saved struct {
	Cards    []Card
	Replaced bool // the same file was imported before
}

type Card struct {
	ID    int64
	Last4 string
	New   bool
}

type rowKey struct {
	account                              int64
	date, description, amount, direction string
}

func fileHash(pdf []byte) string {
	hash := sha256.Sum256(pdf)
	return hex.EncodeToString(hash[:])
}

// Save keeps a statement and adds any card it has not seen before. Saving the
// same file again replaces the earlier result, so a parser fix can be applied.
func Save(ctx context.Context, book *ledger.Book, filename string, pdf []byte, st *statement.Statement) (Saved, error) {
	var result Saved
	err := book.Write(ctx, func(ctx context.Context) error {
		result = Saved{}
		return save(ctx, &result, filename, pdf, st)
	})
	return result, err
}

func save(ctx context.Context, result *Saved, filename string, pdf []byte, st *statement.Statement) error {
	start, end := st.Start.Format(time.DateOnly), st.End.Format(time.DateOnly)

	accounts := map[string]int64{}
	account := func(last4 string) (int64, error) {
		if id, ok := accounts[last4]; ok {
			return id, nil
		}
		a, added, err := model.FirstOrCreate[models.Account](ctx,
			db.Values{"bank": st.Bank, "type": st.Type, "last4": last4}, db.Values{"name": st.Names[last4]})
		if err != nil {
			return 0, err
		}
		accounts[last4] = a.ID
		// A newer statement means the card is in use after all.
		if a.ClosedOn != "" && a.ClosedOn < end {
			if err := model.Update(ctx, &a, db.Values{"closed_on": ""}); err != nil {
				return 0, err
			}
		}
		result.Cards = append(result.Cards, Card{a.ID, last4, added})
		return a.ID, nil
	}

	cards := make([]string, len(st.Rows))
	for i, r := range st.Rows {
		if cards[i] = r.Last4; cards[i] == "" {
			cards[i] = st.Last4
		}
	}
	primary := st.Last4
	if len(cards) > 0 && !slices.Contains(cards, primary) {
		primary = cards[0]
	}
	primaryID, err := account(primary)
	if err != nil {
		return err
	}

	hash := fileHash(pdf)
	removed, err := model.Query[models.Statement]().WhereEq("sha256", hash).Delete(ctx)
	if err != nil {
		return err
	}
	result.Replaced = removed > 0
	saved := models.Statement{AccountID: primaryID, Filename: filename, SHA256: hash, PeriodStart: date.Of(st.Start), PeriodEnd: date.Of(st.End),
		Verified: st.Verified, CreatedAt: date.Now(ctx).UTC().Format(time.RFC3339)}
	if err := model.Create(ctx, &saved); err != nil {
		return err
	}

	var added int64
	seen := map[rowKey]int64{}
	for i, r := range st.Rows {
		accountID, err := account(cards[i])
		if err != nil {
			return err
		}
		key := rowKey{accountID, r.Date.Format(time.DateOnly), r.Description, money.Decimal(r.Cents), r.Direction}
		if _, ok := seen[key]; !ok {
			// Overlapping statements can repeat a transaction. Statements that do not
			// overlap cannot, so an equal purchase already saved from one is a different purchase.
			seen[key], err = db.SelectOne[int64](ctx, `SELECT COALESCE(MAX(t.seq), 0) FROM transactions t
				WHERE t.account_id = ? AND t.tx_date = ? AND t.description = ? AND t.amount = ? AND t.direction = ?
				AND NOT EXISTS (SELECT 1 FROM statements s WHERE s.id <> ? AND s.period_start <= ? AND s.period_end >= ?
					AND (s.account_id = t.account_id OR EXISTS (SELECT 1 FROM transactions o WHERE o.statement_id = s.id AND o.account_id = t.account_id)))`,
				key.account, key.date, key.description, key.amount, key.direction, saved.ID, end, start)
			if err != nil {
				return err
			}
		}
		seen[key]++
		// An empty list of columns to update leaves a transaction that is already here alone.
		n, err := db.Table("transactions").Upsert(ctx, []db.Values{{
			"statement_id": saved.ID, "account_id": key.account, "tx_date": key.date, "description": key.description,
			"amount": key.amount, "currency": money.Currency, "direction": key.direction, "seq": seen[key],
		}}, []string{"account_id", "tx_date", "description", "amount", "direction", "seq"}, []string{})
		if err != nil {
			return err
		}
		added += n
	}
	if added == 0 && len(st.Rows) > 0 {
		return ErrAlreadyImported
	}
	return dropUnusedAccounts(ctx)
}

func dropUnusedAccounts(ctx context.Context) error {
	_, err := db.Exec(ctx, `DELETE FROM accounts WHERE id NOT IN (SELECT account_id FROM statements UNION SELECT account_id FROM transactions)`)
	return err
}

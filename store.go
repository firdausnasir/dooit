package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"
)

const (
	dateFormat = "2006-01-02"
	currency   = "MYR"
)

var errAlreadyImported = errors.New("already imported, nothing changed")

const schema = `
CREATE TABLE IF NOT EXISTS accounts (
	id    INTEGER PRIMARY KEY,
	bank  TEXT NOT NULL,
	type  TEXT NOT NULL CHECK (type IN ('credit', 'debit')),
	last4 TEXT NOT NULL,
	name  TEXT NOT NULL DEFAULT '', -- starts as the name on the statement. The owner can change it. Empty shows the bank
	closed_on TEXT NOT NULL DEFAULT '', -- the last day it was in use, once the owner stops using it
	asked_to  TEXT NOT NULL DEFAULT '', -- the owner said it is still in use, knowing statements to this day are missing
	UNIQUE (bank, type, last4)
);
CREATE TABLE IF NOT EXISTS statements (
	id           INTEGER PRIMARY KEY,
	account_id   INTEGER NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
	filename     TEXT NOT NULL,
	sha256       TEXT NOT NULL UNIQUE,
	period_start TEXT NOT NULL,
	period_end   TEXT NOT NULL,
	verified     INTEGER NOT NULL,
	created_at   TEXT NOT NULL
);
-- amount is exact decimal text. A DECIMAL column in SQLite would become a float.
CREATE TABLE IF NOT EXISTS transactions (
	id           INTEGER PRIMARY KEY,
	statement_id INTEGER NOT NULL REFERENCES statements (id) ON DELETE CASCADE,
	account_id   INTEGER NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
	tx_date      TEXT NOT NULL,
	description  TEXT NOT NULL,
	amount       TEXT NOT NULL,
	currency     TEXT NOT NULL,
	direction    TEXT NOT NULL CHECK (direction IN ('debit', 'credit')),
	seq          INTEGER NOT NULL,
	UNIQUE (account_id, tx_date, description, amount, direction, seq)
);
CREATE INDEX IF NOT EXISTS transactions_statement ON transactions (statement_id);
CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
-- What the owner said a transfer or card payment is. See the answer constants.
CREATE TABLE IF NOT EXISTS answers (
	key    TEXT PRIMARY KEY,
	answer TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS passwords (
	id         INTEGER PRIMARY KEY,
	bank       TEXT NOT NULL, -- empty until it first opens a file
	sealed     BLOB NOT NULL,
	created_at TEXT NOT NULL
);
PRAGMA user_version = 2;
`

type Store struct {
	db *sql.DB
	// version moves with every write, so a result worked out from the database
	// can be kept until the next one.
	version atomic.Int64
}

type Account struct {
	ID    int64
	Bank  string
	Type  string
	Last4 string
	Name  string // empty shows the bank
	// BankName is the owner's name for the bank. Bank stays as printed, because the
	// next statement is matched by it.
	BankName string
	Closed   time.Time // zero while in use
	Asked    time.Time
}

// Label is the name shown for a card.
func (a Account) Label() string { return cmp.Or(a.Name, a.BankLabel()) }

// BankLabel is the name shown for its bank.
func (a Account) BankLabel() string { return cmp.Or(a.BankName, a.Bank) }

const settingBankName = "bank:" // starts the key of a renamed bank

type StatementInfo struct {
	ID         int64
	AccountID  int64 // the first card on the statement
	Bank       string
	Start, End time.Time
	Verified   bool
	Cards      []int64 // every card with a transaction on it, plus AccountID
	Rows       int     // transactions saved from it, set by the ledger
}

type ImportResult struct {
	Bank       string
	Start, End time.Time
	Cards      []ImportedCard
	Verified   bool
	Replaced   bool // the same file was imported before
}

type ImportedCard struct {
	ID    int64
	Last4 string
	New   bool
}

func openStore(path string) (*Store, error) {
	query := url.Values{"_pragma": {"foreign_keys(1)", "journal_mode(WAL)", "synchronous(NORMAL)", "busy_timeout(5000)"}}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?"+query.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // one user, one writer
	var version, tables int
	if err := db.QueryRow(`SELECT (SELECT user_version FROM pragma_user_version), (SELECT COUNT(*) FROM sqlite_master WHERE type = 'table')`).Scan(&version, &tables); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	if tables > 0 && version < 2 {
		db.Close()
		return nil, fmt.Errorf("database %s was made by an older version. Move it away, start again and upload the statements again", path)
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	defer s.version.Add(1)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// exec runs one write.
func (s *Store) exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	defer s.version.Add(1)
	return s.db.ExecContext(ctx, query, args...)
}

type rowKey struct {
	account                              int64
	date, description, amount, direction string
}

func fileHash(pdf []byte) string {
	hash := sha256.Sum256(pdf)
	return hex.EncodeToString(hash[:])
}

// Import saves a statement and adds any card it has not seen before. Importing
// the same file again replaces the earlier result, so a parser fix can be applied.
func (s *Store) Import(ctx context.Context, filename string, pdf []byte, st *Statement) (ImportResult, error) {
	hash := fileHash(pdf)
	start, end := st.Start.Format(dateFormat), st.End.Format(dateFormat)
	result := ImportResult{Bank: st.Bank, Start: st.Start, End: st.End, Verified: st.Verified}

	err := s.inTx(ctx, func(tx *sql.Tx) error {
		accounts := map[string]int64{}
		account := func(last4 string) (int64, error) {
			if id, ok := accounts[last4]; ok {
				return id, nil
			}
			res, err := tx.ExecContext(ctx, `INSERT INTO accounts (bank, type, last4, name) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING`,
				st.Bank, st.Type, last4, st.Names[last4])
			if err != nil {
				return 0, err
			}
			added, err := res.RowsAffected()
			if err != nil {
				return 0, err
			}
			var id int64
			if err := tx.QueryRowContext(ctx, `SELECT id FROM accounts WHERE bank = ? AND type = ? AND last4 = ?`, st.Bank, st.Type, last4).Scan(&id); err != nil {
				return 0, err
			}
			accounts[last4] = id
			// A newer statement means the card is in use after all.
			if _, err := tx.ExecContext(ctx, `UPDATE accounts SET closed_on = '' WHERE id = ? AND closed_on < ?`, id, end); err != nil {
				return 0, err
			}
			result.Cards = append(result.Cards, ImportedCard{id, last4, added == 1})
			return id, nil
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

		res, err := tx.ExecContext(ctx, `DELETE FROM statements WHERE sha256 = ?`, hash)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			result.Replaced = true
		}
		res, err = tx.ExecContext(ctx, `INSERT INTO statements (account_id, filename, sha256, period_start, period_end, verified, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, primaryID, filename, hash, start, end, st.Verified, time.Now().UTC().Format(time.RFC3339))
		if err != nil {
			return err
		}
		statementID, err := res.LastInsertId()
		if err != nil {
			return err
		}

		added := 0
		seen := map[rowKey]int{}
		for i, r := range st.Rows {
			accountID, err := account(cards[i])
			if err != nil {
				return err
			}
			key := rowKey{accountID, r.Date.Format(dateFormat), r.Description, decimal(r.Cents), r.Direction}
			if _, ok := seen[key]; !ok {
				// Overlapping statements can repeat a transaction. Statements that do not
				// overlap cannot, so an equal purchase already saved from one is a different purchase.
				var highest int
				if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(t.seq), 0) FROM transactions t
					WHERE t.account_id = ? AND t.tx_date = ? AND t.description = ? AND t.amount = ? AND t.direction = ?
					AND NOT EXISTS (SELECT 1 FROM statements s WHERE s.id <> ? AND s.period_start <= ? AND s.period_end >= ?
						AND (s.account_id = t.account_id OR EXISTS (SELECT 1 FROM transactions o WHERE o.statement_id = s.id AND o.account_id = t.account_id)))`,
					key.account, key.date, key.description, key.amount, key.direction, statementID, end, start).Scan(&highest); err != nil {
					return err
				}
				seen[key] = highest
			}
			seen[key]++
			res, err := tx.ExecContext(ctx, `INSERT INTO transactions (statement_id, account_id, tx_date, description, amount, currency, direction, seq)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
				statementID, key.account, key.date, key.description, key.amount, currency, key.direction, seen[key])
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 1 {
				added++
			}
		}
		if added == 0 && len(st.Rows) > 0 {
			return errAlreadyImported
		}
		return dropUnusedAccounts(ctx, tx)
	})
	return result, err
}

func dropUnusedAccounts(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM accounts WHERE id NOT IN (SELECT account_id FROM statements UNION SELECT account_id FROM transactions)`)
	return err
}

func (s *Store) Txns(ctx context.Context) ([]Txn, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT t.id, t.statement_id, t.account_id, a.type, t.tx_date, t.description, t.amount, t.direction
		FROM transactions t JOIN accounts a ON a.id = t.account_id ORDER BY t.tx_date DESC, t.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Txn
	for rows.Next() {
		var t Txn
		var date, amount string
		if err := rows.Scan(&t.ID, &t.StatementID, &t.AccountID, &t.AccountType, &date, &t.Description, &amount, &t.Direction); err != nil {
			return nil, err
		}
		if t.Date, err = time.Parse(dateFormat, date); err != nil {
			return nil, err
		}
		if t.Cents, err = parseCents(amount); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// DeleteStatement returns the hash of the file it removed.
func (s *Store) DeleteStatement(ctx context.Context, id int64) (hash string, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `DELETE FROM statements WHERE id = ? RETURNING sha256`, id).Scan(&hash); err != nil {
			return err
		}
		return dropUnusedAccounts(ctx, tx)
	})
	return hash, err
}

func (s *Store) Accounts(ctx context.Context) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, bank, type, last4, name, closed_on, asked_to,
		COALESCE((SELECT value FROM settings WHERE key = ? || bank), '') FROM accounts ORDER BY type, bank, last4`, settingBankName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Account
	for rows.Next() {
		var a Account
		var closed, asked string
		if err := rows.Scan(&a.ID, &a.Bank, &a.Type, &a.Last4, &a.Name, &closed, &asked, &a.BankName); err != nil {
			return nil, err
		}
		a.Closed, _ = time.Parse(dateFormat, closed) // empty is zero
		a.Asked, _ = time.Parse(dateFormat, asked)
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) Statements(ctx context.Context) ([]StatementInfo, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT s.id, s.account_id, a.bank, s.period_start, s.period_end, s.verified, c.account_id
		FROM statements s JOIN accounts a ON a.id = s.account_id
		JOIN (SELECT id AS statement_id, account_id FROM statements UNION SELECT statement_id, account_id FROM transactions) c ON c.statement_id = s.id
		ORDER BY s.period_end DESC, a.bank, s.id, c.account_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StatementInfo
	for rows.Next() {
		var st StatementInfo
		var start, end string
		var card int64
		if err := rows.Scan(&st.ID, &st.AccountID, &st.Bank, &start, &end, &st.Verified, &card); err != nil {
			return nil, err
		}
		if n := len(out); n > 0 && out[n-1].ID == st.ID {
			out[n-1].Cards = append(out[n-1].Cards, card)
			continue
		}
		var startErr, endErr error
		st.Start, startErr = time.Parse(dateFormat, start)
		st.End, endErr = time.Parse(dateFormat, end)
		if err := errors.Join(startErr, endErr); err != nil {
			return nil, err
		}
		st.Cards = []int64{card}
		out = append(out, st)
	}
	return out, rows.Err()
}

// SetCard changes what the owner decides about a card. A nil field is left alone.
type CardChange struct {
	Name     *string
	BankName *string // for every card of its bank. Empty goes back to the printed name
	Closed   *string // a day, or empty for in use
	Asked    *string
}

func (s *Store) SetCard(ctx context.Context, id int64, c CardChange) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var bank string
		if err := tx.QueryRowContext(ctx, `UPDATE accounts SET name = COALESCE(?, name), closed_on = COALESCE(?, closed_on), asked_to = COALESCE(?, asked_to)
			WHERE id = ? RETURNING bank`, c.Name, c.Closed, c.Asked, id).Scan(&bank); err != nil {
			return err // sql.ErrNoRows when the card is gone
		}
		if c.BankName == nil {
			return nil
		}
		if *c.BankName == "" {
			_, err := tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, settingBankName+bank)
			return err
		}
		_, err := tx.ExecContext(ctx, upsertSetting, settingBankName+bank, *c.BankName)
		return err
	})
}

const upsertSetting = `INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value`

func (s *Store) Setting(ctx context.Context, key string) (value string, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return value, err
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.exec(ctx, upsertSetting, key, value)
	return err
}

func (s *Store) Answers(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key, answer FROM answers`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var key, answer string
		if err := rows.Scan(&key, &answer); err != nil {
			return nil, err
		}
		out[key] = answer
	}
	return out, rows.Err()
}

// SetAnswer saves an answer. An empty one takes it back.
func (s *Store) SetAnswer(ctx context.Context, key, answer string) error {
	if answer == "" {
		_, err := s.exec(ctx, `DELETE FROM answers WHERE key = ?`, key)
		return err
	}
	_, err := s.exec(ctx, `INSERT INTO answers (key, answer) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET answer = excluded.answer`, key, answer)
	return err
}

package migrations

import (
	"context"
	"errors"

	"go.laravel.com/db"
)

// ledgerTables is plain SQL on purpose: version 2 of the database was made by this
// same text, before the app used Laravel, and must open unchanged.
var ledgerTables = []string{
	`CREATE TABLE IF NOT EXISTS accounts (
	id    INTEGER PRIMARY KEY,
	bank  TEXT NOT NULL,
	type  TEXT NOT NULL CHECK (type IN ('credit', 'debit')),
	last4 TEXT NOT NULL,
	name  TEXT NOT NULL DEFAULT '', -- starts as the name on the statement. The owner can change it. Empty shows the bank
	closed_on TEXT NOT NULL DEFAULT '', -- the last day it was in use, once the owner stops using it
	asked_to  TEXT NOT NULL DEFAULT '', -- the owner said it is still in use, knowing statements to this day are missing
	UNIQUE (bank, type, last4)
)`,
	`CREATE TABLE IF NOT EXISTS statements (
	id           INTEGER PRIMARY KEY,
	account_id   INTEGER NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
	filename     TEXT NOT NULL,
	sha256       TEXT NOT NULL UNIQUE,
	period_start TEXT NOT NULL,
	period_end   TEXT NOT NULL,
	verified     INTEGER NOT NULL,
	created_at   TEXT NOT NULL
)`,
	// amount is exact decimal text. A DECIMAL column in SQLite would become a float.
	`CREATE TABLE IF NOT EXISTS transactions (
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
)`,
	`CREATE INDEX IF NOT EXISTS transactions_statement ON transactions (statement_id)`,
	`CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
)`,
	// What the owner said a transfer, a card payment or a shop is.
	`CREATE TABLE IF NOT EXISTS answers (
	key    TEXT PRIMARY KEY,
	answer TEXT NOT NULL
)`,
	`CREATE TABLE IF NOT EXISTS passwords (
	id         INTEGER PRIMARY KEY,
	bank       TEXT NOT NULL, -- empty until it first opens a file
	sealed     BLOB NOT NULL,
	created_at TEXT NOT NULL
)`,
	// The version before Laravel checks this number, so going back to it still works.
	`PRAGMA user_version = 2`,
}

var errOlder = errors.New("this database was made by an older version. Move it away, start again and upload the statements again")

func createLedgerTables(ctx context.Context) error {
	version, err := db.SelectOne[int](ctx, `SELECT user_version FROM pragma_user_version`)
	if err != nil {
		return err
	}
	old, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name NOT IN ('migrations', 'sqlite_sequence'))`)
	if err != nil {
		return err
	}
	if old && version < 2 {
		return errOlder
	}
	for _, statement := range ledgerTables {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

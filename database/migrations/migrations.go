// Package migrations lists the changes that build the database.
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_28_000000_create_ledger_tables", Run: createLedgerTables},
	{Name: "2026_12_28_100000_create_users_table", Run: createUsersTable},
	{Name: "2026_12_29_000000_start_over", Run: startOver},
	{Name: "2026_12_29_100000_create_passkeys_table", Run: createPasskeysTable},
	{Name: "2026_12_30_000000_let_bills_repeat_freely", Run: letBillsRepeatFreely},
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The owner logs in with a row of this table. Sessions are files, see bootstrap.
func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}

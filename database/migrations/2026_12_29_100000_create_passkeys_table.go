package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// There is one account, so every passkey is the owner's.
func createPasskeysTable(ctx context.Context) error {
	return schema.Create(ctx, "passkeys", func(table *schema.Blueprint) {
		table.ID()
		table.Text("credential_id").Unique()
		table.String("name")
		table.Text("credential")
		table.Timestamps()
	})
}

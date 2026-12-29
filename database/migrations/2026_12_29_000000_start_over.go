package migrations

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// startOver drops what the statement reader kept and makes the tables of the bills and
// the pools. The owner decided that nothing of the old data stays. The one table it
// leaves alone is users: without it, the first visitor could claim the app. The dropped
// text is still in the file after this: commands.Clean takes it out.
func startOver(ctx context.Context) error {
	for _, table := range []string{"transactions", "statements", "passwords", "answers", "accounts", "settings"} {
		if err := schema.DropIfExists(ctx, table); err != nil {
			return err
		}
	}
	for _, create := range []func(context.Context) error{
		createBills, createDues, createPools, createPoolEntries, createPoolSkips, createPoolPlans, createSettings,
	} {
		if err := create(ctx); err != nil {
			return err
		}
	}
	return db.Table("settings").Insert(ctx, db.Values{"key": "started", "value": date.Now(ctx).UTC().Format(time.RFC3339)})
}

func createBills(ctx context.Context) error {
	return schema.Create(ctx, "bills", func(table *schema.Blueprint) {
		table.ID()
		table.String("form_key").Length(40).Unique() // the same form sent twice is one bill
		table.String("name").Length(60)
		table.BigInteger("amount_cents").Nullable() // null varies
		table.String("currency").Length(3)
		table.Boolean("subscription")
		table.Enum("pays", "tick", "auto")
		table.Enum("repeat_unit", "week", "month")
		table.Integer("repeat_every")
		table.Date("starts_on")
		table.Integer("due_day") // keeps 31 when a short month moved the date
		table.Date("ends_on").Nullable()
		table.Text("note").Nullable()
		table.Timestamps()

		table.Check("bills_amount_check", "amount_cents >= 0")
		table.Check("bills_repeat_check", "(repeat_unit = 'week' and repeat_every = 1) or (repeat_unit = 'month' and repeat_every between 1 and 24)")
		table.Check("bills_due_day_check", "due_day between 1 and 31")
	})
}

// A due date has a row only once something happened to it. Every other one is worked
// out from its bill. The unique index is what stores a tick once.
func createDues(ctx context.Context) error {
	return schema.Create(ctx, "dues", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("bill_id").Constrained().CascadeOnDelete()
		table.Date("due_on")
		table.Enum("status", "paid", "assumed", "unpaid")
		table.BigInteger("amount_cents").Nullable() // null is not known
		table.String("currency").Length(3)
		table.Date("paid_on").Nullable()
		table.Timestamp("ticked_at").Nullable()
		table.String("batch").Length(32).Nullable().Index() // one press is one batch
		table.Boolean("by_itself")
		table.Timestamps()

		table.Unique("bill_id", "due_on")
		table.Check("dues_amount_check", "amount_cents >= 0")
	})
}

func createPools(ctx context.Context) error {
	return schema.Create(ctx, "pools", func(table *schema.Blueprint) {
		table.ID()
		table.String("form_key").Length(40).Unique()
		table.String("name").Length(60)
		table.BigInteger("goal_cents").Nullable()
		table.String("currency").Length(3)
		table.Date("by_on").Nullable()
		table.Date("closed_on").Nullable()
		table.Integer("version") // one more with every change
		table.Date("created_on")
		table.Timestamps()

		table.Check("pools_goal_check", "goal_cents > 0")
	})
}

// A row that is removed or replaced stays, marked as gone. So Undo is exact, and what
// was true in a past cycle can still be told. The unique index stores a tap once.
func createPoolEntries(ctx context.Context) error {
	return schema.Create(ctx, "pool_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pool_id").Constrained().CascadeOnDelete()
		table.Enum("kind", "put_in", "correction")
		table.BigInteger("cents")
		table.String("currency").Length(3)
		table.Boolean("opening") // the balance typed when the pool was made
		table.Date("on_day")     // decides the cycle
		table.Timestamp("made_at")
		table.Integer("made_version")
		table.Timestamp("written_at")
		table.Timestamp("gone_at").Nullable()
		table.Integer("gone_version").Nullable()

		table.Unique("pool_id", "made_version")
		table.Check("pool_entries_put_in_check", "kind = 'correction' or (cents > 0 and not opening)")
	})
}

func createPoolSkips(ctx context.Context) error {
	return schema.Create(ctx, "pool_skips", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pool_id").Constrained().CascadeOnDelete()
		table.Date("on_day")
		table.Timestamp("made_at")
		table.Integer("made_version")
		table.Timestamp("gone_at").Nullable()
		table.Integer("gone_version").Nullable()

		table.Unique("pool_id", "made_version")
	})
}

// What a pool asked for in a past cycle cannot be told from its goal of today.
func createPoolPlans(ctx context.Context) error {
	return schema.Create(ctx, "pool_plans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pool_id").Constrained().CascadeOnDelete()
		table.BigInteger("goal_cents").Nullable()
		table.Date("by_on").Nullable()
		table.Boolean("closed")
		table.Timestamp("since")

		table.Index("pool_id", "since")
	})
}

func createSettings(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.String("key").Primary()
		table.Text("value")
	})
}

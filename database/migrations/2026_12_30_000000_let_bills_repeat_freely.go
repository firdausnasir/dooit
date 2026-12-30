package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// letBillsRepeatFreely adds days, any number of weeks, set days of a month, and what a
// weekend does to a due date. Every bill keeps the dates it has. SQLite makes the table
// again for this, and keeps its rows and the payments that belong to them.
func letBillsRepeatFreely(ctx context.Context) error {
	return schema.Alter(ctx, "bills", func(table *schema.Blueprint) {
		table.DropCheck("bills_repeat_check")
		table.Enum("repeat_unit", "day", "week", "month").Change()
		table.String("repeat_on").Length(200).Nullable() // "1,15,last,2fri", or null for due_day
		table.Enum("weekend", "keep", "before", "after").Default("keep")
		table.Check("bills_repeats_check", "repeat_every between 1 and 365 and (repeat_on is null or repeat_unit = 'month')")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCheckedAtIndexToChecksTable(ctx context.Context) error {
	return schema.Alter(ctx, "checks", func(table *schema.Blueprint) {
		table.Index("checked_at").Online()
	})
}

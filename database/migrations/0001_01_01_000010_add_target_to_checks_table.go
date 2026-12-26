package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTargetToChecksTable(ctx context.Context) error {
	return schema.Alter(ctx, "checks", func(table *schema.Blueprint) {
		table.Text("target").Nullable()
	})
}

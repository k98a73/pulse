package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addMonitorTypeToChecksTable(ctx context.Context) error {
	return schema.Alter(ctx, "checks", func(table *schema.Blueprint) {
		table.Text("monitor_type").Nullable()
	})
}

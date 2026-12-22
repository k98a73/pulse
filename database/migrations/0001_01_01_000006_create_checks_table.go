package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChecksTable(ctx context.Context) error {
	return schema.Create(ctx, "checks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("monitor_id").Constrained().CascadeOnDelete()
		table.Timestamp("checked_at")
		table.Boolean("ok")
		table.Integer("status_code").Nullable()
		table.Integer("latency_ms")
		table.Text("error").Nullable()
		table.Timestamps()

		table.Index("monitor_id", "checked_at")
	})
}

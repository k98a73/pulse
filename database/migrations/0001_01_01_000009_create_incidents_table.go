package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIncidentsTable(ctx context.Context) error {
	return schema.Create(ctx, "incidents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("monitor_id").Constrained().CascadeOnDelete()
		table.Timestamp("started_at")
		table.Timestamp("resolved_at").Nullable()
		table.Timestamps()

		table.Index("monitor_id", "resolved_at")
	})
}

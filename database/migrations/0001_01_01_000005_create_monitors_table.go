package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorsTable(ctx context.Context) error {
	return schema.Create(ctx, "monitors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("type")
		table.String("target")
		table.Integer("interval_seconds")
		table.Integer("timeout_seconds")
		table.Integer("expected_status")
		table.String("keyword").Nullable()
		table.Boolean("is_paused").Default(false)
		table.Timestamp("next_check_at").Nullable()
		table.Timestamps()

		table.Index("team_id")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUptimeDailyTable(ctx context.Context) error {
	return schema.Create(ctx, "uptime_daily", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("monitor_id").Constrained().CascadeOnDelete()
		table.Date("date")
		table.Integer("ok_count")
		table.Integer("total_count")

		table.Unique("monitor_id", "date")
	})
}

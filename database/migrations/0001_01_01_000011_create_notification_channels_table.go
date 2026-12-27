package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationChannelsTable(ctx context.Context) error {
	return schema.Create(ctx, "notification_channels", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.Text("target")
		table.Timestamps()

		table.Index("team_id")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTeamsTable(ctx context.Context) error {
	return schema.Create(ctx, "teams", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Timestamps()
	})
}

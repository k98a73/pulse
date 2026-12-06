package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTeamIDToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("team_id").Constrained()
	})
}

package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func addTeamIDToUsersTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("team_id").Nullable().Constrained()
	}); err != nil {
		return err
	}

	orphaned, err := db.Table("users").WhereNull("team_id").Exists(ctx)
	if err != nil {
		return err
	}
	if orphaned {
		team, err := model.Query[models.Team]().OrderBy("id").First(ctx)
		if err != nil {
			if !db.IsNotFound(err) {
				return err
			}
			team = models.Team{Name: "Default Team", Slug: "default"}
			if err := model.Create(ctx, &team); err != nil {
				return err
			}
		}
		if _, err := db.Table("users").WhereNull("team_id").Update(ctx, db.Values{"team_id": team.ID}); err != nil {
			return err
		}
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("team_id").Change()
	})
}

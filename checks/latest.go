package checks

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// LatestChecks returns the newest check of each of the team's monitors that has one.
func LatestChecks(ctx context.Context, teamID int64) (map[int64]models.Check, error) {
	// One index seek per monitor. An aggregate over checks, as has_one of_many
	// builds, would read the team's whole retained history.
	newest := db.Table("checks as newest").
		Select("newest.id").
		WhereColumn("newest.monitor_id", "=", "monitors.id").
		OrderByDesc("newest.checked_at").
		OrderByDesc("newest.id").
		Limit(1)
	ids := db.Table("monitors").SelectSub(newest, "check_id").WhereEq("team_id", teamID)

	found, err := model.Query[models.Check]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}

	latest := make(map[int64]models.Check, len(found))
	for _, check := range found {
		latest[check.MonitorID] = check
	}

	return latest, nil
}

package checks

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Raw checks older than this are deleted; their tallies live on in uptime_daily.
const checkRetention = 90 * 24 * time.Hour

// RollUpAndPrune runs nightly. It aggregates yesterday before pruning, so a
// failed rollup never deletes checks that were not yet tallied.
func RollUpAndPrune(ctx context.Context) error {
	now := date.Now(ctx).UTC()
	yesterday := time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, time.UTC)

	if err := RollUpDay(ctx, yesterday); err != nil {
		return err
	}

	return PruneChecks(ctx)
}

// RollUpDay recomputes the tally for each monitor's checks on the UTC day, so running it again replaces rather than adds.
func RollUpDay(ctx context.Context, day time.Time) error {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)

	type tally struct {
		MonitorID  int64
		OKCount    int64
		TotalCount int64
	}
	tallies, err := db.Table("checks").
		Select("monitor_id").
		SelectRaw("sum(case when ok then 1 else 0 end) as ok_count").
		SelectRaw("count(*) as total_count").
		WhereGe("checked_at", start).
		WhereLt("checked_at", end).
		GroupBy("monitor_id").
		Get[tally](ctx)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, t := range tallies {
			_, err := db.Table("uptime_daily").Upsert(ctx,
				[]db.Values{{
					"monitor_id":  t.MonitorID,
					"date":        start,
					"ok_count":    t.OKCount,
					"total_count": t.TotalCount,
				}},
				[]string{"monitor_id", "date"},
				[]string{"ok_count", "total_count"},
			)
			if err != nil {
				return err
			}
		}

		return nil
	})
}

func PruneChecks(ctx context.Context) error {
	_, err := model.Query[models.Check]().
		WhereLt("checked_at", date.Now(ctx).Add(-checkRetention)).
		Delete(ctx)

	return err
}

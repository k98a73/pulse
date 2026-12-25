package checks

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const checkRetention = 90 * 24 * time.Hour

// RollUpAndPrune tallies every day about to be pruned before pruning it, so no
// check is deleted before it is counted.
func RollUpAndPrune(ctx context.Context) error {
	now := date.Now(ctx).UTC()
	yesterday := utcMidnight(now).AddDate(0, 0, -1)

	if err := RollUpDay(ctx, yesterday); err != nil {
		return err
	}

	cutoffDay := utcMidnight(now.Add(-checkRetention))
	oldest, err := db.Table("checks").Min[*time.Time](ctx, "checked_at")
	if err != nil {
		return err
	}
	if oldest != nil {
		for day := utcMidnight(*oldest); day.Before(cutoffDay); day = day.AddDate(0, 0, 1) {
			if err := RollUpDay(ctx, day); err != nil {
				return err
			}
		}
	}

	return PruneChecksBefore(ctx, cutoffDay)
}

func utcMidnight(t time.Time) time.Time {
	t = t.UTC()

	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func RollUpDay(ctx context.Context, day time.Time) error {
	start := utcMidnight(day)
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
	return PruneChecksBefore(ctx, utcMidnight(date.Now(ctx).Add(-checkRetention)))
}

func PruneChecksBefore(ctx context.Context, cutoff time.Time) error {
	_, err := model.Query[models.Check]().
		WhereLt("checked_at", cutoff).
		Delete(ctx)

	return err
}

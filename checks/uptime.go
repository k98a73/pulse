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

// RollUpAndPrune tallies every day since the last tallied day, through yesterday,
// then deletes checks older than the retention window. Tallying first means a
// missed run is filled in on the next night, and no check is deleted uncounted.
func RollUpAndPrune(ctx context.Context) error {
	now := date.Now(ctx).UTC()
	yesterday := utcMidnight(now).AddDate(0, 0, -1)

	from, ok, err := firstDayToTally(ctx)
	if err != nil || !ok {
		return err
	}
	for day := from; !day.After(yesterday); day = day.AddDate(0, 0, 1) {
		if err := RollUpDay(ctx, day); err != nil {
			return err
		}
	}

	// Cut at a whole day: deleting part of a day would make a later re-tally undercount it.
	return pruneChecksBefore(ctx, utcMidnight(now.Add(-checkRetention)))
}

// firstDayToTally starts at the latest tallied day, which is re-tallied for safety. Days before it
// were tallied in order, so nothing earlier is missing.
func firstDayToTally(ctx context.Context) (time.Time, bool, error) {
	// FirstInto rather than Max[*time.Time]: the CodeQL Go extractor panics on generic method calls.
	var latest *time.Time
	if err := db.Table("uptime_daily").SelectRaw("max(date)").FirstInto(ctx, &latest); err != nil {
		return time.Time{}, false, err
	}
	if latest != nil {
		return utcMidnight(*latest), true, nil
	}

	var oldest *time.Time
	if err := db.Table("checks").SelectRaw("min(checked_at)").FirstInto(ctx, &oldest); err != nil {
		return time.Time{}, false, err
	}
	if oldest == nil {
		return time.Time{}, false, nil
	}

	return utcMidnight(*oldest), true, nil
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

func pruneChecksBefore(ctx context.Context, cutoff time.Time) error {
	_, err := model.Query[models.Check]().
		WhereLt("checked_at", cutoff).
		Delete(ctx)

	return err
}

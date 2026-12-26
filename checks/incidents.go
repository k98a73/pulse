package checks

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// One failed check is often a blip, so an incident opens only after this many failures in a row.
const failuresToOpenIncident = 2

// OpenIncidents returns the open incident of each monitor that has one.
func OpenIncidents(ctx context.Context, monitorIDs []int64) (map[int64]models.Incident, error) {
	incidents, err := model.Query[models.Incident]().
		WhereIn("monitor_id", monitorIDs).
		WhereNull("resolved_at").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	open := make(map[int64]models.Incident, len(incidents))
	for _, incident := range incidents {
		open[incident.MonitorID] = incident
	}

	return open, nil
}

// CloseIncident ends the open incident of a monitor whose target was changed.
// The new target has not recovered anything, so no MonitorRecovered fires.
func CloseIncident(ctx context.Context, monitorID int64) error {
	_, err := model.Query[models.Incident]().
		WhereEq("monitor_id", monitorID).
		WhereNull("resolved_at").
		Update(ctx, db.Values{"resolved_at": date.Now(ctx)})

	return err
}

// lockMonitor serializes the check results of one monitor, so a concurrent
// sweep cannot open a second incident for the same streak. It returns the row as
// it is now, since the probe may have run against settings that were edited since.
// found is false when the monitor was deleted.
func lockMonitor(ctx context.Context, monitorID int64) (monitor models.Monitor, found bool, err error) {
	monitors, err := model.Query[models.Monitor]().WhereEq("id", monitorID).LockForUpdate().Get(ctx)
	if err != nil || len(monitors) == 0 {
		return models.Monitor{}, false, err
	}

	return monitors[0], true, nil
}

// trackIncident runs in the same transaction as the check it judges, after lockMonitor.
// A paused monitor, or a check of a target it no longer has, is not judged.
func trackIncident(ctx context.Context, monitor models.Monitor, check models.Check) error {
	if monitor.IsPaused || check.Target == nil || *check.Target != monitor.Target {
		return nil
	}
	monitorID := monitor.ID
	open, err := OpenIncidents(ctx, []int64{monitorID})
	if err != nil {
		return err
	}
	incident, isOpen := open[monitorID]

	if check.Ok {
		if !isOpen {
			return nil
		}

		return resolveIncident(ctx, &incident, check)
	}
	if isOpen {
		return nil
	}

	return openIncident(ctx, monitor)
}

func openIncident(ctx context.Context, monitor models.Monitor) error {
	monitorID := monitor.ID
	streak, err := model.Query[models.Check]().
		WhereEq("monitor_id", monitorID).
		Latest("checked_at").
		OrderByDesc("id").
		Limit(failuresToOpenIncident).
		Get(ctx)
	if err != nil {
		return err
	}
	if !opensIncident(streak, monitor.Target, time.Duration(monitor.IntervalSeconds)*time.Second) {
		return nil
	}

	incident := models.Incident{MonitorID: monitorID, StartedAt: streak[len(streak)-1].CheckedAt}
	if err := model.Create(ctx, &incident); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.MonitorDown{MonitorID: monitorID, IncidentID: incident.ID})
}

// streak holds the newest checks first. A gap of more than two intervals, such
// as a pause, or a check of another target, breaks the streak, so failures on
// either side of it do not count together.
func opensIncident(streak []models.Check, target string, interval time.Duration) bool {
	if len(streak) < failuresToOpenIncident {
		return false
	}
	for i, check := range streak {
		if check.Ok {
			return false
		}
		if check.Target == nil || *check.Target != target {
			return false
		}
		if i+1 < len(streak) && check.CheckedAt.Sub(streak[i+1].CheckedAt) > 2*max(interval, time.Minute) {
			return false
		}
	}

	return true
}

func resolveIncident(ctx context.Context, incident *models.Incident, check models.Check) error {
	resolvedAt := check.CheckedAt
	if err := model.Update(ctx, incident, db.Values{"resolved_at": resolvedAt}); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.MonitorRecovered{MonitorID: incident.MonitorID, IncidentID: incident.ID})
}

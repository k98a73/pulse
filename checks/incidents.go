package checks

import (
	"context"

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

// trackIncident runs in the same transaction as the check it judges, so a
// concurrent sweep cannot open a second incident for the same streak.
func trackIncident(ctx context.Context, monitorID int64, check models.Check) error {
	// Locking the monitor serializes transitions for that monitor.
	if _, err := model.Query[models.Monitor]().WhereEq("id", monitorID).LockForUpdate().First(ctx); err != nil {
		return err
	}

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

	return openIncident(ctx, monitorID)
}

func openIncident(ctx context.Context, monitorID int64) error {
	streak, err := model.Query[models.Check]().
		WhereEq("monitor_id", monitorID).
		Latest("checked_at").
		OrderByDesc("id").
		Limit(failuresToOpenIncident).
		Get(ctx)
	if err != nil {
		return err
	}
	if !opensIncident(streak) {
		return nil
	}

	incident := models.Incident{MonitorID: monitorID, StartedAt: streak[len(streak)-1].CheckedAt}
	if err := model.Create(ctx, &incident); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.MonitorDown{MonitorID: monitorID, IncidentID: incident.ID})
}

// streak holds the newest checks first.
func opensIncident(streak []models.Check) bool {
	if len(streak) < failuresToOpenIncident {
		return false
	}
	for _, check := range streak {
		if check.Ok {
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

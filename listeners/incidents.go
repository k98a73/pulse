package listeners

import (
	"context"
	"log/slog"

	"app/events"
)

func LogMonitorDown(ctx context.Context, e events.MonitorDown) error {
	slog.InfoContext(ctx, "Monitor down", "monitor_id", e.MonitorID, "incident_id", e.IncidentID)

	return nil
}

func LogMonitorRecovered(ctx context.Context, e events.MonitorRecovered) error {
	slog.InfoContext(ctx, "Monitor recovered", "monitor_id", e.MonitorID, "incident_id", e.IncidentID)

	return nil
}

package listeners

import (
	"context"
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
	"app/models"
)

// NotifySlackMonitorDown posts once per incident start, since MonitorDown fires once per incident.
func NotifySlackMonitorDown(ctx context.Context, e events.MonitorDown) error {
	return notifySlack(ctx, e.MonitorID, "Down: %s")
}

// NotifySlackMonitorRecovered posts once per incident resolution.
func NotifySlackMonitorRecovered(ctx context.Context, e events.MonitorRecovered) error {
	return notifySlack(ctx, e.MonitorID, "Recovered: %s")
}

// notifySlack queues one message per Slack channel of the monitor's team.
func notifySlack(ctx context.Context, monitorID int64, format string) error {
	monitors, err := model.Query[models.Monitor]().WhereEq("id", monitorID).Get(ctx)
	if err != nil || len(monitors) == 0 {
		return err
	}
	monitor := monitors[0]

	channels, err := model.Query[models.NotificationChannel]().
		WhereEq("team_id", monitor.TeamID).
		WhereEq("type", models.NotificationChannelTypeSlack).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, channel := range channels {
		if _, err := queue.Dispatch(ctx, jobs.SendSlackNotification{
			ChannelID: channel.ID,
			Text:      fmt.Sprintf(format, monitor.Name),
		}); err != nil {
			return err
		}
	}

	return nil
}

package listeners

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
	"app/models"
)

// NotifySlackMonitorDown posts once per incident start, since MonitorDown fires once per incident.
func NotifySlackMonitorDown(ctx context.Context, e events.MonitorDown) error {
	return notifySlack(ctx, e.MonitorID, func(name string) string { return "Down: " + name })
}

func NotifySlackMonitorRecovered(ctx context.Context, e events.MonitorRecovered) error {
	return notifySlack(ctx, e.MonitorID, func(name string) string { return "Recovered: " + name })
}

func NotifySlackSSLExpiringSoon(ctx context.Context, e events.SSLExpiringSoon) error {
	return notifySlack(ctx, e.MonitorID, func(name string) string {
		return fmt.Sprintf("SSL 証明書の期限が近づいています (残り %d 日): %s", e.DaysLeft, name)
	})
}

func NotifySlackSSLCheckFailed(ctx context.Context, e events.SSLCheckFailed) error {
	reason := "接続失敗"
	if e.Expired {
		reason = "証明書の期限切れ"
	}

	return notifySlack(ctx, e.MonitorID, func(name string) string {
		return fmt.Sprintf("SSL Down (%s): %s", reason, name)
	})
}

func NotifySlackSSLCheckRecovered(ctx context.Context, e events.SSLCheckRecovered) error {
	return notifySlack(ctx, e.MonitorID, func(name string) string { return "SSL 回復: " + name })
}

func notifySlack(ctx context.Context, monitorID int64, text func(name string) string) error {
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

	// One failing channel must not stop the others from being notified.
	var errs []error
	for _, channel := range channels {
		if _, err := queue.Dispatch(ctx, jobs.SendSlackNotification{
			ChannelID: channel.ID,
			Text:      text(monitor.Name),
		}); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

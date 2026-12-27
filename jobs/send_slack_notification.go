package jobs

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
)

// SendSlackNotification posts an incident message to a Slack channel. The webhook
// URL is read when the job runs, so it stays out of the queue payload.
type SendSlackNotification struct {
	ChannelID int64
	Text      string
}

// Slack being briefly unavailable should not lose an incident notification.
func (SendSlackNotification) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

func (j SendSlackNotification) Handle(ctx context.Context) error {
	channels, err := model.Query[models.NotificationChannel]().WhereEq("id", j.ChannelID).Get(ctx)
	if err != nil {
		return err
	}
	if len(channels) == 0 {
		return nil
	}

	target := channels[0].Target
	// The webhook URL is a secret, so RedactURL keeps it out of debug logs and errors.
	res, err := httpclient.RedactURL().JSON(map[string]string{"text": j.Text}).Post(ctx, target)
	if err != nil {
		return fmt.Errorf("slack webhook request failed: %w", err)
	}
	if res.Failed() {
		return fmt.Errorf("slack webhook answered with status %d", res.Status)
	}

	return nil
}

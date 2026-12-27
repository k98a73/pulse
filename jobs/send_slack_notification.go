package jobs

import (
	"context"
	"fmt"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

// SendSlackNotification posts an incident message to a Slack channel. The webhook
// URL is read when the job runs, so it stays out of the queue payload.
type SendSlackNotification struct {
	ChannelID int64
	Text      string
}

func (j SendSlackNotification) Handle(ctx context.Context) error {
	channels, err := model.Query[models.NotificationChannel]().WhereEq("id", j.ChannelID).Get(ctx)
	if err != nil {
		return err
	}
	if len(channels) == 0 {
		return nil
	}

	res, err := httpclient.JSON(map[string]string{"text": j.Text}).Post(ctx, channels[0].Target)
	if err != nil {
		return err
	}
	if res.Failed() {
		return fmt.Errorf("slack webhook answered with status %d", res.Status)
	}

	return nil
}

package rules

import (
	"context"
	"net/url"
	"strings"

	"go.laravel.com/validation"
)

// SlackWebhookURL accepts only Slack Incoming Webhook URLs, so a channel cannot
// make the queue worker post to an arbitrary host.
type SlackWebhookURL struct{}

func (SlackWebhookURL) Validate(_ context.Context, field validation.Field) error {
	target, err := url.Parse(field.String())
	if err == nil && target.Scheme == "https" && target.User == nil && target.Host == "hooks.slack.com" && strings.HasPrefix(target.Path, "/services/") {
		return nil
	}

	return field.Fail("The :attribute field must be a Slack Incoming Webhook URL.")
}

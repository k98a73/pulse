package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

const slackWebhook = "https://hooks.slack.com/services/T000/B000/xyz"

func slackChannelForm(overrides map[string]string) url.Values {
	form := url.Values{
		"type":   {"slack"},
		"target": {slackWebhook},
	}
	for key, value := range overrides {
		form.Set(key, value)
	}
	return form
}

func TestGuestsAreRedirectedFromNotificationChannelsToLogin(t *testing.T) {
	// Given: a guest with no logged-in user.
	client := tests.New(t)

	// When: they request the notifications page.
	// Then: they are redirected to the login page.
	client.Get("/notification-channels").AssertRedirect("/login")
}

func TestUsersCanAddASlackChannelToTheirTeam(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit a Slack webhook URL.
	// Then: the channel is saved against their team.
	client.ActingAs(&user).
		Post("/notification-channels", slackChannelForm(nil)).
		AssertRedirectToRoute("notification-channels.index")

	client.AssertDatabaseHas("notification_channels", db.Values{
		"team_id": user.TeamID,
		"type":    "slack",
		"target":  slackWebhook,
	})
}

func TestNotificationChannelValidationRejectsNonSlackWebhookTargets(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit targets that are not Slack Incoming Webhook URLs.
	// Then: each one is rejected, and nothing is saved.
	targets := []string{
		"http://hooks.slack.com/services/T000/B000/xyz",
		"https://example.com/services/T000/B000/xyz",
		"https://hooks.slack.com/api/chat.postMessage",
		"https://user@hooks.slack.com/services/T000/B000/xyz",
		"not-a-url",
		"",
	}
	for _, target := range targets {
		client.ActingAs(&user).From("/notification-channels").
			Post("/notification-channels", slackChannelForm(map[string]string{"target": target})).
			AssertRedirectBack().
			AssertInvalid("target")
	}

	// Then: nothing was saved.
	client.AssertDatabaseCount("notification_channels", 0)
}

func TestNotificationChannelValidationRejectsUnknownTypes(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit a channel type that is not supported.
	// Then: the type is rejected, and nothing is saved.
	client.ActingAs(&user).From("/notification-channels").
		Post("/notification-channels", slackChannelForm(map[string]string{"type": "sms"})).
		AssertRedirectBack().
		AssertInvalid("type")

	client.AssertDatabaseCount("notification_channels", 0)
}

func TestUsersCanDeleteTheirSlackChannel(t *testing.T) {
	// Given: a logged-in user with a Slack channel.
	client := tests.New(t)
	user := client.Create(factories.User)
	channel := client.Create(factories.NotificationChannel.For(*user.Team, "team"))

	// When: they delete it.
	// Then: the channel is gone.
	client.ActingAs(&user).
		Delete(client.Route("notification-channels.destroy", "channel", &channel)).
		AssertRedirectToRoute("notification-channels.index")

	client.AssertModelMissing(&channel)
}

func TestUsersCannotDeleteAnotherTeamsSlackChannel(t *testing.T) {
	// Given: a logged-in user and a Slack channel that belongs to another team.
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.Team)
	channel := client.Create(factories.NotificationChannel.For(other, "team"))

	// When: they try to delete it.
	// Then: the request is answered 404 and the channel is kept.
	client.ActingAs(&user).
		Delete(client.Route("notification-channels.destroy", "channel", &channel)).
		AssertNotFound()

	client.AssertModelExists(&channel)
}

func TestNotificationChannelsPageListsOnlyTheUsersOwnChannels(t *testing.T) {
	// Given: a logged-in user with a channel, and another team's channel.
	client := tests.New(t)
	user := client.Create(factories.User)
	own := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	other := client.Create(factories.Team)
	client.Create(factories.NotificationChannel.For(other, "team"))

	// When: they open the notifications page.
	// Then: only their own channel is listed, and the webhook URL is not sent to the page.
	client.ActingAs(&user).Get("/notification-channels").
		AssertOK().
		AssertInertia("NotificationChannels/Index").
		AssertProp("channels.0.id", own.ID).
		AssertPropMissing("channels.0.target").
		AssertPropMissing("channels.1")
}

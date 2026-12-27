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
	client := tests.New(t)

	client.Get("/notification-channels").AssertRedirect("/login")
}

func TestUsersCanAddASlackChannelToTheirTeam(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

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
	client := tests.New(t)
	user := client.Create(factories.User)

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

	client.AssertDatabaseCount("notification_channels", 0)
}

func TestNotificationChannelValidationRejectsUnknownTypes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/notification-channels").
		Post("/notification-channels", slackChannelForm(map[string]string{"type": "sms"})).
		AssertRedirectBack().
		AssertInvalid("type")

	client.AssertDatabaseCount("notification_channels", 0)
}

func TestUsersCanDeleteTheirSlackChannel(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	channel := client.Create(factories.NotificationChannel.For(*user.Team, "team"))

	client.ActingAs(&user).
		Delete(client.Route("notification-channels.destroy", "channel", &channel)).
		AssertRedirectToRoute("notification-channels.index")

	client.AssertModelMissing(&channel)
}

func TestUsersCannotDeleteAnotherTeamsSlackChannel(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.Team)
	channel := client.Create(factories.NotificationChannel.For(other, "team"))

	client.ActingAs(&user).
		Delete(client.Route("notification-channels.destroy", "channel", &channel)).
		AssertNotFound()

	client.AssertModelExists(&channel)
}

func TestNotificationChannelsPageListsOnlyTheUsersOwnChannels(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	own := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	other := client.Create(factories.Team)
	client.Create(factories.NotificationChannel.For(other, "team"))

	client.ActingAs(&user).Get("/notification-channels").
		AssertOK().
		AssertInertia("NotificationChannels/Index").
		AssertProp("channels.0.id", own.ID).
		AssertPropMissing("channels.0.target").
		AssertPropMissing("channels.1")
}

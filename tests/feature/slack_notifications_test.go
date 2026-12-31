package feature_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/listeners"
	"app/tests"
)

func TestMonitorDownQueuesOneSlackMessagePerTeamChannel(t *testing.T) {
	// Given: a team with two Slack channels and a monitor, and another team's channel.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	first := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	second := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	client.Create(factories.NotificationChannel)
	queued := queuetest.New(client)

	// When: the monitor's incident opens.
	err := listeners.NotifySlackMonitorDown(client.Context(), events.MonitorDown{MonitorID: monitor.ID, IncidentID: 1})

	// Then: each of the team's channels gets one message naming the monitor as down.
	if err != nil {
		t.Fatalf("listener returned an error: %v", err)
	}
	queued.AssertPushedTimes[jobs.SendSlackNotification](2)
	queued.AssertPushed[jobs.SendSlackNotification](func(job queuetest.Job[jobs.SendSlackNotification]) bool {
		return job.Job.ChannelID == first.ID && job.Job.Text == "Down: "+monitor.Name
	})
	queued.AssertPushed[jobs.SendSlackNotification](func(job queuetest.Job[jobs.SendSlackNotification]) bool {
		return job.Job.ChannelID == second.ID && job.Job.Text == "Down: "+monitor.Name
	})
}

func TestMonitorRecoveredQueuesOneSlackMessagePerTeamChannel(t *testing.T) {
	// Given: a team with a Slack channel and a monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	channel := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	queued := queuetest.New(client)

	// When: the monitor's incident resolves.
	err := listeners.NotifySlackMonitorRecovered(client.Context(), events.MonitorRecovered{MonitorID: monitor.ID, IncidentID: 1})

	// Then: the channel gets one message naming the monitor as recovered.
	if err != nil {
		t.Fatalf("listener returned an error: %v", err)
	}
	queued.AssertPushedTimes[jobs.SendSlackNotification](1)
	queued.AssertPushed[jobs.SendSlackNotification](func(job queuetest.Job[jobs.SendSlackNotification]) bool {
		return job.Job.ChannelID == channel.ID && job.Job.Text == "Recovered: "+monitor.Name
	})
}

func TestIncidentNotificationsSkipTeamsWithoutChannels(t *testing.T) {
	// Given: a monitor whose team has no notification channels, and another team's channel.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	client.Create(factories.NotificationChannel)
	queued := queuetest.New(client)

	// When: the incident opens and then resolves.
	downErr := listeners.NotifySlackMonitorDown(client.Context(), events.MonitorDown{MonitorID: monitor.ID})
	recoveredErr := listeners.NotifySlackMonitorRecovered(client.Context(), events.MonitorRecovered{MonitorID: monitor.ID})

	// Then: nothing is queued and neither listener fails.
	if downErr != nil || recoveredErr != nil {
		t.Fatalf("listeners returned errors: down=%v recovered=%v", downErr, recoveredErr)
	}
	queued.AssertNothingPushed()
}

func TestIncidentNotificationsIgnoreAMonitorThatNoLongerExists(t *testing.T) {
	// Given: no monitor with the given ID.
	client := tests.New(t)
	queued := queuetest.New(client)

	// When: an incident notification refers to that monitor.
	err := listeners.NotifySlackMonitorDown(client.Context(), events.MonitorDown{MonitorID: 999})

	// Then: nothing is queued and the listener does not fail.
	if err != nil {
		t.Fatalf("listener returned an error: %v", err)
	}
	queued.AssertNothingPushed()
}

func TestSendSlackNotificationPostsTheTextAsJSONToTheWebhook(t *testing.T) {
	// Given: a Slack channel and a faked Slack webhook that accepts posts.
	client := tests.New(t)
	channel := client.Create(factories.NotificationChannel)
	slack := httpclienttest.New(client).Respond(channel.Target, httpclienttest.Status(http.StatusOK))

	// When: the job runs.
	err := jobs.SendSlackNotification{ChannelID: channel.ID, Text: "Down: Production site"}.Handle(client.Context())

	// Then: the webhook got one POST whose JSON body carries the text.
	if err != nil {
		t.Fatalf("job returned an error: %v", err)
	}
	slack.AssertSentCount(1)
	slack.AssertSent(func(req *httpclienttest.Request) bool {
		var body map[string]string
		if err := json.Unmarshal(req.Body, &body); err != nil {
			return false
		}

		return req.Method == "POST" && req.URL == channel.Target && body["text"] == "Down: Production site"
	})
}

func TestSendSlackNotificationReportsAWebhookFailureSoTheQueueRetries(t *testing.T) {
	// Given: a Slack channel whose webhook answers 500.
	client := tests.New(t)
	channel := client.Create(factories.NotificationChannel)
	httpclienttest.New(client).Respond(channel.Target, httpclienttest.Status(http.StatusInternalServerError))

	// When: the job runs.
	err := jobs.SendSlackNotification{ChannelID: channel.ID, Text: "Down: Production site"}.Handle(client.Context())

	// Then: the job returns an error that names the status.
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("got error %v, want an error naming status 500", err)
	}
}

func TestSendSlackNotificationReportsAConnectionFailure(t *testing.T) {
	// Given: a Slack channel whose webhook cannot be reached.
	client := tests.New(t)
	channel := client.Create(factories.NotificationChannel)
	httpclienttest.New(client).Respond(channel.Target, httpclienttest.FailedConnection())

	// When: the job runs.
	err := jobs.SendSlackNotification{ChannelID: channel.ID, Text: "Down: Production site"}.Handle(client.Context())

	// Then: the job returns the connection error, without the secret webhook URL.
	if err == nil {
		t.Fatal("job succeeded, want a connection error")
	}
	if strings.Contains(err.Error(), channel.Target) {
		t.Fatalf("error leaks the webhook URL: %v", err)
	}
}

func TestSendSlackNotificationSkipsAChannelDeletedAfterQueueing(t *testing.T) {
	// Given: a Slack channel that has since been deleted.
	client := tests.New(t)
	slack := httpclienttest.New(client)

	// When: the job runs for that channel.
	err := jobs.SendSlackNotification{ChannelID: 999, Text: "Down: Production site"}.Handle(client.Context())

	// Then: nothing is sent and the job succeeds.
	if err != nil {
		t.Fatalf("job returned an error: %v", err)
	}
	slack.AssertNothingSent()
}

func TestSendSlackNotificationIsRetriedAfterAFailure(t *testing.T) {
	options := jobs.SendSlackNotification{}.JobOptions()

	if options.Tries < 2 {
		t.Fatalf("expected at least 2 attempts, got %d", options.Tries)
	}
}

func TestSSLCheckFailedQueuesAConnectionFailureMessage(t *testing.T) {
	// Given: a team with a Slack channel and an ssl monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	channel := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	queued := queuetest.New(client)

	// When: the ssl check fails to connect.
	err := listeners.NotifySlackSSLCheckFailed(client.Context(), events.SSLCheckFailed{MonitorID: monitor.ID, TeamID: monitor.TeamID})

	// Then: the channel gets one message naming the monitor and the connection failure.
	if err != nil {
		t.Fatalf("listener returned an error: %v", err)
	}
	queued.AssertPushedTimes[jobs.SendSlackNotification](1)
	queued.AssertPushed[jobs.SendSlackNotification](func(job queuetest.Job[jobs.SendSlackNotification]) bool {
		return job.Job.ChannelID == channel.ID && job.Job.Text == "SSL Down (接続失敗): "+monitor.Name
	})
}

func TestSSLCheckFailedQueuesAnExpiredCertificateMessage(t *testing.T) {
	// Given: a team with a Slack channel and an ssl monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	channel := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	queued := queuetest.New(client)

	// When: the ssl check fails because the certificate expired.
	err := listeners.NotifySlackSSLCheckFailed(client.Context(), events.SSLCheckFailed{MonitorID: monitor.ID, TeamID: monitor.TeamID, Expired: true})

	// Then: the channel gets one message naming the monitor and the expired certificate.
	if err != nil {
		t.Fatalf("listener returned an error: %v", err)
	}
	queued.AssertPushedTimes[jobs.SendSlackNotification](1)
	queued.AssertPushed[jobs.SendSlackNotification](func(job queuetest.Job[jobs.SendSlackNotification]) bool {
		return job.Job.ChannelID == channel.ID && job.Job.Text == "SSL Down (証明書の期限切れ): "+monitor.Name
	})
}

func TestSSLCheckRecoveredQueuesARecoveryMessage(t *testing.T) {
	// Given: a team with a Slack channel and an ssl monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	channel := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	queued := queuetest.New(client)

	// When: the ssl check passes again after failing.
	err := listeners.NotifySlackSSLCheckRecovered(client.Context(), events.SSLCheckRecovered{MonitorID: monitor.ID, TeamID: monitor.TeamID})

	// Then: the channel gets one message naming the monitor as recovered.
	if err != nil {
		t.Fatalf("listener returned an error: %v", err)
	}
	queued.AssertPushedTimes[jobs.SendSlackNotification](1)
	queued.AssertPushed[jobs.SendSlackNotification](func(job queuetest.Job[jobs.SendSlackNotification]) bool {
		return job.Job.ChannelID == channel.ID && job.Job.Text == "SSL 回復: "+monitor.Name
	})
}

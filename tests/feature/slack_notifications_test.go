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
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	first := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	second := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	client.Create(factories.NotificationChannel)
	queued := queuetest.New(client)

	err := listeners.NotifySlackMonitorDown(client.Context(), events.MonitorDown{MonitorID: monitor.ID, IncidentID: 1})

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
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	channel := client.Create(factories.NotificationChannel.For(*user.Team, "team"))
	queued := queuetest.New(client)

	err := listeners.NotifySlackMonitorRecovered(client.Context(), events.MonitorRecovered{MonitorID: monitor.ID, IncidentID: 1})

	if err != nil {
		t.Fatalf("listener returned an error: %v", err)
	}
	queued.AssertPushedTimes[jobs.SendSlackNotification](1)
	queued.AssertPushed[jobs.SendSlackNotification](func(job queuetest.Job[jobs.SendSlackNotification]) bool {
		return job.Job.ChannelID == channel.ID && job.Job.Text == "Recovered: "+monitor.Name
	})
}

func TestIncidentNotificationsSkipTeamsWithoutChannels(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	client.Create(factories.NotificationChannel)
	queued := queuetest.New(client)

	downErr := listeners.NotifySlackMonitorDown(client.Context(), events.MonitorDown{MonitorID: monitor.ID})
	recoveredErr := listeners.NotifySlackMonitorRecovered(client.Context(), events.MonitorRecovered{MonitorID: monitor.ID})

	if downErr != nil || recoveredErr != nil {
		t.Fatalf("listeners returned errors: down=%v recovered=%v", downErr, recoveredErr)
	}
	queued.AssertNothingPushed()
}

func TestIncidentNotificationsIgnoreAMonitorThatNoLongerExists(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	err := listeners.NotifySlackMonitorDown(client.Context(), events.MonitorDown{MonitorID: 999})

	if err != nil {
		t.Fatalf("listener returned an error: %v", err)
	}
	queued.AssertNothingPushed()
}

func TestSendSlackNotificationPostsTheTextAsJSONToTheWebhook(t *testing.T) {
	client := tests.New(t)
	channel := client.Create(factories.NotificationChannel)
	slack := httpclienttest.New(client).Respond(channel.Target, httpclienttest.Status(http.StatusOK))

	err := jobs.SendSlackNotification{ChannelID: channel.ID, Text: "Down: Production site"}.Handle(client.Context())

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
	client := tests.New(t)
	channel := client.Create(factories.NotificationChannel)
	httpclienttest.New(client).Respond(channel.Target, httpclienttest.Status(http.StatusInternalServerError))

	err := jobs.SendSlackNotification{ChannelID: channel.ID, Text: "Down: Production site"}.Handle(client.Context())

	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("got error %v, want an error naming status 500", err)
	}
}

func TestSendSlackNotificationReportsAConnectionFailure(t *testing.T) {
	client := tests.New(t)
	channel := client.Create(factories.NotificationChannel)
	httpclienttest.New(client).Respond(channel.Target, httpclienttest.FailedConnection())

	err := jobs.SendSlackNotification{ChannelID: channel.ID, Text: "Down: Production site"}.Handle(client.Context())

	if err == nil {
		t.Fatal("job succeeded, want a connection error")
	}
}

func TestSendSlackNotificationSkipsAChannelDeletedAfterQueueing(t *testing.T) {
	client := tests.New(t)
	slack := httpclienttest.New(client)

	err := jobs.SendSlackNotification{ChannelID: 999, Text: "Down: Production site"}.Handle(client.Context())

	if err != nil {
		t.Fatalf("job returned an error: %v", err)
	}
	slack.AssertNothingSent()
}

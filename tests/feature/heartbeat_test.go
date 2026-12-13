package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/jobs"
	"app/tests"
)

func TestPingHeartbeatSendsAGetToTheConfiguredURL(t *testing.T) {
	// Given: a faked HTTP client.
	client := tests.New(t)
	pings := httpclienttest.New(client)

	// When: the heartbeat action runs with a ping URL.
	actions.PingHeartbeat(client.Context(), "https://hc-ping.com/scheduler-uuid")

	// Then: the ping URL was requested.
	pings.AssertSentCount(1)
	pings.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "GET" && req.URL == "https://hc-ping.com/scheduler-uuid"
	})
}

func TestPingHeartbeatDoesNothingWithoutAURL(t *testing.T) {
	// Given: a faked HTTP client.
	client := tests.New(t)
	pings := httpclienttest.New(client)

	// When: the heartbeat action runs with an empty URL, as in local development.
	actions.PingHeartbeat(client.Context(), "")

	// Then: no request is sent.
	pings.AssertNothingSent()
}

func TestPingQueueHeartbeatJobPingsTheQueueCheckURL(t *testing.T) {
	// Given: the queue heartbeat ping URL is configured.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"HEALTHCHECKS_QUEUE_PING_URL": "https://hc-ping.com/queue-uuid",
	}))
	pings := httpclienttest.New(client)

	// When: a worker processes the heartbeat job.
	err := jobs.PingQueueHeartbeat{}.Handle(client.Context())

	// Then: the queue's ping URL was requested and the job succeeded.
	if err != nil {
		t.Fatalf("job returned an error: %v", err)
	}
	pings.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://hc-ping.com/queue-uuid"
	})
}

func TestPingQueueHeartbeatJobSucceedsWhenThePingFails(t *testing.T) {
	// Given: the ping endpoint cannot be reached.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"HEALTHCHECKS_QUEUE_PING_URL": "https://hc-ping.com/queue-uuid",
	}))
	httpclienttest.New(client).Respond("*", httpclienttest.FailedConnection())

	// When: a worker processes the heartbeat job.
	// Then: the job still succeeds, since silence at the receiver is the alert signal itself.
	err := jobs.PingQueueHeartbeat{}.Handle(client.Context())

	if err != nil {
		t.Fatalf("job returned an error: %v", err)
	}
}

package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"app/checks"
	"app/models"
	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/events"
	"app/tests"
)

func TestRunDueChecksBroadcastsTheResultToTheMonitorsTeam(t *testing.T) {
	// Given: a due monitor on a healthy endpoint, with broadcasts recorded.
	client := tests.New(t).FreezeSecond()
	broadcasts := broadcasttest.New(client)
	server := serve(t, http.StatusOK, "ok")
	monitor := dueMonitor(client, server.URL)

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the team's channel receives the monitor's ok result.
	broadcasts.AssertBroadcasted(func(event events.MonitorChecked, b broadcasttest.Broadcast) bool {
		return event.MonitorID == monitor.ID &&
			event.Ok &&
			b.Channels[0] == broadcast.Private(fmt.Sprintf("teams.%d", monitor.TeamID))
	})
}

func TestRunDueChecksBroadcastsAFailedCheck(t *testing.T) {
	// Given: a due monitor on an endpoint that answers with an unexpected status.
	client := tests.New(t).FreezeSecond()
	broadcasts := broadcasttest.New(client)
	server := serve(t, http.StatusInternalServerError, "boom")
	monitor := dueMonitor(client, server.URL)

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the broadcast reports the monitor as down.
	broadcasts.AssertBroadcasted(func(event events.MonitorChecked, _ broadcasttest.Broadcast) bool {
		return event.MonitorID == monitor.ID && !event.Ok
	})
}

// refusingConnection stands in for a Reverb server that rejects every publish.
type refusingConnection struct{}

var errReverbDown = errors.New("reverb is down")

func (refusingConnection) Publish(context.Context, broadcast.Message) error {
	return errReverbDown
}

func TestRunDueChecksSurvivesAFailedBroadcast(t *testing.T) {
	// Given: two due monitors, and a broadcaster whose connection refuses every message.
	client := tests.New(t).FreezeSecond()
	broadcast.From(client.Context()).Fake(refusingConnection{})
	server := serve(t, http.StatusOK, "ok")
	monitors := []models.Monitor{dueMonitor(client, server.URL), dueMonitor(client, server.URL)}

	// When: the sweep runs.
	// Then: it succeeds, every result is saved, and the failed broadcasts are reported.
	runDueChecks(t, client)

	for _, monitor := range monitors {
		if found := monitorChecks(t, client, monitor); len(found) != 1 || !found[0].Ok {
			t.Errorf("expected one ok check for monitor %d, got %+v", monitor.ID, found)
		}
	}
	client.AssertReported(errReverbDown)
}

func TestRunDueChecksReportsNothingWhenEveryBroadcastGoesOut(t *testing.T) {
	// Given: a due monitor on a healthy endpoint, and a broadcaster that accepts every message.
	client := tests.New(t).FreezeSecond()
	broadcasttest.New(client)
	server := serve(t, http.StatusOK, "ok")
	dueMonitor(client, server.URL)

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the sweep reports no error.
	client.AssertNothingReported()
}

func TestRunDueChecksDoesNotCountBroadcastsOfMonitorsItDidNotStart(t *testing.T) {
	// Given: a due monitor, and a broadcaster that refuses every message, but a sweep whose budget is already spent.
	client := tests.New(t).FreezeSecond()
	broadcast.From(client.Context()).Fake(refusingConnection{})
	server := serve(t, http.StatusOK, "ok")
	dueMonitor(client, server.URL)

	// When: the sweep runs with no budget left.
	if err := checks.RunDueChecksWithBudget(client.Context(), http.DefaultTransport, testDialer, 0); err != nil {
		t.Fatal(err)
	}

	// Then: the monitor was not started, so no failed broadcast is reported.
	client.AssertNothingReported()
}

func TestRunDueChecksBroadcastsWithoutTheDatabaseQueue(t *testing.T) {
	// Given: a due monitor on a healthy endpoint, a database queue, and broadcasts recorded.
	client := tests.New(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"})).FreezeSecond()
	broadcasts := broadcasttest.New(client)
	server := serve(t, http.StatusOK, "ok")
	dueMonitor(client, server.URL)

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the result is published at once rather than queued for the once-a-minute drain.
	found := broadcasts.Broadcasted[events.MonitorChecked]()
	if len(found) != 1 || found[0].Queued {
		t.Fatalf("broadcasts = %+v, want one published immediately", found)
	}
}

// stalledConnection stands in for a Pusher server that does not answer until the publish is cancelled.
type stalledConnection struct{}

func (stalledConnection) Publish(ctx context.Context, _ broadcast.Message) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Minute):
		return errors.New("publish was never cancelled")
	}
}

func TestRunDueChecksGivesUpOnAStalledBroadcast(t *testing.T) {
	// Given: a due monitor on a healthy endpoint, and a broadcaster that never answers.
	client := tests.New(t).FreezeSecond()
	broadcast.From(client.Context()).Fake(stalledConnection{})
	server := serve(t, http.StatusOK, "ok")
	monitor := dueMonitor(client, server.URL)

	// When: the sweep runs.
	// Then: the check is still saved, and the stalled broadcast is reported after a bounded wait.
	runDueChecks(t, client)

	if found := monitorChecks(t, client, monitor); len(found) != 1 || !found[0].Ok {
		t.Errorf("expected one ok check for monitor %d, got %+v", monitor.ID, found)
	}
	client.AssertReported(context.DeadlineExceeded)
}

func TestRunDueChecksEndsOnTimeWhenReverbIsUnresponsive(t *testing.T) {
	// Given: a due monitor on a healthy endpoint, and a Reverb server that accepts a publish and never answers.
	release := make(chan struct{})
	reverb := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(reverb.Close)
	t.Cleanup(func() { close(release) })
	port := reverb.Listener.Addr().(*net.TCPAddr).Port

	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test-app",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
		"REVERB_HOST":          "127.0.0.1",
		"REVERB_PORT":          strconv.Itoa(port),
		"REVERB_SCHEME":        "http",
	})).FreezeSecond()
	server := serve(t, http.StatusOK, "ok")
	monitor := dueMonitor(client, server.URL)

	// When: the sweep runs.
	// Then: it ends after the publish timeout, not the framework default, and the check is still saved.
	started := time.Now()
	runDueChecks(t, client)
	if elapsed := time.Since(started); elapsed >= 5*time.Second {
		t.Errorf("sweep took %s, want it to end at the 2s publish timeout", elapsed)
	}

	if found := monitorChecks(t, client, monitor); len(found) != 1 || !found[0].Ok {
		t.Errorf("expected one ok check for monitor %d, got %+v", monitor.ID, found)
	}
	client.AssertReported(context.DeadlineExceeded)
}

func TestReverbConnectionCapsEachPublishAtTwoSeconds(t *testing.T) {
	// Given: the app configured with its default broadcast settings.
	client := tests.New(t)

	// When: the reverb connection's configuration is read.
	timeout := config.From(client.Context()).Broadcasting.Connections["reverb"].Timeout

	// Then: each publish is capped at the 2s timeout, not the framework's 10s default.
	if timeout != 2*time.Second {
		t.Errorf("reverb publish timeout = %s, want 2s", timeout)
	}
}

func TestTeamMemberMaySubscribeToTheirTeamChannel(t *testing.T) {
	// Given: a user signed in to their team, on a Reverb connection that can authorize subscriptions.
	client := tests.New(t, reverbConnection())
	user := client.Create(factories.User)

	// When: they ask to subscribe to their own team's private channel.
	form := url.Values{"channel_name": {fmt.Sprintf("private-teams.%d", user.TeamID)}, "socket_id": {"1.2"}}

	// Then: the subscription is authorized.
	client.ActingAs(&user).Post("/broadcasting/auth", form).AssertOK()
}

func TestOtherTeamsCannotSubscribeToATeamChannel(t *testing.T) {
	// Given: a user and a second team whose channel they try to follow, on a Reverb connection.
	client := tests.New(t, reverbConnection())
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	// When: they subscribe to the other team's private channel.
	form := url.Values{"channel_name": {fmt.Sprintf("private-teams.%d", other.TeamID)}, "socket_id": {"1.2"}}

	// Then: the subscription is refused.
	client.ActingAs(&user).Post("/broadcasting/auth", form).AssertForbidden()
}

// Only a Reverb connection signs subscriptions, so the authorization tests opt into it.
func reverbConnection() laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test-app",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	})
}

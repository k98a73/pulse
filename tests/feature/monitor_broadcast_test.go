package feature_test

import (
	"bytes"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"app/models"
	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/factory"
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

func TestRunDueChecksSurvivesAFailedBroadcast(t *testing.T) {
	// Given: two due monitors, and a Reverb server that refuses every connection.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	listener.Close()
	client := tests.New(t, reverbConnection(), laraveltest.Env(map[string]string{
		"REVERB_HOST": host,
		"REVERB_PORT": port,
	})).FreezeSecond()
	server := serve(t, http.StatusOK, "ok")
	monitors := []models.Monitor{dueMonitor(client, server.URL), dueMonitor(client, server.URL)}
	logs := captureLogs(t)

	// When: the sweep runs.
	// Then: it succeeds despite the failed broadcasts.
	runDueChecks(t, client)

	// Then: every monitor's result is saved and its broadcast failure is logged as a warning.
	for _, monitor := range monitors {
		if found := monitorChecks(t, client, monitor); len(found) != 1 || !found[0].Ok {
			t.Errorf("expected one ok check for monitor %d, got %+v", monitor.ID, found)
		}
		warning := fmt.Sprintf(`level=WARN msg="Monitor check broadcast failed." monitor_id=%d error=`, monitor.ID)
		if !strings.Contains(logs.String(), warning) {
			t.Errorf("expected %q in the logs, got:\n%s", warning, logs.String())
		}
	}
	if !strings.Contains(logs.String(), "connection refused") {
		t.Errorf("expected the connection error in the logs, got:\n%s", logs.String())
	}
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()

	// slog.SetDefault also redirects the log package, and restoring slog alone does not undo that.
	previous, writer, flags := slog.Default(), log.Writer(), log.Flags()
	t.Cleanup(func() {
		slog.SetDefault(previous)
		log.SetOutput(writer)
		log.SetFlags(flags)
	})
	logs := &bytes.Buffer{}
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, nil)))

	return logs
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

func TestMonitorIndexShowsTheLatestCheckStatus(t *testing.T) {
	// Given: a monitor whose latest check failed, and one that has never been checked.
	client := tests.New(t)
	user := client.Create(factories.User)
	down := client.Create(factories.Monitor.For(*user.Team, "team"))
	client.Create(factories.Check.For(down, "monitor").State(func(_ *factory.Faker, c *models.Check) {
		c.Ok = true
		c.CheckedAt = client.Now().Add(-time.Hour)
	}))
	client.Create(factories.Check.For(down, "monitor").State(func(_ *factory.Faker, c *models.Check) {
		c.Ok = false
		c.CheckedAt = client.Now()
	}))
	unchecked := client.Create(factories.Monitor.For(*user.Team, "team"))

	// When: the team opens the monitor list.
	// Then: the down monitor reports false and the unchecked one reports no status.
	client.ActingAs(&user).GetRoute("monitors.index").
		AssertOK().
		AssertInertia("Monitors/Index").
		AssertProp("monitors.0.id", unchecked.ID).
		AssertProp("monitors.0.last_check_ok", nil).
		AssertProp("monitors.1.id", down.ID).
		AssertProp("monitors.1.last_check_ok", false)
}

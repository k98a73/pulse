package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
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

package feature_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/checks"
	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func sweep(t *testing.T, client *laraveltest.Client, monitor models.Monitor, target string) {
	t.Helper()

	if _, err := db.Table("monitors").WhereEq("id", monitor.ID).Update(client.Context(), db.Values{
		"target":        target,
		"next_check_at": client.Now().Add(-time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	runDueChecks(t, client)
}

func incidentsOf(t *testing.T, client *laraveltest.Client, monitor models.Monitor) []models.Incident {
	t.Helper()

	found, err := model.Query[models.Incident]().
		WhereEq("monitor_id", monitor.ID).
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return found
}

func TestASingleFailureOpensNoIncident(t *testing.T) {
	// Given: a monitor whose endpoint fails.
	client := tests.New(t).FreezeSecond()
	down := serve(t, http.StatusInternalServerError, "")
	monitor := dueMonitor(client, down.URL)
	dispatched := eventtest.New(client)

	// When: one check runs.
	runDueChecks(t, client)

	// Then: no incident opens and no MonitorDown fires.
	if found := incidentsOf(t, client, monitor); len(found) != 0 {
		t.Fatalf("got %d incidents, want 0", len(found))
	}
	dispatched.AssertNotDispatched[events.MonitorDown]()
}

func TestTwoConsecutiveFailuresOpenAnIncidentAndDispatchMonitorDown(t *testing.T) {
	// Given: a monitor whose endpoint fails.
	client := tests.New(t).FreezeSecond()
	down := serve(t, http.StatusInternalServerError, "")
	monitor := dueMonitor(client, down.URL)
	dispatched := eventtest.New(client)

	// When: two checks in a row fail.
	runDueChecks(t, client)
	sweep(t, client, monitor, down.URL)

	// Then: one open incident starts at the first failure and MonitorDown fires once.
	found := incidentsOf(t, client, monitor)
	if len(found) != 1 {
		t.Fatalf("got %d incidents, want 1", len(found))
	}
	if found[0].ResolvedAt != nil {
		t.Fatal("new incident should be open")
	}
	dispatched.AssertDispatchedTimes[events.MonitorDown](1)
	dispatched.AssertDispatched(func(e events.MonitorDown) bool {
		return e.MonitorID == monitor.ID && e.IncidentID == found[0].ID
	})
}

func TestAFailureBetweenSuccessesOpensNoIncident(t *testing.T) {
	// Given: a monitor that flaps: ok, fail, ok.
	client := tests.New(t).FreezeSecond()
	up := serve(t, http.StatusOK, "ok")
	down := serve(t, http.StatusInternalServerError, "")
	monitor := dueMonitor(client, up.URL)
	dispatched := eventtest.New(client)

	// When: the single failure is followed by a success.
	runDueChecks(t, client)
	sweep(t, client, monitor, down.URL)
	sweep(t, client, monitor, up.URL)

	// Then: no incident is ever opened.
	if found := incidentsOf(t, client, monitor); len(found) != 0 {
		t.Fatalf("got %d incidents, want 0", len(found))
	}
	dispatched.AssertNotDispatched[events.MonitorDown]()
	dispatched.AssertNotDispatched[events.MonitorRecovered]()
}

func TestMoreFailuresKeepTheSameIncidentOpen(t *testing.T) {
	// Given: a monitor that has already gone down.
	client := tests.New(t).FreezeSecond()
	down := serve(t, http.StatusInternalServerError, "")
	monitor := dueMonitor(client, down.URL)
	runDueChecks(t, client)
	sweep(t, client, monitor, down.URL)
	dispatched := eventtest.New(client)

	// When: the monitor keeps failing.
	sweep(t, client, monitor, down.URL)
	sweep(t, client, monitor, down.URL)

	// Then: still one incident, and MonitorDown does not fire again.
	if found := incidentsOf(t, client, monitor); len(found) != 1 {
		t.Fatalf("got %d incidents, want 1", len(found))
	}
	dispatched.AssertNotDispatched[events.MonitorDown]()
}

func TestASuccessResolvesTheOpenIncidentAndDispatchesMonitorRecovered(t *testing.T) {
	// Given: a monitor with an open incident.
	client := tests.New(t).FreezeSecond()
	up := serve(t, http.StatusOK, "ok")
	down := serve(t, http.StatusInternalServerError, "")
	monitor := dueMonitor(client, down.URL)
	runDueChecks(t, client)
	sweep(t, client, monitor, down.URL)
	dispatched := eventtest.New(client)

	// When: a check succeeds.
	sweep(t, client, monitor, up.URL)

	// Then: the incident is resolved and MonitorRecovered fires for it.
	found := incidentsOf(t, client, monitor)
	if len(found) != 1 || found[0].ResolvedAt == nil {
		t.Fatalf("incident not resolved: %+v", found)
	}
	dispatched.AssertDispatchedTimes[events.MonitorRecovered](1)
	dispatched.AssertDispatched(func(e events.MonitorRecovered) bool {
		return e.MonitorID == monitor.ID && e.IncidentID == found[0].ID
	})
}

func TestAFailureAfterRecoveryNeedsTwoFailuresForANewIncident(t *testing.T) {
	// Given: a monitor whose incident has resolved.
	client := tests.New(t).FreezeSecond()
	up := serve(t, http.StatusOK, "ok")
	down := serve(t, http.StatusInternalServerError, "")
	monitor := dueMonitor(client, down.URL)
	runDueChecks(t, client)
	sweep(t, client, monitor, down.URL)
	sweep(t, client, monitor, up.URL)

	// When: a single failure follows the recovery.
	sweep(t, client, monitor, down.URL)

	// Then: it does not open a second incident yet.
	if found := incidentsOf(t, client, monitor); len(found) != 1 {
		t.Fatalf("got %d incidents, want 1", len(found))
	}
}

func TestAFailingIncidentListenerKeepsTheCheckAndStillBroadcasts(t *testing.T) {
	// Given: a MonitorDown listener that fails, and a monitor one failure away from an incident.
	listenerRan := false
	failure := errors.New("pager is down")
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners, laravel.Listen(func(context.Context, events.MonitorDown) error {
			listenerRan = true

			return failure
		}))
	})).FreezeSecond()
	broadcasts := broadcasttest.New(client)
	down := serve(t, http.StatusInternalServerError, "")
	monitor := dueMonitor(client, down.URL)
	runDueChecks(t, client)

	// When: the second failure opens the incident, and the listener fails after the commit.
	// Then: the sweep still succeeds, because the database changes are already committed.
	sweep(t, client, monitor, down.URL)

	// Then: the check and the incident stay saved, and the failed-check broadcast still goes out.
	if !listenerRan {
		t.Fatal("the MonitorDown listener did not run")
	}
	if found := monitorChecks(t, client, monitor); len(found) != 2 {
		t.Fatalf("got %d checks, want 2", len(found))
	}
	if found := incidentsOf(t, client, monitor); len(found) != 1 {
		t.Fatalf("got %d incidents, want 1", len(found))
	}
	broadcasts.AssertBroadcasted(func(event events.MonitorChecked, _ broadcasttest.Broadcast) bool {
		return event.MonitorID == monitor.ID && !event.Ok
	})
	// The listener's failure goes to the application's error reporter, not only to the log.
	client.AssertReported(failure)
}

func TestMonitorPagesReportTheOpenIncident(t *testing.T) {
	// Given: a monitor with an open incident.
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User)
	down := serve(t, http.StatusInternalServerError, "")
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	sweep(t, client, monitor, down.URL)
	sweep(t, client, monitor, down.URL)
	incident := incidentsOf(t, client, monitor)[0]

	// When: the user opens the monitor's page.
	// Then: the page reports the open incident.
	client.ActingAs(&user).Get(client.Route("monitors.show", "monitor", &monitor)).
		AssertOK().
		AssertInertia("Monitors/Show").
		AssertProp("monitor.open_incident.id", incident.ID)
}

func TestAFailureOnAnEditedTargetDoesNotCompleteAStreakOnTheOldTarget(t *testing.T) {
	// Given: one failure on the old target.
	client := tests.New(t).FreezeSecond()
	oldDown := serve(t, http.StatusInternalServerError, "")
	newDown := serve(t, http.StatusInternalServerError, "")
	monitor := dueMonitor(client, oldDown.URL)
	runDueChecks(t, client)

	// When: the target is edited and the new target also fails once.
	sweep(t, client, monitor, newDown.URL)

	// Then: no incident opens, because the two failures are on different targets.
	if found := incidentsOf(t, client, monitor); len(found) != 0 {
		t.Fatalf("got %d incidents, want 0", len(found))
	}
}

func TestChangingTheTargetClosesTheOpenIncidentWithoutMonitorRecovered(t *testing.T) {
	// Given: a monitor with an open incident.
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User)
	down := serve(t, http.StatusInternalServerError, "")
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	sweep(t, client, monitor, down.URL)
	sweep(t, client, monitor, down.URL)
	dispatched := eventtest.New(client)

	// When: the user changes its target.
	client.ActingAs(&user).Put(client.Route("monitors.update", "monitor", &monitor), monitorForm(map[string]string{"target": "https://example.org/health"})).
		AssertRedirectContains("/monitors")

	// Then: the incident is closed, and nothing is reported as recovered.
	found := incidentsOf(t, client, monitor)
	if len(found) != 1 || found[0].ResolvedAt == nil {
		t.Fatalf("incident not closed: %+v", found)
	}
	dispatched.AssertNotDispatched[events.MonitorRecovered]()
}

func TestChangingTheTypeToSSLClosesTheOpenIncidentWithoutMonitorRecovered(t *testing.T) {
	// Given: an http monitor with an open incident.
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User)
	down := serve(t, http.StatusInternalServerError, "")
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	sweep(t, client, monitor, down.URL)
	sweep(t, client, monitor, down.URL)
	dispatched := eventtest.New(client)

	// When: the user changes the monitor to an ssl check of a host and port.
	client.ActingAs(&user).Put(client.Route("monitors.update", "monitor", &monitor), monitorForm(map[string]string{
		"type":            models.MonitorTypeSSL,
		"target":          "example.com:443",
		"expected_status": "",
	})).AssertRedirectContains("/monitors")

	// Then: the incident is closed, and nothing is reported as recovered.
	found := incidentsOf(t, client, monitor)
	if len(found) != 1 || found[0].ResolvedAt == nil {
		t.Fatalf("incident not closed: %+v", found)
	}
	dispatched.AssertNotDispatched[events.MonitorRecovered]()
}

func TestAnEditThatKeepsTheTargetKeepsTheIncidentOpen(t *testing.T) {
	// Given: a monitor with an open incident.
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User)
	down := serve(t, http.StatusInternalServerError, "")
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	if _, err := db.Table("monitors").WhereEq("id", monitor.ID).Update(client.Context(), db.Values{"target": "https://example.org/health"}); err != nil {
		t.Fatal(err)
	}
	sweep(t, client, monitor, down.URL)
	sweep(t, client, monitor, down.URL)
	if _, err := db.Table("monitors").WhereEq("id", monitor.ID).Update(client.Context(), db.Values{"target": "https://example.org/health"}); err != nil {
		t.Fatal(err)
	}

	// When: the user renames the monitor.
	client.ActingAs(&user).Put(client.Route("monitors.update", "monitor", &monitor), monitorForm(map[string]string{"name": "Renamed", "target": "https://example.org/health"})).
		AssertRedirectContains("/monitors")

	// Then: the incident stays open.
	if found := incidentsOf(t, client, monitor); len(found) != 1 || found[0].ResolvedAt != nil {
		t.Fatalf("incident should stay open: %+v", found)
	}
}

func TestPausingKeepsTheIncidentOpen(t *testing.T) {
	// Given: a monitor with an open incident.
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User)
	down := serve(t, http.StatusInternalServerError, "")
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	sweep(t, client, monitor, down.URL)
	sweep(t, client, monitor, down.URL)

	// When: the user pauses the monitor.
	client.ActingAs(&user).Post(client.Route("monitors.pause.store", "monitor", &monitor), nil).AssertRedirectContains("/monitors")

	// Then: the incident stays open.
	if found := incidentsOf(t, client, monitor); len(found) != 1 || found[0].ResolvedAt != nil {
		t.Fatalf("incident should stay open: %+v", found)
	}
}

func TestMonitorListReportsTheLatestCheckBesideTheIncidentState(t *testing.T) {
	// Given: a monitor whose last check succeeded.
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User)
	up := serve(t, http.StatusOK, "ok")
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))
	sweep(t, client, monitor, up.URL)

	// When: the user opens the monitor list.
	// Then: the list has what it needs to show the monitor as up.
	client.ActingAs(&user).Get(client.Route("monitors.index")).
		AssertOK().
		AssertProp("monitors.0.latest_check.ok", true)
}

func TestMonitorListBesideIncidentsGivesEachMonitorItsOwnNewestCheck(t *testing.T) {
	// Given: one monitor that recovered, one that is failing, and one never checked.
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User)
	up := serve(t, http.StatusOK, "ok")
	down := serve(t, http.StatusInternalServerError, "")
	recovered := client.Create(factories.Monitor.For(*user.Team, "team"))
	sweep(t, client, recovered, down.URL)
	client.Travel(time.Minute)
	sweep(t, client, recovered, up.URL)
	failing := client.Create(factories.Monitor.For(*user.Team, "team"))
	sweep(t, client, failing, down.URL)
	otherTeams := dueMonitor(client, up.URL)
	sweep(t, client, otherTeams, up.URL)
	// Created after the last sweep, so it has no check.
	client.Create(factories.Monitor.For(*user.Team, "team"))

	latest, err := checks.LatestChecks(client.Context(), user.TeamID)
	if err != nil {
		t.Fatal(err)
	}
	if _, leaked := latest[otherTeams.ID]; leaked || len(latest) != 2 {
		t.Fatalf("got the latest checks of %d monitors, want the team's 2", len(latest))
	}

	// When: the user opens the monitor list, newest monitor first.
	// Then: each row carries only its own newest check.
	client.ActingAs(&user).Get(client.Route("monitors.index")).
		AssertOK().
		AssertPropMissing("monitors.0.latest_check").
		AssertProp("monitors.1.latest_check.ok", false).
		AssertProp("monitors.2.latest_check.ok", true)
}

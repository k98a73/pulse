package feature_test

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/checks"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func serve(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)

	return server
}

var testDialer checks.Dialer = (&net.Dialer{}).DialContext

func listenTCP(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	return listener.Addr().String()
}

func dueMonitor(client *laraveltest.Client, target string, states ...func(*factory.Faker, *models.Monitor)) models.Monitor {
	return client.Create(factories.Monitor.State(append([]func(*factory.Faker, *models.Monitor){
		func(_ *factory.Faker, monitor *models.Monitor) {
			monitor.Target = target
			monitor.NextCheckAt = new(client.Now().Add(-time.Minute))
		},
	}, states...)...))
}

func runDueChecks(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	if err := checks.RunDueChecksWith(client.Context(), http.DefaultTransport, testDialer); err != nil {
		t.Fatal(err)
	}
}

func monitorChecks(t *testing.T, client *laraveltest.Client, monitor models.Monitor) []models.Check {
	t.Helper()

	found, err := model.Query[models.Check]().
		WhereEq("monitor_id", monitor.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return found
}

func TestRunDueChecksStoresASuccessfulCheck(t *testing.T) {
	// Given: a due monitor targeting a healthy endpoint with no keyword.
	client := tests.New(t).FreezeSecond()
	server := serve(t, http.StatusOK, "ok")
	monitor := dueMonitor(client, server.URL)

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: an ok check is stored with status and latency and no error.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 {
		t.Fatalf("expected 1 check, got %d", len(found))
	}
	check := found[0]
	if !check.Ok {
		t.Errorf("expected ok check, got error %v", check.Error)
	}
	if check.StatusCode == nil || *check.StatusCode != 200 {
		t.Errorf("expected status_code 200, got %v", check.StatusCode)
	}
	if check.LatencyMS < 0 {
		t.Errorf("expected non-negative latency_ms, got %d", check.LatencyMS)
	}
	if check.Error != nil {
		t.Errorf("expected no error, got %q", *check.Error)
	}
}

func TestRunDueChecksPassesWhenTheKeywordIsPresent(t *testing.T) {
	// Given: a due monitor whose keyword appears in the response body.
	client := tests.New(t)
	server := serve(t, http.StatusOK, "all systems operational")
	monitor := dueMonitor(client, server.URL, func(_ *factory.Faker, m *models.Monitor) {
		m.Keyword = new("operational")
	})

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the check is ok.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 || !found[0].Ok {
		t.Fatalf("expected one ok check, got %+v", found)
	}
}

func TestRunDueChecksTreatsAnEmptyKeywordAsNoKeyword(t *testing.T) {
	// Given: a due monitor with an empty-string keyword.
	client := tests.New(t)
	server := serve(t, http.StatusOK, "anything")
	monitor := dueMonitor(client, server.URL, func(_ *factory.Faker, m *models.Monitor) {
		m.Keyword = new("")
	})

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the keyword is not enforced and the check is ok.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 || !found[0].Ok {
		t.Fatalf("expected one ok check, got %+v", found)
	}
}

func TestRunDueChecksFailsOnAnUnexpectedStatus(t *testing.T) {
	// Given: a due monitor whose endpoint answers 500 while 200 is expected.
	client := tests.New(t)
	server := serve(t, http.StatusInternalServerError, "boom")
	monitor := dueMonitor(client, server.URL)

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the check fails with the received status and an error recorded.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 {
		t.Fatalf("expected 1 check, got %d", len(found))
	}
	check := found[0]
	if check.Ok {
		t.Error("expected failed check")
	}
	if check.StatusCode == nil || *check.StatusCode != 500 {
		t.Errorf("expected status_code 500, got %v", check.StatusCode)
	}
	if check.Error == nil || *check.Error != "expected status 200, got 500" {
		t.Errorf("expected unexpected-status error, got %v", check.Error)
	}
}

func TestRunDueChecksFailsWhenTheKeywordIsMissing(t *testing.T) {
	// Given: a due monitor whose keyword is absent from the response body.
	client := tests.New(t)
	server := serve(t, http.StatusOK, "nothing relevant here")
	monitor := dueMonitor(client, server.URL, func(_ *factory.Faker, m *models.Monitor) {
		m.Keyword = new("operational")
	})

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the check fails with an error recorded.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 {
		t.Fatalf("expected 1 check, got %d", len(found))
	}
	check := found[0]
	if check.Ok {
		t.Error("expected failed check")
	}
	if check.Error == nil || *check.Error != `keyword "operational" missing from response` {
		t.Errorf("expected missing-keyword error, got %v", check.Error)
	}
}

func TestRunDueChecksFailsWhenTheTargetIsUnreachable(t *testing.T) {
	// Given: a due monitor targeting a server that has already shut down.
	client := tests.New(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	target := server.URL
	server.Close()

	monitor := dueMonitor(client, target)

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the check fails with no status and an error recorded.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 {
		t.Fatalf("expected 1 check, got %d", len(found))
	}
	check := found[0]
	if check.Ok {
		t.Error("expected failed check")
	}
	if check.StatusCode != nil {
		t.Errorf("expected no status_code, got %d", *check.StatusCode)
	}
	if check.Error == nil {
		t.Error("expected an error message")
	}
}

func TestRunDueChecksRejectsANonPublicTarget(t *testing.T) {
	// Given: a due monitor whose stored target bypasses input validation and points at loopback.
	client := tests.New(t)
	server := serve(t, http.StatusOK, "ok")
	monitor := dueMonitor(client, server.URL)

	// When: the production sweep runs without the test transport.
	if err := checks.RunDueChecks(client.Context()); err != nil {
		t.Fatal(err)
	}

	// Then: the request is refused before connecting and recorded as a failed check.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 {
		t.Fatalf("expected 1 check, got %d", len(found))
	}
	check := found[0]
	if check.Ok {
		t.Error("expected failed check")
	}
	if check.Error == nil || !strings.Contains(*check.Error, "public address") {
		t.Errorf("expected non-public-address error, got %v", check.Error)
	}
}

func TestRunDueChecksFailsWhenTheRequestTimesOut(t *testing.T) {
	// Given: a due monitor with a one-second timeout against a blocking server.
	client := tests.New(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)

	monitor := dueMonitor(client, server.URL, func(_ *factory.Faker, m *models.Monitor) {
		m.TimeoutSeconds = 1
	})

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the check fails with an error recorded.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 {
		t.Fatalf("expected 1 check, got %d", len(found))
	}
	check := found[0]
	if check.Ok {
		t.Error("expected failed check")
	}
	if check.Error == nil {
		t.Error("expected an error message")
	}
}

func TestRunDueChecksSkipsMonitorsScheduledInTheFuture(t *testing.T) {
	// Given: a monitor whose next check lies ahead.
	client := tests.New(t)
	server := serve(t, http.StatusOK, "ok")
	monitor := client.Create(factories.Monitor.State(func(_ *factory.Faker, m *models.Monitor) {
		m.Target = server.URL
		m.NextCheckAt = new(client.Now().Add(time.Hour))
	}))

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: no check is stored and the schedule is untouched.
	client.AssertDatabaseCount("checks", 0)

	updated, err := model.Find[models.Monitor](client.Context(), monitor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.NextCheckAt == nil || !updated.NextCheckAt.Equal(*monitor.NextCheckAt) {
		t.Errorf("expected next_check_at to stay %v, got %v", monitor.NextCheckAt, updated.NextCheckAt)
	}
}

func TestRunDueChecksSkipsUnscheduledMonitors(t *testing.T) {
	// Given: a monitor with no next_check_at.
	client := tests.New(t)
	server := serve(t, http.StatusOK, "ok")
	client.Create(factories.Monitor.State(func(_ *factory.Faker, m *models.Monitor) {
		m.Target = server.URL
		m.NextCheckAt = nil
	}))

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: no check is stored.
	client.AssertDatabaseCount("checks", 0)
}

func TestRunDueChecksSkipsPausedMonitors(t *testing.T) {
	// Given: a paused monitor that is otherwise due.
	client := tests.New(t)
	server := serve(t, http.StatusOK, "ok")
	monitor := dueMonitor(client, server.URL, func(_ *factory.Faker, m *models.Monitor) {
		m.IsPaused = true
	})

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: no check is stored and the monitor stays paused and unscheduled.
	client.AssertDatabaseCount("checks", 0)

	updated, err := model.Find[models.Monitor](client.Context(), monitor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.IsPaused {
		t.Error("expected monitor to remain paused")
	}
	if updated.NextCheckAt == nil || !updated.NextCheckAt.Equal(*monitor.NextCheckAt) {
		t.Errorf("expected next_check_at to stay %v, got %v", monitor.NextCheckAt, updated.NextCheckAt)
	}
}

func TestRunDueChecksKeepsTheScheduledCadence(t *testing.T) {
	cases := map[string]struct {
		scheduled, next time.Duration
	}{
		"run a little late":        {scheduled: -5 * time.Second, next: 25 * time.Second},
		"run a whole period late":  {scheduled: -30 * time.Second, next: 30 * time.Second},
		"several periods missed":   {scheduled: -100 * time.Second, next: 20 * time.Second},
		"tick just before the due": {scheduled: 500 * time.Millisecond, next: 30500 * time.Millisecond},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// Given: a monitor with a 30-second interval, scheduled relative to now.
			client := tests.New(t).FreezeSecond()
			server := serve(t, http.StatusOK, "ok")
			monitor := dueMonitor(client, server.URL, func(_ *factory.Faker, m *models.Monitor) {
				m.IntervalSeconds = 30
				m.NextCheckAt = new(client.Now().Add(tc.scheduled))
			})

			// When: the sweep runs.
			runDueChecks(t, client)

			// Then: it is checked once and the next check stays on the original 30-second grid.
			client.AssertDatabaseCount("checks", 1)
			updated, err := model.Find[models.Monitor](client.Context(), monitor.ID)
			if err != nil {
				t.Fatal(err)
			}
			expected := client.Now().Add(tc.next)
			if updated.NextCheckAt == nil || !updated.NextCheckAt.Equal(expected) {
				t.Errorf("expected next_check_at %v, got %v", expected, updated.NextCheckAt)
			}
		})
	}
}

func TestRunDueChecksDoesNotRescheduleAMonitorPausedDuringTheRequest(t *testing.T) {
	// Given: a due monitor whose target pauses it while the check is in flight.
	client := tests.New(t).FreezeSecond()
	var monitor models.Monitor
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := model.Query[models.Monitor]().
			WhereEq("id", monitor.ID).
			Update(client.Context(), db.Values{"is_paused": true, "next_check_at": nil})
		if err != nil {
			t.Errorf("pausing monitor: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	monitor = dueMonitor(client, server.URL)

	// When: the sweep finishes the in-flight check.
	runDueChecks(t, client)

	// Then: the result is stored, but the pause wins and no next check is scheduled.
	client.AssertDatabaseCount("checks", 1)
	updated, err := model.Find[models.Monitor](client.Context(), monitor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.IsPaused {
		t.Error("expected monitor to remain paused")
	}
	if updated.NextCheckAt != nil {
		t.Errorf("expected next_check_at to stay null, got %v", updated.NextCheckAt)
	}
}

func TestRunDueChecksDoesNotOverwriteANewerSchedule(t *testing.T) {
	// Given: a due monitor whose schedule changes while the check is in flight.
	client := tests.New(t).FreezeSecond()
	var monitor models.Monitor
	newerSchedule := client.Now().Add(10 * time.Minute)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := model.Query[models.Monitor]().
			WhereEq("id", monitor.ID).
			Update(client.Context(), db.Values{"next_check_at": newerSchedule})
		if err != nil {
			t.Errorf("updating schedule: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	monitor = dueMonitor(client, server.URL)

	// When: the sweep finishes the in-flight check.
	runDueChecks(t, client)

	// Then: the result is stored, but the newer schedule is not overwritten.
	client.AssertDatabaseCount("checks", 1)
	updated, err := model.Find[models.Monitor](client.Context(), monitor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.NextCheckAt == nil || !updated.NextCheckAt.Equal(newerSchedule) {
		t.Errorf("expected next_check_at %v, got %v", newerSchedule, updated.NextCheckAt)
	}
}

func TestRunDueChecksStoresASuccessfulTCPCheck(t *testing.T) {
	// Given: a due tcp monitor whose port accepts connections.
	client := tests.New(t).FreezeSecond()
	address := listenTCP(t)
	monitor := dueMonitor(client, address, func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeTCP
	})

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: an ok check is stored without a status code, and the next check is scheduled.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 || !found[0].Ok || found[0].Error != nil {
		t.Fatalf("expected one ok check, got %+v", found)
	}
	if found[0].StatusCode != nil {
		t.Errorf("expected no status_code for tcp, got %d", *found[0].StatusCode)
	}
}

func TestRunDueChecksFailsWhenTheTCPPortRefusesConnections(t *testing.T) {
	// Given: a due tcp monitor whose port has no listener.
	client := tests.New(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	monitor := dueMonitor(client, address, func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeTCP
	})

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the check fails and stores the dial error.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 || found[0].Ok || found[0].Error == nil {
		t.Fatalf("expected one failed check with an error, got %+v", found)
	}
}

func TestRunDueChecksRejectsANonPublicTCPTarget(t *testing.T) {
	// Given: a due tcp monitor whose stored target bypasses input validation and points at a loopback listener.
	client := tests.New(t)
	monitor := dueMonitor(client, listenTCP(t), func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeTCP
	})

	// When: the production sweep runs without the test dialer.
	if err := checks.RunDueChecks(client.Context()); err != nil {
		t.Fatal(err)
	}

	// Then: the connection is refused before dialing and recorded as a failed check.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 || found[0].Ok {
		t.Fatalf("expected one failed check, got %+v", found)
	}
	if found[0].Error == nil || !strings.Contains(*found[0].Error, "public address") {
		t.Errorf("expected non-public-address error, got %v", found[0].Error)
	}
}

func TestRunDueChecksLeavesMonitorsDueWhenTheBudgetIsSpent(t *testing.T) {
	// Given: a due monitor whose endpoint must not be called, and a sweep with no budget left.
	client := tests.New(t).FreezeSecond()
	hit := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	monitor := dueMonitor(client, server.URL)

	// When: the sweep runs with a zero budget, so no monitor may start.
	if err := checks.RunDueChecksWithBudget(client.Context(), http.DefaultTransport, testDialer, 0); err != nil {
		t.Fatal(err)
	}

	// Then: nothing is probed or stored, and the monitor keeps its due time for the next sweep.
	if hit {
		t.Error("expected the endpoint not to be probed")
	}
	client.AssertDatabaseCount("checks", 0)

	updated, err := model.Find[models.Monitor](client.Context(), monitor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.NextCheckAt == nil || !updated.NextCheckAt.Equal(*monitor.NextCheckAt) {
		t.Errorf("expected next_check_at to stay %v, got %v", monitor.NextCheckAt, updated.NextCheckAt)
	}
}

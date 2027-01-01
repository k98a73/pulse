package feature_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/checks"
	"app/database/factories"
	"app/tests"
)

const testCronToken = "test-cron-token"

func cronClient(t *testing.T, env ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return tests.New(t, append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"CRON_TOKEN": testCronToken}),
	}, env...)...).FreezeSecond()
}

func TestCronCheckRunsRejectsRequestsWithoutAToken(t *testing.T) {
	// Given: a due monitor and a configured token.
	client := cronClient(t)
	dueMonitor(client, "http://127.0.0.1:1")

	// When: the endpoint is called without an Authorization header.
	// Then: it answers 401 and nothing is checked.
	client.Post("/cron/check-runs", url.Values{}).AssertStatus(http.StatusUnauthorized)

	client.AssertDatabaseCount("checks", 0)
}

func TestCronCheckRunsRejectsAWrongToken(t *testing.T) {
	// Given: a due monitor and a configured token.
	client := cronClient(t)
	dueMonitor(client, "http://127.0.0.1:1")

	// When: the endpoint is called with a different token.
	// Then: it answers 401 and nothing is checked.
	client.WithToken(testCronToken+"-wrong").Post("/cron/check-runs", url.Values{}).
		AssertStatus(http.StatusUnauthorized)

	client.AssertDatabaseCount("checks", 0)
}

func TestCronCheckRunsRejectsEveryTokenWhenNoneIsConfigured(t *testing.T) {
	// Given: no CRON_TOKEN configured, and a due monitor.
	client := tests.New(t).FreezeSecond()
	dueMonitor(client, "http://127.0.0.1:1")

	// When: the endpoint is called with an empty bearer token and with any other token.
	// Then: both are refused, so a missing secret fails closed.
	client.WithToken("").Post("/cron/check-runs", url.Values{}).AssertStatus(http.StatusUnauthorized)
	client.WithToken("anything").Post("/cron/check-runs", url.Values{}).AssertStatus(http.StatusUnauthorized)

	client.AssertDatabaseCount("checks", 0)
}

func TestCronCheckRunsRunsEachDueCheckOnce(t *testing.T) {
	// Given: a due monitor and the correct token.
	client := cronClient(t)
	monitor := dueMonitor(client, "http://127.0.0.1:1")

	// When: the endpoint is called twice.
	// Then: the first call checks the monitor once, and the second finds nothing due.
	client.WithToken(testCronToken).Post("/cron/check-runs", url.Values{}).AssertNoContent()
	client.AssertDatabaseCount("checks", 1)
	client.AssertDatabaseHas("checks", db.Values{"monitor_id": monitor.ID, "ok": false})

	client.WithToken(testCronToken).Post("/cron/check-runs", url.Values{}).AssertNoContent()
	client.AssertDatabaseCount("checks", 1)
}

func TestCronCheckRunsPingsTheSchedulerHeartbeatOnSuccess(t *testing.T) {
	// Given: a scheduler ping URL and nothing due.
	client := cronClient(t, laraveltest.Env(map[string]string{
		"HEALTHCHECKS_SCHEDULER_PING_URL": "https://hc-ping.com/scheduler-uuid",
	}))
	pings := httpclienttest.New(client)

	// When: the endpoint runs a successful sweep.
	client.WithToken(testCronToken).Post("/cron/check-runs", url.Values{}).AssertNoContent()

	// Then: the scheduler heartbeat was pinged.
	pings.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://hc-ping.com/scheduler-uuid"
	})
}

func TestCronCheckRunsFailsWith500AndSkipsTheHeartbeatWhenASaveFails(t *testing.T) {
	// Given: a due monitor, a scheduler ping URL, and a checks table whose ok column is renamed so saving a check fails.
	client := cronClient(t, laraveltest.Env(map[string]string{
		"HEALTHCHECKS_SCHEDULER_PING_URL": "https://hc-ping.com/scheduler-uuid",
	}))
	pings := httpclienttest.New(client)
	dueMonitor(client, "http://127.0.0.1:1")
	if _, err := db.Exec(client.Context(), "alter table checks rename column ok to renamed"); err != nil {
		t.Fatal(err)
	}

	// When: the endpoint runs the sweep.
	// Then: it answers 500 so the scheduler records the failure, and no heartbeat is sent.
	client.WithToken(testCronToken).Post("/cron/check-runs", url.Values{}).AssertStatus(http.StatusInternalServerError)
	pings.AssertNotSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://hc-ping.com/scheduler-uuid"
	})
}

func TestCronCheckRunsNeverStoresTwoChecksForOneDueTime(t *testing.T) {
	// Given: one due monitor whose probe is slow, so two sweeps overlap.
	client := tests.New(t).FreezeSecond()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	monitor := dueMonitor(client, server.URL)

	// When: two sweeps run at the same time.
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := checks.RunDueChecksWith(client.Context(), http.DefaultTransport, testDialer); err != nil {
				t.Errorf("sweep failed: %v", err)
			}
		}()
	}
	wg.Wait()

	// Then: the due time produced exactly one check.
	client.AssertDatabaseCount("checks", 1)
	client.AssertDatabaseHas("checks", db.Values{"monitor_id": monitor.ID})
}

func TestCronUptimeRollupsTalliesYesterdayAndAnswersNoContent(t *testing.T) {
	// Given: a check from yesterday and the correct token.
	client := cronClient(t)
	monitor := client.Create(factories.Monitor)
	addCheck(client, monitor, client.Now().Add(-24*time.Hour), true)

	// When: the nightly endpoint is called.
	client.WithToken(testCronToken).Post("/cron/uptime-rollups", url.Values{}).AssertNoContent()

	// Then: yesterday is tallied.
	client.AssertDatabaseHas("uptime_daily", db.Values{
		"monitor_id":  monitor.ID,
		"ok_count":    1,
		"total_count": 1,
	})
}

func TestCronUptimeRollupsRejectsRequestsWithoutTheToken(t *testing.T) {
	// Given: a configured token and a check from yesterday.
	client := cronClient(t)
	monitor := client.Create(factories.Monitor)
	addCheck(client, monitor, client.Now().Add(-24*time.Hour), true)

	// When: the nightly endpoint is called with a wrong token.
	// Then: it answers 401 and nothing is tallied.
	client.WithToken("wrong").Post("/cron/uptime-rollups", url.Values{}).AssertStatus(http.StatusUnauthorized)

	client.AssertDatabaseCount("uptime_daily", 0)
}

func TestCronUptimeRollupsFailsWith500WhenTheTallyFails(t *testing.T) {
	// Given: a check from yesterday and a renamed uptime_daily column so the tally fails.
	client := cronClient(t)
	monitor := client.Create(factories.Monitor)
	addCheck(client, monitor, client.Now().Add(-24*time.Hour), true)
	if _, err := db.Exec(client.Context(), "alter table uptime_daily rename column total_count to renamed"); err != nil {
		t.Fatal(err)
	}

	// When: the nightly endpoint runs.
	// Then: it answers 500 so the scheduler records the failure.
	client.WithToken(testCronToken).Post("/cron/uptime-rollups", url.Values{}).AssertStatus(http.StatusInternalServerError)
}

func TestCronQueueWorkPingsTheQueueHeartbeatThroughTheQueue(t *testing.T) {
	// Given: a queue ping URL and the database queue, as in production, with no scheduler loop running.
	client := cronClient(t, laraveltest.Env(map[string]string{
		"QUEUE_CONNECTION":            "database",
		"HEALTHCHECKS_QUEUE_PING_URL": "https://hc-ping.com/queue-uuid",
	}))
	pings := httpclienttest.New(client)

	// When: Cloud Scheduler calls the queue endpoint.
	client.WithToken(testCronToken).Post("/cron/queue-work", url.Values{}).AssertNoContent()

	// Then: a worker processed a heartbeat job, which pinged the queue check and left nothing queued.
	pings.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://hc-ping.com/queue-uuid"
	})
	client.AssertDatabaseCount("jobs", 0)
}

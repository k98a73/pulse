package feature_test

import (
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

func utcMidnight(t time.Time) time.Time {
	t = t.UTC()

	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func addCheck(client *laraveltest.Client, monitor models.Monitor, at time.Time, ok bool) {
	client.Create(factories.Check.For(monitor, "monitor").State(func(_ *factory.Faker, c *models.Check) {
		c.CheckedAt = at
		c.Ok = ok
	}))
}

func uptimeRows(t *testing.T, client *laraveltest.Client, monitor models.Monitor) []models.UptimeDaily {
	t.Helper()

	rows, err := model.Query[models.UptimeDaily]().
		WhereEq("monitor_id", monitor.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return rows
}

func checkCount(t *testing.T, client *laraveltest.Client) int {
	t.Helper()

	count, err := db.Table("checks").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func TestRollUpDaySumsOnlyThatDaysChecksPerMonitor(t *testing.T) {
	// Given: yesterday has two ok and one failed check, and today has one more check.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))
	yesterday := utcMidnight(client.Now()).AddDate(0, 0, -1)
	addCheck(client, monitor, yesterday.Add(time.Hour), true)
	addCheck(client, monitor, yesterday.Add(2*time.Hour), true)
	addCheck(client, monitor, yesterday.Add(3*time.Hour), false)
	addCheck(client, monitor, utcMidnight(client.Now()).Add(time.Hour), true)

	// When: yesterday is rolled up.
	if err := checks.RollUpDay(client.Context(), yesterday); err != nil {
		t.Fatal(err)
	}

	// Then: one row holds 2 ok out of 3 total, and today's check is not counted.
	rows := uptimeRows(t, client, monitor)
	if len(rows) != 1 {
		t.Fatalf("expected 1 uptime row, got %d", len(rows))
	}
	if rows[0].OKCount != 2 || rows[0].TotalCount != 3 {
		t.Errorf("expected ok 2 total 3, got ok %d total %d", rows[0].OKCount, rows[0].TotalCount)
	}
}

func TestRollUpDayIncludesACheckAtMidnightAndExcludesTheNextMidnight(t *testing.T) {
	// Given: checks exactly at the start and at the end (exclusive) of yesterday.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))
	yesterday := utcMidnight(client.Now()).AddDate(0, 0, -1)
	addCheck(client, monitor, yesterday, true)
	addCheck(client, monitor, yesterday.AddDate(0, 0, 1), true)

	// When: yesterday is rolled up.
	if err := checks.RollUpDay(client.Context(), yesterday); err != nil {
		t.Fatal(err)
	}

	// Then: only the check at midnight is counted.
	rows := uptimeRows(t, client, monitor)
	if len(rows) != 1 || rows[0].TotalCount != 1 {
		t.Fatalf("expected one row with total 1, got %+v", rows)
	}
}

func TestRollUpDayWritesNothingForADayWithNoChecks(t *testing.T) {
	// Given: a monitor with no checks on yesterday.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))

	// When: yesterday is rolled up.
	if err := checks.RollUpDay(client.Context(), utcMidnight(client.Now()).AddDate(0, 0, -1)); err != nil {
		t.Fatal(err)
	}

	// Then: no uptime row is written.
	if rows := uptimeRows(t, client, monitor); len(rows) != 0 {
		t.Fatalf("expected no uptime rows, got %+v", rows)
	}
}

func TestRollUpDayIsIdempotentAndReplacesCountsInsteadOfAdding(t *testing.T) {
	// Given: yesterday is rolled up once, then a further check lands on that day and it is rolled up again.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))
	yesterday := utcMidnight(client.Now()).AddDate(0, 0, -1)
	addCheck(client, monitor, yesterday.Add(time.Hour), true)
	if err := checks.RollUpDay(client.Context(), yesterday); err != nil {
		t.Fatal(err)
	}
	addCheck(client, monitor, yesterday.Add(2*time.Hour), false)

	// When: the same day is rolled up a second time.
	if err := checks.RollUpDay(client.Context(), yesterday); err != nil {
		t.Fatal(err)
	}

	// Then: still one row, now reflecting both checks rather than a doubled count.
	rows := uptimeRows(t, client, monitor)
	if len(rows) != 1 {
		t.Fatalf("expected 1 uptime row, got %d", len(rows))
	}
	if rows[0].OKCount != 1 || rows[0].TotalCount != 2 {
		t.Errorf("expected ok 1 total 2, got ok %d total %d", rows[0].OKCount, rows[0].TotalCount)
	}
}

func TestRollUpAndPruneDeletesOnlyChecksBeforeTheUTCDayNinetyDaysAgo(t *testing.T) {
	// Given: a check one second before the UTC day 90 days ago, one exactly at that day's midnight, and one from today.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))
	cutoff := utcMidnight(client.Now()).AddDate(0, 0, -90)
	addCheck(client, monitor, cutoff.Add(-time.Second), true)
	addCheck(client, monitor, cutoff, true)
	addCheck(client, monitor, client.Now(), true)

	// When: the nightly task runs.
	if err := checks.RollUpAndPrune(client.Context()); err != nil {
		t.Fatal(err)
	}

	// Then: only the check before that midnight is deleted.
	if got := checkCount(t, client); got != 2 {
		t.Errorf("expected 2 checks left, got %d", got)
	}
	var oldest *time.Time
	if err := db.Table("checks").SelectRaw("min(checked_at)").FirstInto(client.Context(), &oldest); err != nil {
		t.Fatal(err)
	}
	if oldest == nil || !oldest.Equal(cutoff) {
		t.Errorf("expected the oldest check left at %v, got %v", cutoff, oldest)
	}
}

func TestRollUpAndPruneWithNoOldChecksDeletesNothing(t *testing.T) {
	// Given: a monitor whose only check is recent.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))
	addCheck(client, monitor, client.Now(), true)

	// When: the nightly task runs.
	if err := checks.RollUpAndPrune(client.Context()); err != nil {
		t.Fatal(err)
	}

	// Then: the recent check remains.
	if got := checkCount(t, client); got != 1 {
		t.Errorf("expected 1 check left, got %d", got)
	}
}

func TestRollUpAndPruneWithNoChecksAtAllWritesNothing(t *testing.T) {
	// Given: no checks and no tallies.
	client := tests.New(t).FreezeSecond()

	// When: the nightly task runs.
	if err := checks.RollUpAndPrune(client.Context()); err != nil {
		t.Fatal(err)
	}

	// Then: no tally is written.
	tallied, err := db.Table("uptime_daily").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if tallied != 0 {
		t.Errorf("expected no tallied days, got %d", tallied)
	}
}

func TestRollUpAndPruneTalliesYesterdayBeforePruningOldChecks(t *testing.T) {
	// Given: a check from yesterday, and a check older than the retention window.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))
	yesterday := utcMidnight(client.Now()).AddDate(0, 0, -1)
	addCheck(client, monitor, yesterday.Add(time.Hour), true)
	addCheck(client, monitor, client.Now().Add(-100*24*time.Hour), true)

	// When: the nightly task runs.
	if err := checks.RollUpAndPrune(client.Context()); err != nil {
		t.Fatal(err)
	}

	// Then: both days are tallied, and only the yesterday check remains as a raw check.
	rows := uptimeRows(t, client, monitor)
	if len(rows) != 2 {
		t.Fatalf("expected 2 tallied days, got %+v", rows)
	}
	if got := checkCount(t, client); got != 1 {
		t.Errorf("expected 1 raw check left, got %d", got)
	}
}

func TestRollUpAndPruneTalliesDaysAMissedRunLeftBehindBeforePruning(t *testing.T) {
	// Given: a check from 95 days ago whose day was never tallied because an earlier nightly run failed.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))
	missed := utcMidnight(client.Now()).AddDate(0, 0, -95)
	addCheck(client, monitor, missed.Add(time.Hour), false)

	// When: the nightly task runs.
	if err := checks.RollUpAndPrune(client.Context()); err != nil {
		t.Fatal(err)
	}

	// Then: the missed day is tallied before its raw check is pruned.
	rows := uptimeRows(t, client, monitor)
	if len(rows) != 1 || rows[0].TotalCount != 1 || rows[0].OKCount != 0 {
		t.Fatalf("expected missed day tallied as ok 0 total 1, got %+v", rows)
	}
	if got := checkCount(t, client); got != 0 {
		t.Errorf("expected the old check pruned, got %d left", got)
	}
}

func TestRollUpAndPruneTalliesADayMissedInsideTheRetentionWindow(t *testing.T) {
	// Given: five days ago was tallied, then the nightly run was missed, so three days ago was never tallied.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))
	today := utcMidnight(client.Now())
	addCheck(client, monitor, today.AddDate(0, 0, -5).Add(time.Hour), true)
	if err := checks.RollUpDay(client.Context(), today.AddDate(0, 0, -5)); err != nil {
		t.Fatal(err)
	}
	addCheck(client, monitor, today.AddDate(0, 0, -3).Add(time.Hour), false)

	// When: the nightly task runs.
	if err := checks.RollUpAndPrune(client.Context()); err != nil {
		t.Fatal(err)
	}

	// Then: the missed day is tallied, and both raw checks are kept because they are inside the window.
	rows := uptimeRows(t, client, monitor)
	if len(rows) != 2 {
		t.Fatalf("expected 2 tallied days, got %+v", rows)
	}
	if got := checkCount(t, client); got != 2 {
		t.Errorf("expected 2 raw checks kept, got %d", got)
	}
}

func TestRollUpAndPruneKeepsChecksWhenTheTallyFails(t *testing.T) {
	// Given: a check older than the retention window, and a renamed uptime_daily column so writing the tally fails.
	client := tests.New(t).FreezeSecond()
	team := client.Create(factories.Team)
	monitor := client.Create(factories.Monitor.For(team, "team"))
	addCheck(client, monitor, client.Now().Add(-100*24*time.Hour), true)
	if _, err := db.Exec(client.Context(), "alter table uptime_daily rename column total_count to renamed"); err != nil {
		t.Fatal(err)
	}

	// When: the nightly task runs.
	err := checks.RollUpAndPrune(client.Context())

	// Then: the error is returned and the old check is not deleted.
	if err == nil {
		t.Fatal("expected an error when the tally fails")
	}
	if !strings.Contains(err.Error(), "total_count") {
		t.Errorf("expected the error to mention total_count, got %v", err)
	}
	if got := checkCount(t, client); got != 1 {
		t.Errorf("expected the check kept, got %d", got)
	}
}

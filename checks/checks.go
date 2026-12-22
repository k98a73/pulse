package checks

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/task"

	"app/models"
)

func RunDueChecks(ctx context.Context) error {
	return RunDueChecksWithTransport(ctx, publicHTTPTransport)
}

func RunDueChecksWithTransport(ctx context.Context, transport http.RoundTripper) error {
	due, err := model.Query[models.Monitor]().
		WhereEq("is_paused", false).
		WhereLe("next_check_at", date.Now(ctx)).
		OrderBy("next_check_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	// Returning a monitor's error to task.Map would cancel every other team's checks.
	failures, err := task.Map(ctx, due, 10, func(ctx context.Context, monitor models.Monitor) (error, error) {
		return run(ctx, monitor, transport), nil
	})

	return errors.Join(err, errors.Join(failures...))
}

func run(ctx context.Context, monitor models.Monitor, transport http.RoundTripper) error {
	started := time.Now()
	checkedAt := date.Now(ctx)

	res, requestErr := httpclient.Timeout(requestTimeout(monitor.TimeoutSeconds)).
		Transport(transport).
		Get(ctx, monitor.Target)

	check := models.Check{
		MonitorID: monitor.ID,
		CheckedAt: checkedAt,
		LatencyMS: time.Since(started).Milliseconds(),
	}
	switch {
	case requestErr != nil:
		check.Error = new(storableError(requestErr))
	case int64(res.Status) != monitor.ExpectedStatus:
		check.StatusCode = new(int64(res.Status))
		check.Error = new(fmt.Sprintf("expected status %d, got %d", monitor.ExpectedStatus, res.Status))
	case monitor.Keyword != nil && *monitor.Keyword != "" && !strings.Contains(res.Text(), *monitor.Keyword):
		check.StatusCode = new(int64(res.Status))
		check.Error = new(fmt.Sprintf("keyword %q missing from response", *monitor.Keyword))
	default:
		check.Ok = true
		check.StatusCode = new(int64(res.Status))
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &check); err != nil {
			return err
		}

		return advanceSchedule(ctx, monitor)
	})
}

// Rows saved before the form capped the timeout may still hold larger values.
func requestTimeout(seconds int64) time.Duration {
	if seconds <= 0 || seconds > models.MaxTimeoutSeconds {
		seconds = models.MaxTimeoutSeconds
	}

	return time.Duration(seconds) * time.Second
}

const maxErrorBytes = 1000

// The message can carry bytes chosen by the target, such as certificate names,
// which PostgreSQL text columns reject.
func storableError(err error) string {
	message := strings.ReplaceAll(strings.ToValidUTF8(err.Error(), ""), "\x00", "")
	if len(message) <= maxErrorBytes {
		return message
	}
	end := maxErrorBytes
	for !utf8.RuneStart(message[end]) {
		end--
	}

	return message[:end]
}

func advanceSchedule(ctx context.Context, monitor models.Monitor) error {
	nextCheckAt := date.Now(ctx).Add(time.Duration(monitor.IntervalSeconds) * time.Second)
	_, err := model.Query[models.Monitor]().
		WhereEq("id", monitor.ID).
		WhereEq("is_paused", false).
		WhereEq("next_check_at", *monitor.NextCheckAt).
		Update(ctx, db.Values{"next_check_at": nextCheckAt})

	return err
}

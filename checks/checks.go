package checks

import (
	"context"
	"errors"
	"fmt"
	"net"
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

type Dialer func(ctx context.Context, network, address string) (net.Conn, error)

// A tick fires a fraction of a second either side of a due time, and waiting for
// the next one would delay the check by a whole tick.
const scheduleTolerance = time.Second

func RunDueChecks(ctx context.Context) error {
	return RunDueChecksWith(ctx, publicHTTPTransport, dialPublic)
}

func RunDueChecksWith(ctx context.Context, transport http.RoundTripper, dial Dialer) error {
	due, err := model.Query[models.Monitor]().
		WhereEq("is_paused", false).
		WhereLe("next_check_at", date.Now(ctx).Add(scheduleTolerance)).
		OrderBy("next_check_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	// Returning a monitor's error to task.Map would cancel every other team's checks.
	failures, err := task.Map(ctx, due, 10, func(ctx context.Context, monitor models.Monitor) (error, error) {
		return run(ctx, monitor, transport, dial), nil
	})

	return errors.Join(err, errors.Join(failures...))
}

func run(ctx context.Context, monitor models.Monitor, transport http.RoundTripper, dial Dialer) error {
	started := time.Now()
	check := models.Check{
		MonitorID: monitor.ID,
		CheckedAt: date.Now(ctx),
	}
	if monitor.Type == models.MonitorTypeTCP {
		check = probeTCP(ctx, monitor, dial, check)
	} else {
		check = probeHTTP(ctx, monitor, transport, check)
	}
	check.LatencyMS = time.Since(started).Milliseconds()

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &check); err != nil {
			return err
		}

		return advanceSchedule(ctx, monitor, check.CheckedAt)
	})
}

func probeHTTP(ctx context.Context, monitor models.Monitor, transport http.RoundTripper, check models.Check) models.Check {
	res, requestErr := httpclient.Timeout(requestTimeout(monitor.TimeoutSeconds)).
		Transport(transport).
		Get(ctx, monitor.Target)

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

	return check
}

// A TCP monitor only proves that the port accepts a connection.
func probeTCP(ctx context.Context, monitor models.Monitor, dial Dialer, check models.Check) models.Check {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout(monitor.TimeoutSeconds))
	defer cancel()

	conn, err := dial(ctx, "tcp", monitor.Target)
	if err != nil {
		check.Error = new(storableError(err))

		return check
	}
	conn.Close()
	check.Ok = true

	return check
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

func advanceSchedule(ctx context.Context, monitor models.Monitor, checkedAt time.Time) error {
	// Counting from the previous due time, not from completion, keeps the cadence.
	// Periods missed before this check started are skipped rather than replayed.
	interval := time.Duration(monitor.IntervalSeconds) * time.Second
	periods := checkedAt.Sub(*monitor.NextCheckAt)/interval + 1
	nextCheckAt := monitor.NextCheckAt.Add(periods * interval)
	_, err := model.Query[models.Monitor]().
		WhereEq("id", monitor.ID).
		WhereEq("is_paused", false).
		WhereEq("next_check_at", *monitor.NextCheckAt).
		Update(ctx, db.Values{"next_check_at": nextCheckAt})

	return err
}

package checks

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/task"

	"app/events"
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
	return RunDueChecksWithBudget(ctx, transport, dial, dueChecksBudget)
}

// RunDueChecksWithBudget stops starting monitors once budget has passed since the sweep began.
func RunDueChecksWithBudget(ctx context.Context, transport http.RoundTripper, dial Dialer, budget time.Duration) error {
	started := time.Now()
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
	var broadcasts broadcastFailures
	failures, err := task.Map(ctx, due, 10, func(ctx context.Context, monitor models.Monitor) (error, error) {
		// Monitors not started within the budget stay due for the next sweep.
		if budgetExhausted(started, budget) {
			return nil, nil
		}

		return run(ctx, monitor, transport, dial, &broadcasts), nil
	})
	broadcasts.report(ctx)

	return errors.Join(err, errors.Join(failures...))
}

func run(ctx context.Context, monitor models.Monitor, transport http.RoundTripper, dial Dialer, broadcasts *broadcastFailures) error {
	checkedAt := date.Now(ctx)
	claimed, err := claimSchedule(ctx, monitor, checkedAt)
	if err != nil || !claimed {
		return err
	}

	started := time.Now()
	check := models.Check{
		MonitorID:   monitor.ID,
		CheckedAt:   checkedAt,
		Target:      new(monitor.Target),
		MonitorType: new(monitor.Type),
	}
	var expiresAt *time.Time
	var sslErr error
	switch monitor.Type {
	case models.MonitorTypeTCP:
		check = probeTCP(ctx, monitor, dial, check)
	case models.MonitorTypeSSL:
		check, expiresAt, sslErr = probeSSL(ctx, monitor, dial, sslRoots(transport), check)
	default:
		check = probeHTTP(ctx, monitor, transport, check)
	}
	check.LatencyMS = time.Since(started).Milliseconds()

	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Locking the monitor before the insert keeps PostgreSQL from deadlocking
		// between two checks of the same monitor.
		locked, found, err := lockMonitor(ctx, monitor.ID)
		if err != nil {
			return err
		}
		// A plain error keeps a deleted monitor from reading as a 404 for the whole sweep.
		if !found {
			return fmt.Errorf("monitor %d was deleted before its check was saved", monitor.ID)
		}
		if locked.Type == models.MonitorTypeSSL {
			wasFailing, err := lastCheckFailed(ctx, locked.ID)
			if err != nil {
				return err
			}
			if err := model.Create(ctx, &check); err != nil {
				return err
			}
			if err := trackSSLFailure(ctx, locked, check, sslErr, wasFailing); err != nil {
				return err
			}
			if err := trackSSLRecovery(ctx, locked, check, wasFailing); err != nil {
				return err
			}

			return trackSSLExpiry(ctx, locked, check, expiresAt)
		}
		if err := model.Create(ctx, &check); err != nil {
			return err
		}

		return trackIncident(ctx, locked, check)
	})
	// A listener of an incident event that fails after the commit is reported by db.Transaction,
	// which returns nil, so the saved check still gets its broadcast.
	if err != nil {
		return err
	}

	// Broadcasting after the commit means the reload sees the saved check and incident.
	// The result is already saved, so a failed broadcast must not fail the sweep or skip its heartbeat.
	broadcastCtx, cancel := context.WithTimeout(ctx, broadcastTimeout)
	broadcastStarted := time.Now()
	dispatchErr := event.Dispatch(broadcastCtx, events.MonitorChecked{MonitorID: monitor.ID, TeamID: monitor.TeamID, Ok: check.Ok})
	cancel()
	slog.InfoContext(ctx, "Monitor check broadcast finished",
		"monitor_id", monitor.ID,
		"duration_ms", time.Since(broadcastStarted).Milliseconds(),
		"succeeded", dispatchErr == nil,
		"connection", config.From(ctx).Broadcasting.Connection,
	)
	if dispatchErr != nil {
		broadcasts.add(monitor.ID, fmt.Errorf("monitor %d: broadcasting its check failed: %w", monitor.ID, dispatchErr))
	}

	return nil
}

// The HTTP transport carries the roots only in tests, which trust their own CA.
// Production's transport leaves them unset, so the handshake uses the system pool.
func sslRoots(transport http.RoundTripper) *x509.CertPool {
	if t, ok := transport.(*http.Transport); ok && t.TLSClientConfig != nil {
		return t.TLSClientConfig.RootCAs
	}

	return nil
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

// Claiming before the probe means a sweep that read the same due row finds it
// already moved on, so one due time produces one check. The conditional update
// also keeps a pause or a newer schedule that lands during the probe.
func claimSchedule(ctx context.Context, monitor models.Monitor, checkedAt time.Time) (bool, error) {
	// Counting from the previous due time, not from the sweep, keeps the cadence.
	// Periods missed before this check started are skipped rather than replayed.
	interval := time.Duration(monitor.IntervalSeconds) * time.Second
	periods := checkedAt.Sub(*monitor.NextCheckAt)/interval + 1
	nextCheckAt := monitor.NextCheckAt.Add(periods * interval)
	claimed, err := model.Query[models.Monitor]().
		WhereEq("id", monitor.ID).
		WhereEq("is_paused", false).
		WhereEq("next_check_at", *monitor.NextCheckAt).
		Update(ctx, db.Values{"next_check_at": nextCheckAt})

	return claimed > 0, err
}

// dueChecksBudget leaves room under the HTTP route timeout for the checks already
// in flight, which may take up to a full requestTimeout each.
const dueChecksBudget = 150 * time.Second

// broadcastTimeout bounds a publish that ignores its own timeout, so one stalled connection cannot hold the sweep.
// Reverb's 2s timeout (bootstrap/app.go) ends first, so this only matters for other connections.
const broadcastTimeout = 5 * time.Second

func budgetExhausted(started time.Time, budget time.Duration) bool {
	return time.Since(started) >= budget
}

// maxListedMonitorIDs caps how many failed monitor IDs the sweep report lists.
const maxListedMonitorIDs = 20

// broadcastFailures collects the failed broadcasts of one sweep. Monitors run in
// parallel, so the count is locked, and the sweep reports a single error for all of them.
// The listed IDs are the smallest ones, so the report does not depend on run order.
type broadcastFailures struct {
	mu         sync.Mutex
	count      int
	first      error
	monitorIDs []int64
}

func (f *broadcastFailures) add(monitorID int64, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.count == 0 {
		f.first = err
	}
	f.count++
	f.monitorIDs = append(f.monitorIDs, monitorID)
	sort.Slice(f.monitorIDs, func(i, j int) bool { return f.monitorIDs[i] < f.monitorIDs[j] })
	if len(f.monitorIDs) > maxListedMonitorIDs {
		f.monitorIDs = f.monitorIDs[:maxListedMonitorIDs]
	}
}

// reportError returns nil when every broadcast went out, otherwise one error that
// counts the failures, lists their monitor IDs, and wraps the first.
func (f *broadcastFailures) reportError() error {
	if f.count == 0 {
		return nil
	}

	ids := make([]string, len(f.monitorIDs))
	for i, id := range f.monitorIDs {
		ids[i] = strconv.FormatInt(id, 10)
	}
	listed := strings.Join(ids, ", ")
	if omitted := f.count - len(f.monitorIDs); omitted > 0 {
		listed += fmt.Sprintf(" ほか %d 件", omitted)
	}

	return fmt.Errorf("%d broadcast(s) of this sweep's checks failed (monitors: %s), the first: %w", f.count, listed, f.first)
}

func (f *broadcastFailures) report(ctx context.Context) {
	if err := f.reportError(); err != nil {
		laravel.Report(ctx, err)
	}
}

package checks

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"math"
	"net"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// Descending, so the last threshold that covers daysLeft is the tightest.
var sslWarningThresholds = []int64{30, 14, 7}

// The handshake verifies the chain and hostname, so an expired certificate fails
// the check. A nil roots pool means the system pool. The returned error is the
// failure behind a failed check, so the caller can tell an expired certificate apart.
func probeSSL(ctx context.Context, monitor models.Monitor, dial Dialer, roots *x509.CertPool, check models.Check) (models.Check, *time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout(monitor.TimeoutSeconds))
	defer cancel()

	host, _, err := net.SplitHostPort(monitor.Target)
	if err != nil {
		check.Error = new(storableError(err))

		return check, nil, err
	}
	conn, err := dial(ctx, "tcp", monitor.Target)
	if err != nil {
		check.Error = new(storableError(err))

		return check, nil, err
	}
	tlsConn := tls.Client(conn, &tls.Config{ServerName: host, RootCAs: roots})
	defer tlsConn.Close()
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		check.Error = new(storableError(err))

		return check, nil, err
	}

	expiresAt := tlsConn.ConnectionState().PeerCertificates[0].NotAfter
	check.Ok = true

	return check, &expiresAt, nil
}

// lastCheckFailed reports whether the newest saved check is a failed ssl check. A failure
// saved while the monitor had another type is not an ssl failure, so it does not count.
func lastCheckFailed(ctx context.Context, monitorID int64) (bool, error) {
	last, err := model.Query[models.Check]().
		WhereEq("monitor_id", monitorID).
		Latest("checked_at").
		OrderByDesc("id").
		Limit(1).
		Get(ctx)
	if err != nil || len(last) == 0 {
		return false, err
	}

	sslCheck := last[0].MonitorType != nil && *last[0].MonitorType == models.MonitorTypeSSL

	return sslCheck && !last[0].Ok, nil
}

// An ssl check that fails does not open an incident, so this notice is the only
// alert for it. It fires when the failure starts, not on each failed check after it.
func trackSSLFailure(ctx context.Context, monitor models.Monitor, check models.Check, probeErr error, wasFailing bool) error {
	if check.Ok || wasFailing || monitor.IsPaused || check.Target == nil || *check.Target != monitor.Target {
		return nil
	}

	var invalid x509.CertificateInvalidError
	expired := errors.As(probeErr, &invalid) && invalid.Reason == x509.Expired

	return event.Dispatch(ctx, events.SSLCheckFailed{MonitorID: monitor.ID, TeamID: monitor.TeamID, Expired: expired})
}

// Like trackSSLFailure, this fires once per change, on the first passing check after a failed ssl check.
func trackSSLRecovery(ctx context.Context, monitor models.Monitor, check models.Check, wasFailing bool) error {
	if !check.Ok || !wasFailing || monitor.IsPaused || check.Target == nil || *check.Target != monitor.Target {
		return nil
	}

	return event.Dispatch(ctx, events.SSLCheckRecovered{MonitorID: monitor.ID, TeamID: monitor.TeamID})
}

func sslWarning(warnedWithinDays, daysLeft int64) (int64, bool) {
	var threshold int64
	for _, t := range sslWarningThresholds {
		if daysLeft <= t {
			threshold = t
		}
	}
	if threshold == 0 {
		return 0, false
	}
	if warnedWithinDays != 0 && threshold >= warnedWithinDays {
		return warnedWithinDays, false
	}

	return threshold, true
}

func trackSSLExpiry(ctx context.Context, monitor models.Monitor, check models.Check, expiresAt *time.Time) error {
	if monitor.IsPaused || expiresAt == nil || check.Target == nil || *check.Target != monitor.Target {
		return nil
	}

	// A renewed certificate starts its warnings over, even when it still falls within a threshold.
	warned := monitor.SSLWarnedWithinDays
	if monitor.SSLExpiresAt == nil || monitor.SSLExpiresAt.Unix() != expiresAt.Unix() {
		warned = 0
	}
	daysLeft := int64(math.Floor(expiresAt.Sub(check.CheckedAt).Hours() / 24))
	warnedWithinDays, fire := sslWarning(warned, daysLeft)
	if _, err := model.Query[models.Monitor]().
		WhereEq("id", monitor.ID).
		Update(ctx, db.Values{"ssl_expires_at": *expiresAt, "ssl_warned_within_days": warnedWithinDays}); err != nil {
		return err
	}
	if !fire {
		return nil
	}

	return event.Dispatch(ctx, events.SSLExpiringSoon{
		MonitorID: monitor.ID,
		TeamID:    monitor.TeamID,
		ExpiresAt: *expiresAt,
		DaysLeft:  daysLeft,
	})
}

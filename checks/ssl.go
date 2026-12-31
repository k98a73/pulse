package checks

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"math"
	"net"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// sslWarningThresholds are the days left at which a certificate is reported, loosest first.
var sslWarningThresholds = []int64{30, 14, 7}

// probeSSL completes a TLS handshake and reads the leaf certificate's expiry. The
// handshake verifies the chain and hostname, so a certificate that has already
// expired fails the check instead of reporting an expiry date. A nil roots pool
// means the system pool.
func probeSSL(ctx context.Context, monitor models.Monitor, dial Dialer, roots *x509.CertPool, check models.Check) (models.Check, *time.Time) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout(monitor.TimeoutSeconds))
	defer cancel()

	host, _, err := net.SplitHostPort(monitor.Target)
	if err != nil {
		check.Error = new(storableError(err))

		return check, nil
	}
	conn, err := dial(ctx, "tcp", monitor.Target)
	if err != nil {
		check.Error = new(storableError(err))

		return check, nil
	}
	tlsConn := tls.Client(conn, &tls.Config{ServerName: host, RootCAs: roots})
	defer tlsConn.Close()
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		check.Error = new(storableError(err))

		return check, nil
	}

	expiresAt := tlsConn.ConnectionState().PeerCertificates[0].NotAfter
	check.Ok = true

	return check, &expiresAt
}

// sslWarning returns the warning state to store and whether this check crosses into a
// tighter threshold than the one already reported. A certificate outside every threshold
// stores 0, so a renewal re-arms the warnings.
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

// trackSSLExpiry runs in the same transaction as the check, after lockMonitor. ssl
// monitors warn about expiry and never open an incident.
func trackSSLExpiry(ctx context.Context, monitor models.Monitor, checkedAt time.Time, expiresAt *time.Time) error {
	if monitor.IsPaused || expiresAt == nil {
		return nil
	}

	daysLeft := int64(math.Floor(expiresAt.Sub(checkedAt).Hours() / 24))
	warnedWithinDays, fire := sslWarning(monitor.SSLWarnedWithinDays, daysLeft)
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

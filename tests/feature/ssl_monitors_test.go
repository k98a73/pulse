package feature_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/checks"
	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestUsersCanRegisterAnSSLMonitor(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit an ssl monitor for a host and port.
	// Then: the monitor is saved as ssl with no keyword.
	client.ActingAs(&user).
		Post("/monitors", monitorForm(map[string]string{
			"type":            models.MonitorTypeSSL,
			"target":          "example.com:443",
			"expected_status": "",
		})).
		AssertRedirectContains("/monitors/")

	client.AssertDatabaseHas("monitors", db.Values{
		"team_id": user.TeamID,
		"type":    "ssl",
		"target":  "example.com:443",
		"keyword": nil,
	})
}

func TestSSLMonitorRecordsExpiryAndWarnsWithoutAnIncident(t *testing.T) {
	// Given: a TLS server whose certificate expires in 10 days, trusted by the sweep's transport.
	server, roots := tlsServerExpiringIn(t, 10*24*time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	dial := func(ctx context.Context, network, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, network, server.Listener.Addr().String())
	}

	// When: the sweep runs.
	if err := checks.RunDueChecksWith(client.Context(), transport, dial); err != nil {
		t.Fatal(err)
	}

	// Then: the expiry is stored, the warning fires once at the 14 day threshold, and no incident opens.
	client.AssertDatabaseHas("monitors", db.Values{"id": monitor.ID, "ssl_warned_within_days": 14})
	dispatched.AssertDispatchedTimes[events.SSLExpiringSoon](1)
	dispatched.AssertDispatchedTimes[events.MonitorDown](0)
	if found := monitorChecks(t, client, monitor); len(found) != 1 || !found[0].Ok {
		t.Fatalf("expected one successful check, got %+v", found)
	}
}

func tlsServerExpiringIn(t *testing.T, validFor time.Duration) (*httptest.Server, *x509.CertPool) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "example.com"},
		DNSNames:     []string{"example.com"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(validFor),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)

	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	server.StartTLS()
	t.Cleanup(server.Close)

	return server, roots
}

func TestRenewedSSLCertificateWarnsAgainWithinAThreshold(t *testing.T) {
	// Given: a monitor that warned at 7 days for the previous certificate, and a renewed certificate
	// that is 20 days from expiry.
	server, roots := tlsServerExpiringIn(t, 20*24*time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
		m.SSLExpiresAt = new(client.Now().Add(5 * 24 * time.Hour))
		m.SSLWarnedWithinDays = 7
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	dial := func(ctx context.Context, network, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, network, server.Listener.Addr().String())
	}

	// When: the sweep runs against the renewed certificate.
	if err := checks.RunDueChecksWith(client.Context(), transport, dial); err != nil {
		t.Fatal(err)
	}

	// Then: the 30 day warning fires once for the new certificate.
	client.AssertDatabaseHas("monitors", db.Values{"id": monitor.ID, "ssl_warned_within_days": 30})
	dispatched.AssertDispatchedTimes[events.SSLExpiringSoon](1)
}

func TestSSLConnectionFailureOpensNoIncident(t *testing.T) {
	// Given: a due ssl monitor whose host refuses connections.
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	dial := refusingDialer

	// When: two checks in a row fail.
	runSSLSweep(t, client, dial, nil)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, dial, nil)

	// Then: both checks are saved as failed, no incident opens, and no MonitorDown fires.
	found := monitorChecks(t, client, monitor)
	if len(found) != 2 {
		t.Fatalf("got %d checks, want 2", len(found))
	}
	for _, check := range found {
		if check.Ok || check.Error == nil {
			t.Fatalf("expected a failed check with an error, got %+v", check)
		}
	}
	if incidents := incidentsOf(t, client, monitor); len(incidents) != 0 {
		t.Fatalf("got %d incidents, want 0", len(incidents))
	}
	dispatched.AssertNotDispatched[events.MonitorDown]()
}

func TestExpiredSSLCertificateOpensNoIncident(t *testing.T) {
	// Given: a due ssl monitor whose certificate expired an hour ago, trusted by the sweep's transport.
	server, roots := tlsServerExpiringIn(t, -time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	dial := dialerTo(server.Listener.Addr().String())

	// When: two checks in a row fail the handshake.
	runSSLSweep(t, client, dial, transport)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, dial, transport)

	// Then: both checks are saved as failed, no expiry is recorded, no incident opens, and no MonitorDown fires.
	found := monitorChecks(t, client, monitor)
	if len(found) != 2 {
		t.Fatalf("got %d checks, want 2", len(found))
	}
	for _, check := range found {
		if check.Ok || check.Error == nil {
			t.Fatalf("expected a failed check with an error, got %+v", check)
		}
	}
	client.AssertDatabaseHas("monitors", db.Values{"id": monitor.ID, "ssl_expires_at": nil})
	if incidents := incidentsOf(t, client, monitor); len(incidents) != 0 {
		t.Fatalf("got %d incidents, want 0", len(incidents))
	}
	dispatched.AssertNotDispatched[events.MonitorDown]()
}

func TestSSLConnectionFailureDoesNotResolveAnIncidentAlreadyOpen(t *testing.T) {
	// Given: an ssl monitor that still has an open incident. Changing the type closes incidents,
	// so this state is only reachable by writing the row directly.
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	seedOpenIncident(t, client, monitor)

	// When: the connection fails.
	runSSLSweep(t, client, refusingDialer, nil)

	// Then: the incident stays as it was, and MonitorRecovered does not fire.
	if found := incidentsOf(t, client, monitor); len(found) != 1 || found[0].ResolvedAt != nil {
		t.Fatalf("incident should stay open: %+v", found)
	}
	dispatched.AssertNotDispatched[events.MonitorRecovered]()
}

func TestExpiredSSLCertificateDoesNotResolveAnIncidentAlreadyOpen(t *testing.T) {
	// Given: an ssl monitor with an open incident, whose certificate has expired.
	// Changing the type closes incidents, so this state is only reachable by writing the row directly.
	server, roots := tlsServerExpiringIn(t, -time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	seedOpenIncident(t, client, monitor)
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}

	// When: the handshake fails on the expired certificate.
	runSSLSweep(t, client, dialerTo(server.Listener.Addr().String()), transport)

	// Then: the incident stays as it was, and MonitorRecovered does not fire.
	if found := incidentsOf(t, client, monitor); len(found) != 1 || found[0].ResolvedAt != nil {
		t.Fatalf("incident should stay open: %+v", found)
	}
	dispatched.AssertNotDispatched[events.MonitorRecovered]()
}

func refusingDialer(_ context.Context, _, _ string) (net.Conn, error) {
	return nil, errors.New("connection refused")
}

func dialerTo(addr string) checks.Dialer {
	return func(ctx context.Context, network, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, network, addr)
	}
}

// runSSLSweep uses a default transport when none is given, since only the SSL path is under test.
func runSSLSweep(t *testing.T, client *laraveltest.Client, dial checks.Dialer, transport http.RoundTripper) {
	t.Helper()

	if transport == nil {
		transport = http.DefaultTransport
	}
	if err := checks.RunDueChecksWith(client.Context(), transport, dial); err != nil {
		t.Fatal(err)
	}
}

func makeDueAgain(t *testing.T, client *laraveltest.Client, monitor models.Monitor) {
	t.Helper()

	if _, err := db.Table("monitors").WhereEq("id", monitor.ID).Update(client.Context(), db.Values{
		"next_check_at": client.Now().Add(-time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
}

func seedOpenIncident(t *testing.T, client *laraveltest.Client, monitor models.Monitor) {
	t.Helper()

	incident := models.Incident{MonitorID: monitor.ID, StartedAt: client.Now()}
	if err := model.Create(client.Context(), &incident); err != nil {
		t.Fatal(err)
	}
}

func TestSSLConnectionFailureAfterAPassingCheckDispatchesOneNotice(t *testing.T) {
	// Given: an ssl monitor whose last check passed.
	server, roots := tlsServerExpiringIn(t, 90*24*time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	runSSLSweep(t, client, dialerTo(server.Listener.Addr().String()), transport)
	makeDueAgain(t, client, monitor)

	// When: the connection fails, and then fails again on the next check.
	runSSLSweep(t, client, refusingDialer, nil)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, refusingDialer, nil)

	// Then: only the first failure dispatches a notice about a connection failure.
	dispatched.AssertDispatchedTimes[events.SSLCheckFailed](1)
	dispatched.AssertDispatched[events.SSLCheckFailed](func(e events.SSLCheckFailed) bool {
		return !e.Expired && e.MonitorID == monitor.ID
	})
}

func TestExpiredSSLCertificateDispatchesOneExpiryNotice(t *testing.T) {
	// Given: an ssl monitor whose certificate expired an hour ago, trusted by the sweep's transport.
	server, roots := tlsServerExpiringIn(t, -time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}

	// When: two checks in a row fail the handshake.
	runSSLSweep(t, client, dialerTo(server.Listener.Addr().String()), transport)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, dialerTo(server.Listener.Addr().String()), transport)

	// Then: one notice is dispatched, and it says the certificate expired.
	dispatched.AssertDispatchedTimes[events.SSLCheckFailed](1)
	dispatched.AssertDispatched[events.SSLCheckFailed](func(e events.SSLCheckFailed) bool {
		return e.Expired && e.MonitorID == monitor.ID
	})
}

func TestSSLFailureStartingAgainAfterRecoveryDispatchesAgain(t *testing.T) {
	// Given: an ssl monitor that fails, recovers, and then fails again.
	server, roots := tlsServerExpiringIn(t, 90*24*time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	healthy := dialerTo(server.Listener.Addr().String())

	// When: the checks run fail, pass, fail.
	runSSLSweep(t, client, refusingDialer, nil)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, healthy, transport)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, refusingDialer, nil)

	// Then: each start of a failure dispatches one notice.
	dispatched.AssertDispatchedTimes[events.SSLCheckFailed](2)
}

func TestSSLFailureAfterAnHTTPFailureDispatchesOneNotice(t *testing.T) {
	// Given: a monitor that failed as an http monitor, and was then changed to ssl with the same target.
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "127.0.0.1:1", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeHTTP
	})
	runSSLSweep(t, client, refusingDialer, nil)
	if _, err := db.Table("monitors").WhereEq("id", monitor.ID).Update(client.Context(), db.Values{
		"type": models.MonitorTypeSSL,
	}); err != nil {
		t.Fatal(err)
	}
	makeDueAgain(t, client, monitor)

	// When: the first ssl check fails to connect.
	runSSLSweep(t, client, refusingDialer, nil)

	// Then: the failure of the http check does not suppress the notice for the first ssl failure.
	dispatched.AssertDispatchedTimes[events.SSLCheckFailed](1)
}

func TestSSLRecoveryAfterAFailureDispatchesOneNotice(t *testing.T) {
	// Given: an ssl monitor that fails, and then passes.
	server, roots := tlsServerExpiringIn(t, 90*24*time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}

	// When: the connection fails, then the next check passes.
	runSSLSweep(t, client, refusingDialer, nil)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, dialerTo(server.Listener.Addr().String()), transport)

	// Then: one recovery notice is dispatched for the monitor.
	dispatched.AssertDispatchedTimes[events.SSLCheckRecovered](1)
	dispatched.AssertDispatched[events.SSLCheckRecovered](func(e events.SSLCheckRecovered) bool {
		return e.MonitorID == monitor.ID
	})
}

func TestSSLPassingChecksDispatchNoRecoveryNotice(t *testing.T) {
	// Given: an ssl monitor that keeps passing.
	server, roots := tlsServerExpiringIn(t, 90*24*time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	healthy := dialerTo(server.Listener.Addr().String())

	// When: two checks in a row pass.
	runSSLSweep(t, client, healthy, transport)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, healthy, transport)

	// Then: no recovery notice is dispatched.
	dispatched.AssertDispatchedTimes[events.SSLCheckRecovered](0)
}

func TestSSLRecoveryAfterRepeatedFailuresDispatchesOneNotice(t *testing.T) {
	// Given: an ssl monitor whose checks fail twice before passing.
	server, roots := tlsServerExpiringIn(t, 90*24*time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}

	// When: the checks fail, fail again, and then pass.
	runSSLSweep(t, client, refusingDialer, nil)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, refusingDialer, nil)
	makeDueAgain(t, client, monitor)
	runSSLSweep(t, client, dialerTo(server.Listener.Addr().String()), transport)

	// Then: the failure and the recovery each dispatch one notice.
	dispatched.AssertDispatchedTimes[events.SSLCheckFailed](1)
	dispatched.AssertDispatchedTimes[events.SSLCheckRecovered](1)
}

func TestSSLRecoveryAfterAnHTTPFailureDispatchesNoNotice(t *testing.T) {
	// Given: a monitor that failed as an http monitor, and was then changed to ssl with the same target.
	server, roots := tlsServerExpiringIn(t, 90*24*time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "127.0.0.1:1", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeHTTP
	})
	runSSLSweep(t, client, refusingDialer, nil)
	if _, err := db.Table("monitors").WhereEq("id", monitor.ID).Update(client.Context(), db.Values{
		"type": models.MonitorTypeSSL,
	}); err != nil {
		t.Fatal(err)
	}
	makeDueAgain(t, client, monitor)

	// When: the first ssl check passes.
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	runSSLSweep(t, client, dialerTo(server.Listener.Addr().String()), transport)

	// Then: the earlier http failure does not count as an ssl failure to recover from.
	dispatched.AssertDispatchedTimes[events.SSLCheckRecovered](0)
}

func TestSSLRecoveryDoesNotResolveAnOpenIncident(t *testing.T) {
	// Given: an ssl monitor that fails, with an incident already open.
	server, roots := tlsServerExpiringIn(t, 90*24*time.Hour)
	client := tests.New(t)
	dispatched := eventtest.New(client)
	monitor := dueMonitor(client, "example.com:443", func(_ *factory.Faker, m *models.Monitor) {
		m.Type = models.MonitorTypeSSL
	})
	seedOpenIncident(t, client, monitor)
	runSSLSweep(t, client, refusingDialer, nil)
	makeDueAgain(t, client, monitor)

	// When: the check passes again.
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}
	runSSLSweep(t, client, dialerTo(server.Listener.Addr().String()), transport)

	// Then: the recovery notice is sent, but the incident stays open and no MonitorRecovered is dispatched.
	dispatched.AssertDispatchedTimes[events.SSLCheckRecovered](1)
	if found := incidentsOf(t, client, monitor); len(found) != 1 || found[0].ResolvedAt != nil {
		t.Fatalf("incident should stay open: %+v", found)
	}
	dispatched.AssertNotDispatched[events.MonitorRecovered]()
}

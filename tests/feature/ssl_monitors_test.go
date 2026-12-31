package feature_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/factory"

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

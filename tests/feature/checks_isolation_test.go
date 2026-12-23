package feature_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/checks"
	"app/models"
	"app/tests"
)

func TestRunDueChecksBoundsTheStoredError(t *testing.T) {
	// Given: an unreachable target with a very long path, as an older row may hold.
	client := tests.New(t)
	server := httptest.NewServer(http.NotFoundHandler())
	target := server.URL + "/" + strings.Repeat("é", 5000)
	server.Close()
	monitor := dueMonitor(client, target)

	// When: the sweep runs.
	runDueChecks(t, client)

	// Then: the stored error is short and still valid UTF-8.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 || found[0].Error == nil {
		t.Fatalf("expected one failed check, got %+v", found)
	}
	if len(*found[0].Error) > 1000 || !utf8.ValidString(*found[0].Error) {
		t.Errorf("expected a valid error of at most 1000 bytes, got %d bytes", len(*found[0].Error))
	}
}

func TestRunDueChecksStripsNULBytesFromTheStoredError(t *testing.T) {
	// Given: a TLS target whose certificate name carries a NUL byte, which
	// ends up in the hostname error and which PostgreSQL cannot store.
	client := tests.New(t)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "probe"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"bad\x00name.example.com"},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	server.StartTLS()
	t.Cleanup(server.Close)
	monitor := dueMonitor(client, "https://status.example.com")
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: x509.NewCertPool()},
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, network, server.Listener.Addr().String())
		},
	}

	// When: the sweep runs.
	if err := checks.RunDueChecksWith(client.Context(), transport, testDialer); err != nil {
		t.Fatal(err)
	}

	// Then: the failure is recorded without the NUL byte.
	found := monitorChecks(t, client, monitor)
	if len(found) != 1 || found[0].Error == nil {
		t.Fatalf("expected one failed check, got %+v", found)
	}
	if !strings.Contains(*found[0].Error, "badname.example.com") || strings.ContainsRune(*found[0].Error, 0) {
		t.Errorf("expected the certificate name without NUL, got %q", *found[0].Error)
	}
}

func TestRunDueChecksKeepsCheckingWhenOneResultCannotBeSaved(t *testing.T) {
	// Given: a monitor deleted while its check is in flight, and more healthy
	// monitors than there are workers queued behind it.
	client := tests.New(t)
	var doomed models.Monitor
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/doomed" {
			if err := model.Delete(client.Context(), &doomed); err != nil {
				t.Errorf("deleting monitor: %v", err)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}))
	t.Cleanup(server.Close)

	doomed = dueMonitor(client, server.URL+"/doomed", func(_ *factory.Faker, m *models.Monitor) {
		m.NextCheckAt = new(client.Now().Add(-time.Hour))
	})
	healthy := make([]models.Monitor, 15)
	for i := range healthy {
		healthy[i] = dueMonitor(client, server.URL)
	}

	// When: the sweep runs.
	err := checks.RunDueChecksWith(client.Context(), http.DefaultTransport, testDialer)

	// Then: the failure is reported, and every healthy monitor is still checked.
	if err == nil {
		t.Error("expected the save failure to be returned")
	}
	for _, monitor := range healthy {
		if found := monitorChecks(t, client, monitor); len(found) != 1 || !found[0].Ok {
			t.Errorf("monitor %d: expected one ok check, got %+v", monitor.ID, found)
		}
	}
}

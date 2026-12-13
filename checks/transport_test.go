package checks

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

func TestBoundedBodyAllowsABodyAtTheLimit(t *testing.T) {
	body := &boundedBody{body: io.NopCloser(strings.NewReader("abc")), limit: 3}

	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abc" {
		t.Errorf("expected full body, got %q", got)
	}
}

func TestBoundedBodyRejectsABodyOverTheLimit(t *testing.T) {
	body := &boundedBody{body: io.NopCloser(strings.NewReader("abcd")), limit: 3}

	_, err := io.ReadAll(body)
	if !errors.Is(err, errResponseBodyTooLarge) {
		t.Fatalf("expected body-limit error, got %v", err)
	}
}

func TestBoundedBodyTransportWrapsTheResponseBody(t *testing.T) {
	transport := boundedBodyTransport{base: roundTripperFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{Body: io.NopCloser(strings.NewReader(strings.Repeat("x", responseBodyLimit+1)))}, nil
	})}

	res, err := transport.RoundTrip(&http.Request{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.ReadAll(res.Body)
	if !errors.Is(err, errResponseBodyTooLarge) {
		t.Fatalf("expected wrapped body to enforce the limit, got %v", err)
	}
}

func TestBoundedBodyTransportReturnsABaseError(t *testing.T) {
	baseErr := errors.New("base transport failed")
	transport := boundedBodyTransport{base: roundTripperFunc(func(*http.Request) (*http.Response, error) {
		return nil, baseErr
	})}

	_, err := transport.RoundTrip(&http.Request{})
	if !errors.Is(err, baseErr) {
		t.Fatalf("expected base error, got %v", err)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestPublicDialEndpointsPinResolvedIPs(t *testing.T) {
	endpoints, err := publicDialEndpoints(context.Background(), "pinned.example", "443", func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("1.1.1.1")}, {IP: net.ParseIP("8.8.8.8")}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"1.1.1.1:443", "8.8.8.8:443"}
	if len(endpoints) != len(want) {
		t.Fatalf("expected %d endpoints, got %d", len(want), len(endpoints))
	}
	for i := range want {
		if endpoints[i] != want[i] {
			t.Errorf("endpoint %d: expected %q, got %q", i, want[i], endpoints[i])
		}
	}
}

func TestPublicDialEndpointsAcceptAPublicIPLiteral(t *testing.T) {
	endpoints, err := publicDialEndpoints(context.Background(), "1.1.1.1", "443", func(context.Context, string) ([]net.IPAddr, error) {
		t.Fatal("lookup should not run for an IP literal")
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(endpoints) != 1 || endpoints[0] != "1.1.1.1:443" {
		t.Fatalf("expected pinned IP endpoint, got %v", endpoints)
	}
}

func TestPublicDialEndpointsRejectANonPublicIPLiteral(t *testing.T) {
	_, err := publicDialEndpoints(context.Background(), "127.0.0.1", "443", func(context.Context, string) ([]net.IPAddr, error) {
		t.Fatal("lookup should not run for an IP literal")
		return nil, nil
	})
	if err == nil || !strings.Contains(err.Error(), "not a public address") {
		t.Fatalf("expected non-public-address error, got %v", err)
	}
}

func TestResolvePublicIPsReturnsPublicAnswers(t *testing.T) {
	resolved, err := resolvePublicIPs(context.Background(), "public.example", func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("1.1.1.1")}, {IP: net.ParseIP("8.8.8.8")}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved) != 2 {
		t.Fatalf("expected 2 addresses, got %d", len(resolved))
	}
}

func TestResolvePublicIPsRejectsAPrivateAnswer(t *testing.T) {
	_, err := resolvePublicIPs(context.Background(), "rebinding.example", func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("1.1.1.1")}, {IP: net.ParseIP("192.168.1.1")}}, nil
	})
	if err == nil || !strings.Contains(err.Error(), "non-public address") {
		t.Fatalf("expected non-public-address error, got %v", err)
	}
}

func TestResolvePublicIPsRejectsAnEmptyAnswer(t *testing.T) {
	_, err := resolvePublicIPs(context.Background(), "empty.example", func(context.Context, string) ([]net.IPAddr, error) {
		return nil, nil
	})
	if err == nil || !strings.Contains(err.Error(), "did not resolve") {
		t.Fatalf("expected no-address error, got %v", err)
	}
}

func TestResolvePublicIPsReturnsALookupError(t *testing.T) {
	lookupErr := errors.New("lookup failed")
	_, err := resolvePublicIPs(context.Background(), "broken.example", func(context.Context, string) ([]net.IPAddr, error) {
		return nil, lookupErr
	})
	if !errors.Is(err, lookupErr) {
		t.Fatalf("expected lookup error, got %v", err)
	}
}

func TestBoundedBodyCloseClosesTheUnderlyingBody(t *testing.T) {
	closed := false
	body := &boundedBody{body: closeTrackingReader{Reader: strings.NewReader(""), closed: &closed}, limit: 1}

	if err := body.Close(); err != nil {
		t.Fatal(err)
	}
	if !closed {
		t.Error("expected underlying body to close")
	}
}

type closeTrackingReader struct {
	io.Reader
	closed *bool
}

func (r closeTrackingReader) Close() error {
	*r.closed = true
	return nil
}

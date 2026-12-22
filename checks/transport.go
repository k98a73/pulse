package checks

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"time"

	"app/rules"
)

var publicHTTPTransport = newPublicTransport()

func newPublicTransport() http.RoundTripper {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = dialPublic

	return boundedBodyTransport{base: transport}
}

const responseBodyLimit = 1 << 20

var errResponseBodyTooLarge = errors.New("response body exceeds 1 MiB")

type boundedBodyTransport struct {
	base http.RoundTripper
}

func (t boundedBodyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	res, err := t.base.RoundTrip(req)
	if err != nil || res.Body == nil {
		return res, err
	}
	res.Body = &boundedBody{body: res.Body, limit: responseBodyLimit}

	return res, nil
}

type boundedBody struct {
	body  io.ReadCloser
	limit int64
	read  int64
	done  bool
}

func (b *boundedBody) Read(p []byte) (int, error) {
	if b.done {
		return 0, io.EOF
	}
	if b.read > b.limit {
		return 0, errResponseBodyTooLarge
	}
	if len(p) == 0 {
		return 0, nil
	}

	remaining := b.limit - b.read + 1
	if int64(len(p)) > remaining {
		p = p[:remaining]
	}
	n, err := b.body.Read(p)
	b.read += int64(n)
	if b.read > b.limit {
		return 0, errResponseBodyTooLarge
	}
	if err == io.EOF {
		b.done = true
	}

	return n, err
}

func (b *boundedBody) Close() error {
	return b.body.Close()
}

type lookupIPAddr func(context.Context, string) ([]net.IPAddr, error)

func resolvePublicIPs(ctx context.Context, host string, lookup lookupIPAddr) ([]net.IPAddr, error) {
	resolved, err := lookup(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(resolved) == 0 {
		return nil, errors.New("target did not resolve to an address")
	}

	for _, candidate := range resolved {
		ip, ok := netip.AddrFromSlice(candidate.IP)
		if !ok || !rules.IsPublicAddress(ip) {
			return nil, errors.New("target resolved to a non-public address")
		}
	}

	return resolved, nil
}

func publicDialEndpoints(ctx context.Context, host, port string, lookup lookupIPAddr) ([]string, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		if !rules.IsPublicAddress(ip) {
			return nil, errors.New("target is not a public address")
		}

		return []string{net.JoinHostPort(ip.String(), port)}, nil
	}

	resolved, err := resolvePublicIPs(ctx, host, lookup)
	if err != nil {
		return nil, err
	}

	endpoints := make([]string, len(resolved))
	for i, candidate := range resolved {
		endpoints[i] = net.JoinHostPort(candidate.IP.String(), port)
	}

	return endpoints, nil
}

func dialPublic(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}

	endpoints, err := publicDialEndpoints(ctx, host, port, net.DefaultResolver.LookupIPAddr)
	if err != nil {
		return nil, err
	}

	dialer := net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	var lastErr error
	for _, endpoint := range endpoints {
		conn, err := dialer.DialContext(ctx, network, endpoint)
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}

	return nil, fmt.Errorf("connect to resolved public address: %w", lastErr)
}

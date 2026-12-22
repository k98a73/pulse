package rules

import (
	"context"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/validation"
)

type PublicURL struct{}

func (PublicURL) Validate(_ context.Context, field validation.Field) error {
	if isPublicURL(field.String()) {
		return nil
	}

	return field.Fail("The :attribute field must be a public URL.")
}

func isPublicURL(text string) bool {
	target, err := url.Parse(text)
	if err != nil || target.User != nil {
		return false
	}

	return isPublicHost(target.Hostname())
}

func isPublicHost(name string) bool {
	host := strings.TrimSuffix(strings.ToLower(name), ".")
	if host == "" || isLocalHostname(host) {
		return false
	}
	if address, err := netip.ParseAddr(host); err == nil {
		return IsPublicAddress(address)
	}

	return strings.Contains(host, ".")
}

type PublicHostPort struct{}

func (PublicHostPort) Validate(_ context.Context, field validation.Field) error {
	host, port, err := net.SplitHostPort(field.String())
	if err == nil && isPublicHost(host) && validHostname(host) && validPort(port) {
		return nil
	}

	return field.Fail("The :attribute field must be a public host and port, such as example.com:443.")
}

// Names that are not hostnames would be saved and then fail every check.
func validHostname(host string) bool {
	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}
	for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}

	return true
}

func validPort(text string) bool {
	port, err := strconv.ParseUint(text, 10, 16)

	return err == nil && port > 0
}

func isLocalHostname(host string) bool {
	for _, suffix := range []string{"localhost", "local", "internal", "lan", "corp", "home.arpa", "test", "invalid", "example"} {
		if host == suffix || strings.HasSuffix(host, "."+suffix) {
			return true
		}
	}

	return false
}

func IsPublicAddress(address netip.Addr) bool {
	if address.Zone() != "" {
		return false
	}
	address = address.Unmap()
	if !address.IsValid() || !address.IsGlobalUnicast() || address.IsPrivate() {
		return false
	}
	if address.Is6() && !netip.MustParsePrefix("2000::/3").Contains(address) {
		return false
	}

	for _, prefix := range nonPublicPrefixes {
		if prefix.Contains(address) {
			return false
		}
	}

	return true
}

var nonPublicPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("224.0.0.0/4"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

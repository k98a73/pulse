package checks

import (
	"testing"
	"time"
)

func TestRequestTimeoutIsAlwaysBounded(t *testing.T) {
	// Given: stored timeouts, including values older validation let through.
	for seconds, expected := range map[int64]time.Duration{
		-1:      time.Minute,
		0:       time.Minute,
		1:       time.Second,
		60:      time.Minute,
		61:      time.Minute,
		1 << 55: time.Minute,
	} {
		// When: the request timeout is derived.
		// Then: it never exceeds one minute and is never unlimited.
		if got := requestTimeout(seconds); got != expected {
			t.Errorf("requestTimeout(%d) = %v, want %v", seconds, got, expected)
		}
	}
}

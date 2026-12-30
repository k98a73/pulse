package checks

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestBroadcastFailuresReportNothingWhenEveryBroadcastWentOut(t *testing.T) {
	// Given: a sweep with no failed broadcasts.
	var failures broadcastFailures

	// When: the sweep reports.
	// Then: no error is reported.
	if err := failures.reportError(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestBroadcastFailuresReportOneErrorWithTheCountAndTheFirstFailure(t *testing.T) {
	// Given: several failed broadcasts recorded in parallel.
	var failures broadcastFailures
	first := errors.New("reverb is down")
	failures.add(first)

	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			failures.add(errors.New("reverb is down again"))
		}()
	}
	wg.Wait()

	// When: the sweep reports.
	err := failures.reportError()

	// Then: one error counts all 51 failures and wraps the first one.
	if err == nil {
		t.Fatal("expected one error for the sweep")
	}
	if !strings.Contains(err.Error(), "51 broadcast(s)") {
		t.Errorf("expected the count of 51 in %q", err)
	}
	if !errors.Is(err, first) {
		t.Errorf("expected the first failure to be wrapped in %q", err)
	}
}

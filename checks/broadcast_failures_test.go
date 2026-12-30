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
	failures.add(1, first)

	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			failures.add(2, errors.New("reverb is down again"))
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

func TestBroadcastFailuresListMonitorIDsInAscendingOrder(t *testing.T) {
	// Given: failed broadcasts for monitors 3, 1 and 2, recorded out of order.
	var failures broadcastFailures
	failures.add(3, errors.New("reverb is down"))
	failures.add(1, errors.New("reverb is down"))
	failures.add(2, errors.New("reverb is down"))

	// When: the sweep reports.
	err := failures.reportError()

	// Then: the report lists the IDs in ascending order with no "ほか" suffix.
	want := "3 broadcast(s) of this sweep's checks failed (monitors: 1, 2, 3), the first: reverb is down"
	if err == nil || err.Error() != want {
		t.Errorf("expected %q, got %v", want, err)
	}
}

func TestBroadcastFailuresListAllTwentyMonitorIDsWithoutOmission(t *testing.T) {
	// Given: exactly 20 failed broadcasts, for monitors 1 to 20.
	var failures broadcastFailures
	for id := int64(1); id <= 20; id++ {
		failures.add(id, errors.New("reverb is down"))
	}

	// When: the sweep reports.
	err := failures.reportError()

	// Then: all 20 IDs are listed and nothing is omitted.
	want := "20 broadcast(s) of this sweep's checks failed (monitors: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20), the first: reverb is down"
	if err == nil || err.Error() != want {
		t.Errorf("expected %q, got %v", want, err)
	}
}

func TestBroadcastFailuresOmitMonitorIDsBeyondTwentyWithTheRemainingCount(t *testing.T) {
	// Given: 25 failed broadcasts for monitors 25 down to 1, recorded in reverse order.
	var failures broadcastFailures
	for id := int64(25); id >= 1; id-- {
		failures.add(id, errors.New("reverb is down"))
	}

	// When: the sweep reports.
	err := failures.reportError()

	// Then: the smallest 20 IDs are listed in ascending order and the other 5 are counted as "ほか 5 件".
	want := "25 broadcast(s) of this sweep's checks failed (monitors: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20 ほか 5 件), the first: reverb is down"
	if err == nil || err.Error() != want {
		t.Errorf("expected %q, got %v", want, err)
	}
}

func TestBroadcastFailuresKeepTheCountWhenAddIsCalledInParallel(t *testing.T) {
	// Given: 100 monitors failing their broadcasts at the same time.
	var failures broadcastFailures

	var wg sync.WaitGroup
	for id := int64(1); id <= 100; id++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			failures.add(id, errors.New("reverb is down"))
		}()
	}
	wg.Wait()

	// When: the sweep reports.
	err := failures.reportError()

	// Then: the count is 100, the 20 smallest IDs are listed, and the other 80 are counted.
	if err == nil {
		t.Fatal("expected one error for the sweep")
	}
	if !strings.Contains(err.Error(), "100 broadcast(s)") {
		t.Errorf("expected the count of 100 in %q", err)
	}
	if !strings.Contains(err.Error(), "monitors: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20 ほか 80 件)") {
		t.Errorf("expected the 20 smallest IDs and 80 omitted in %q", err)
	}
}

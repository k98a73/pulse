package checks

import (
	"testing"
	"time"

	"app/models"
)

func TestOpensIncidentNeedsTheWholeStreakToFail(t *testing.T) {
	base := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	interval := time.Minute
	failed := models.Check{Ok: false, CheckedAt: base}
	ok := models.Check{Ok: true, CheckedAt: base}
	failedAfter := func(d time.Duration) models.Check {
		return models.Check{Ok: false, CheckedAt: base.Add(d), Target: new("https://example.com")}
	}
	failed.Target = new("https://example.com")

	cases := []struct {
		name   string
		streak []models.Check
		want   bool
	}{
		{"no checks", nil, false},
		{"one failure", []models.Check{failed}, false},
		{"two failures", []models.Check{failed, failed}, true},
		{"failure after success", []models.Check{failed, ok}, false},
		{"success after failures", []models.Check{ok, failed}, false},
		{"failures across a pause", []models.Check{failedAfter(time.Hour), failed}, false},
		{"failures one interval apart", []models.Check{failedAfter(interval), failed}, true},
		{"failures on another target", []models.Check{failedAfter(interval), {Ok: false, CheckedAt: base, Target: new("https://other.example")}}, false},
		{"failures recorded before targets were stored", []models.Check{failedAfter(interval), {Ok: false, CheckedAt: base}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := opensIncident(tc.streak, "https://example.com", interval); got != tc.want {
				t.Fatalf("opensIncident = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOpensIncidentAllowsAMonitorCheckedOnceAMinuteEvenWhenItsIntervalIsShorter(t *testing.T) {
	base := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	streak := []models.Check{
		{Ok: false, CheckedAt: base.Add(time.Minute + 2*time.Second), Target: new("https://example.com")},
		{Ok: false, CheckedAt: base, Target: new("https://example.com")},
	}

	if !opensIncident(streak, "https://example.com", 30*time.Second) {
		t.Fatal("a 30 second monitor checked every minute should still open an incident")
	}
}

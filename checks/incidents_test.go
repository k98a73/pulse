package checks

import (
	"testing"

	"app/models"
)

func TestOpensIncidentNeedsTheWholeStreakToFail(t *testing.T) {
	failed := models.Check{Ok: false}
	ok := models.Check{Ok: true}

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
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := opensIncident(tc.streak); got != tc.want {
				t.Fatalf("opensIncident = %v, want %v", got, tc.want)
			}
		})
	}
}

package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/checks"
	"app/models"
	"app/tests"
)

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
	err := checks.RunDueChecksWithTransport(client.Context(), http.DefaultTransport)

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

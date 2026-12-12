package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func monitorForm(overrides map[string]string) url.Values {
	form := url.Values{
		"name":             {"Production site"},
		"target":           {"https://example.com"},
		"interval_seconds": {"60"},
		"timeout_seconds":  {"10"},
		"expected_status":  {"200"},
	}
	for key, value := range overrides {
		form.Set(key, value)
	}
	return form
}

func TestGuestsAreRedirectedFromMonitorPagesToLogin(t *testing.T) {
	// Given: a monitor and no logged-in user.
	client := tests.New(t)
	monitor := client.Create(factories.Monitor)

	// When: a guest requests any monitors page.
	// Then: they are redirected to the login page.
	client.Get("/monitors").AssertRedirect("/login")
	client.Get(client.Route("monitors.show", "monitor", &monitor)).AssertRedirect("/login")
}

func TestUsersCanRegisterAMonitor(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit the new monitor form.
	// Then: the monitor is saved against their team and they land on its page.
	client.ActingAs(&user).
		Post("/monitors", monitorForm(nil)).
		AssertRedirectContains("/monitors/")

	client.AssertDatabaseHas("monitors", db.Values{
		"team_id":          user.TeamID,
		"name":             "Production site",
		"type":             "http",
		"target":           "https://example.com",
		"interval_seconds": 60,
		"timeout_seconds":  10,
		"expected_status":  200,
		"is_paused":        false,
	})
}

func TestMonitorIndexListsOnlyTheUsersOwnMonitors(t *testing.T) {
	// Given: a logged-in user with one monitor, and another team's monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	own := client.Create(factories.Monitor.For("team", *user.Team))
	client.Create(factories.Monitor)

	// When: they open the monitor index.
	// Then: their monitor renders and the other team's does not.
	client.ActingAs(&user).Get("/monitors").
		AssertOK().
		AssertInertia("Monitors/Index").
		AssertProp("monitors.0.id", own.ID).
		AssertPropMissing("monitors.1")
}

func TestUsersCanViewTheirOwnMonitor(t *testing.T) {
	// Given: a logged-in user with a monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("team", *user.Team))

	// When: they open the monitor's page.
	// Then: the page renders with the monitor.
	client.ActingAs(&user).Get(client.Route("monitors.show", "monitor", &monitor)).
		AssertOK().
		AssertInertia("Monitors/Show").
		AssertProp("monitor.target", monitor.Target)
}

func TestUsersCanEditAndUpdateTheirMonitor(t *testing.T) {
	// Given: a logged-in user with a monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("team", *user.Team))

	// When: they open the edit form and submit changes.
	// Then: the form renders and the update persists.
	client.ActingAs(&user).Get(client.Route("monitors.edit", "monitor", &monitor)).
		AssertOK().
		AssertInertia("Monitors/Edit").
		AssertProp("monitor.name", monitor.Name)

	client.ActingAs(&user).
		Put(client.Route("monitors.update", "monitor", &monitor), monitorForm(map[string]string{
			"name":   "Renamed monitor",
			"target": "https://status.example.com",
		})).
		AssertRedirectToRoute("monitors.show", "monitor", &monitor)

	client.AssertDatabaseHas("monitors", db.Values{
		"id":     monitor.ID,
		"name":   "Renamed monitor",
		"target": "https://status.example.com",
	})
}

func TestUsersCanDeleteTheirMonitor(t *testing.T) {
	// Given: a logged-in user with a monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("team", *user.Team))

	// When: they delete it.
	// Then: it is gone from the database.
	client.ActingAs(&user).
		Delete(client.Route("monitors.destroy", "monitor", &monitor)).
		AssertRedirectToRoute("monitors.index")

	client.AssertModelMissing(&monitor)
}

func TestUsersCanPauseAndResumeAMonitor(t *testing.T) {
	// Given: a logged-in user with an active monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("team", *user.Team))

	pause := client.Route("monitors.pause.store", "monitor", &monitor)

	// When: they pause it.
	// Then: is_paused flips on and no next check is scheduled.
	client.ActingAs(&user).Post(pause, nil).AssertRedirectToRoute("monitors.index")

	paused, err := model.Find[models.Monitor](client.Context(), monitor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !paused.IsPaused {
		t.Error("expected monitor to be paused")
	}
	if paused.NextCheckAt != nil {
		t.Error("expected next_check_at to be cleared while paused")
	}

	// When: they resume it.
	// Then: is_paused flips off and the next check is scheduled.
	client.ActingAs(&user).Delete(pause).AssertRedirectToRoute("monitors.index")

	resumed, err := model.Find[models.Monitor](client.Context(), monitor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.IsPaused {
		t.Error("expected monitor to be resumed")
	}
	if resumed.NextCheckAt == nil {
		t.Error("expected next_check_at to be scheduled after resume")
	}
}

func TestUsersCannotReachAnotherTeamsMonitor(t *testing.T) {
	// Given: a logged-in user and a monitor owned by another team.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor)

	show := client.Route("monitors.show", "monitor", &monitor)

	// When: they try to view, edit, update, delete, or pause it.
	// Then: every route answers 404 so the monitor's existence is not revealed.
	client.ActingAs(&user).Get(show).AssertNotFound()
	client.ActingAs(&user).Get(client.Route("monitors.edit", "monitor", &monitor)).AssertNotFound()
	client.ActingAs(&user).Put(show, monitorForm(nil)).AssertNotFound()
	client.ActingAs(&user).Delete(show).AssertNotFound()
	client.ActingAs(&user).Post(show+"/pause", nil).AssertNotFound()
	client.ActingAs(&user).Delete(show + "/pause").AssertNotFound()
}

func TestMonitorValidationRejectsBadInput(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit a monitor with invalid fields.
	// Then: each bad field reports a validation error.
	client.ActingAs(&user).From("/monitors/create").
		Post("/monitors", monitorForm(map[string]string{
			"name":             "",
			"target":           "not-a-url",
			"interval_seconds": "5",
			"timeout_seconds":  "0",
			"expected_status":  "99",
		})).
		AssertRedirectBack().
		AssertInvalid("name", "target", "interval_seconds", "timeout_seconds", "expected_status")

	client.AssertDatabaseCount("monitors", 0)
}

func TestMonitorUpdateValidationRejectsBadInput(t *testing.T) {
	// Given: a logged-in user with a monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("team", *user.Team))

	// When: they submit an invalid update.
	// Then: the bad field reports a validation error and nothing changes.
	client.ActingAs(&user).From(client.Route("monitors.edit", "monitor", &monitor)).
		Put(client.Route("monitors.update", "monitor", &monitor), monitorForm(map[string]string{
			"target": "ftp://example.com",
		})).
		AssertRedirectBack().
		AssertInvalid("target")

	client.AssertDatabaseHas("monitors", db.Values{
		"id":     monitor.ID,
		"target": monitor.Target,
	})
}

package feature_test

import (
	"maps"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func monitorForm(overrides map[string]string) url.Values {
	form := url.Values{
		"type":             {"http"},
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
	own := client.Create(factories.Monitor.For(*user.Team, "team"))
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
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))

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
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))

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

func TestUsersCanRegisterAndUpdateAMonitorWithALongTargetURL(t *testing.T) {
	// Given: a logged-in user and a valid target URL longer than 255 characters.
	client := tests.New(t)
	user := client.Create(factories.User)
	target := "https://example.com/" + strings.Repeat("abcdefgh", 40)

	// When: they register the monitor.
	// Then: the whole URL is saved.
	client.ActingAs(&user).
		Post("/monitors", monitorForm(map[string]string{"target": target})).
		AssertRedirectContains("/monitors/")

	client.AssertDatabaseHas("monitors", db.Values{
		"team_id": user.TeamID,
		"target":  target,
	})

	monitor, err := model.Query[models.Monitor]().WhereEq("team_id", user.TeamID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	updatedTarget := target + "/edited"

	// When: they edit the monitor with another long URL.
	// Then: the whole updated URL is saved.
	client.ActingAs(&user).
		Put(client.Route("monitors.update", "monitor", &monitor), monitorForm(map[string]string{"target": updatedTarget})).
		AssertRedirectToRoute("monitors.show", "monitor", &monitor)

	client.AssertDatabaseHas("monitors", db.Values{
		"id":     monitor.ID,
		"target": updatedTarget,
	})
}

func TestUpdatingAPausedMonitorKeepsItUnscheduled(t *testing.T) {
	// Given: a logged-in user with a paused monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team").State(factories.Paused))

	// When: they update the monitor's settings.
	// Then: the settings change without scheduling a check or resuming the monitor.
	client.ActingAs(&user).
		Put(client.Route("monitors.update", "monitor", &monitor), monitorForm(map[string]string{
			"name":   "Paused monitor",
			"target": "https://paused.example.com",
		})).
		AssertRedirectToRoute("monitors.show", "monitor", &monitor)

	updated, err := model.Find[models.Monitor](client.Context(), monitor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Paused monitor" || updated.Target != "https://paused.example.com" {
		t.Errorf("expected updated settings, got %+v", updated)
	}
	if !updated.IsPaused {
		t.Error("expected monitor to remain paused")
	}
	if updated.NextCheckAt != nil {
		t.Error("expected next_check_at to remain cleared while paused")
	}
}

func TestUsersCanDeleteTheirMonitor(t *testing.T) {
	// Given: a logged-in user with a monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))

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
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))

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

func TestMonitorValidationRejectsNonPublicTargets(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	for _, target := range []string{
		"http://127.0.0.1",
		"http://10.0.0.1",
		"http://172.16.0.1",
		"http://192.168.1.1",
		"http://169.254.169.254",
		"http://192.0.2.1",
		"http://[::1]",
		"http://[fc00::1]",
		"http://[fe80::1]",
		"http://[::ffff:127.0.0.1]",
		"http://localhost",
		"http://service.localhost",
		"http://service.local",
		"http://intranet",
		"http://example.test",
		"https://user:password@example.com",
	} {
		// When: they submit a target that is not a public URL.
		// Then: the target reports a validation error.
		client.ActingAs(&user).From("/monitors/create").
			Post("/monitors", monitorForm(map[string]string{"target": target})).
			AssertRedirectBack().
			AssertInvalid("target")
	}

	client.AssertDatabaseCount("monitors", 0)

	// When: they submit public IP literals.
	// Then: the monitor is saved.
	client.ActingAs(&user).
		Post("/monitors", monitorForm(map[string]string{"target": "https://8.8.8.8"})).
		AssertRedirectContains("/monitors/")
	client.ActingAs(&user).
		Post("/monitors", monitorForm(map[string]string{"target": "https://[2606:4700:4700::1111]"})).
		AssertRedirectContains("/monitors/")

	client.AssertDatabaseCount("monitors", 2)
}

func TestMonitorUpdateValidationRejectsBadInput(t *testing.T) {
	// Given: a logged-in user with a monitor.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))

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

func TestMonitorValidationEnforcesUpperBounds(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)
	prefix := "https://example.com/"

	for field, value := range map[string]string{
		"timeout_seconds":  "61",
		"interval_seconds": "86401",
		"target":           prefix + strings.Repeat("a", 2049-len(prefix)),
	} {
		// When: one field is just over its maximum.
		// Then: that field reports a validation error.
		client.ActingAs(&user).From("/monitors/create").
			Post("/monitors", monitorForm(map[string]string{"interval_seconds": "3600", field: value})).
			AssertRedirectBack().
			AssertInvalid(field)
	}
	client.AssertDatabaseCount("monitors", 0)

	// When: every field sits exactly at its maximum.
	// Then: the monitor is saved.
	client.ActingAs(&user).
		Post("/monitors", monitorForm(map[string]string{
			"timeout_seconds":  "60",
			"interval_seconds": "86400",
			"target":           prefix + strings.Repeat("a", 2048-len(prefix)),
		})).
		AssertRedirectContains("/monitors/")
	client.AssertDatabaseCount("monitors", 1)
}

func TestTeamsCannotRegisterMoreMonitorsThanTheLimit(t *testing.T) {
	// Given: a team one short of the limit, and another team already at it.
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	client.CreateMany(models.MaxMonitorsPerTeam, factories.Monitor.For(*other.Team, "team"))
	own := client.CreateMany(models.MaxMonitorsPerTeam-1,
		factories.Monitor.For(*user.Team, "team").State(factories.Paused))

	// When: they register the last allowed monitor.
	// Then: it is saved, unaffected by the other team's count.
	client.ActingAs(&user).Post("/monitors", monitorForm(nil)).AssertRedirectContains("/monitors/")

	// When: they register one more.
	// Then: it is rejected, paused monitors included in the count.
	client.ActingAs(&user).From("/monitors/create").
		Post("/monitors", monitorForm(nil)).
		AssertRedirectBack().
		AssertInvalid("monitors")
	client.AssertDatabaseCount("monitors", 2*models.MaxMonitorsPerTeam)

	// When: they edit an existing monitor while at the limit.
	// Then: the update still succeeds.
	client.ActingAs(&user).
		Put(client.Route("monitors.update", "monitor", &own[0]), monitorForm(nil)).
		AssertRedirectToRoute("monitors.show", "monitor", &own[0])
}

func tcpMonitorForm(overrides map[string]string) url.Values {
	base := map[string]string{
		"type":            models.MonitorTypeTCP,
		"target":          "example.com:443",
		"expected_status": "",
	}
	maps.Copy(base, overrides)

	return monitorForm(base)
}

func TestUsersCanRegisterATCPMonitor(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit a tcp monitor without an expected status or keyword.
	// Then: the monitor is saved as tcp with its host and port.
	client.ActingAs(&user).
		Post("/monitors", tcpMonitorForm(map[string]string{"keyword": "ignored"})).
		AssertRedirectContains("/monitors/")

	client.AssertDatabaseHas("monitors", db.Values{
		"team_id": user.TeamID,
		"type":    "tcp",
		"target":  "example.com:443",
		"keyword": nil,
	})
}

func TestTCPMonitorValidationRejectsNonPublicHostPorts(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit tcp targets that are not a public host and port.
	// Then: each one is rejected and nothing is saved.
	for _, target := range []string{
		"example.com",
		"example.com:0",
		"example.com:65536",
		"example.com:https",
		"https://example.com:443",
		"127.0.0.1:22",
		"10.0.0.1:5432",
		"localhost:6379",
		"service.internal:5432",
		"[::1]:80",
		"exa mple.com:80",
		"user@example.com:80",
		"example.com/path:80",
		"-example.com:80",
		"example-.com:80",
	} {
		client.ActingAs(&user).From("/monitors/create").
			Post("/monitors", tcpMonitorForm(map[string]string{"target": target})).
			AssertRedirectBack().
			AssertInvalid("target")
	}

	client.AssertDatabaseCount("monitors", 0)
}

func TestHTTPMonitorStillRequiresAnExpectedStatus(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit an http monitor without an expected status.
	// Then: the form is rejected.
	client.ActingAs(&user).From("/monitors/create").
		Post("/monitors", monitorForm(map[string]string{"expected_status": ""})).
		AssertRedirectBack().
		AssertInvalid("expected_status")

	client.AssertDatabaseCount("monitors", 0)
}

func TestMonitorValidationRejectsAnUnknownType(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit a monitor with a type the app does not check.
	// Then: the type is rejected.
	client.ActingAs(&user).From("/monitors/create").
		Post("/monitors", monitorForm(map[string]string{"type": "ping"})).
		AssertRedirectBack().
		AssertInvalid("type")

	client.AssertDatabaseCount("monitors", 0)
}

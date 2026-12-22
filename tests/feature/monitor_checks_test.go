package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMonitorShowReceivesRecentChecksNewestFirst(t *testing.T) {
	// Given: a logged-in user whose monitor has several checks.
	client := tests.New(t)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For(*user.Team, "team"))

	base := client.Now().Add(-time.Hour)
	oldest := client.Create(factories.Check.For(monitor, "monitor").State(func(_ *factory.Faker, c *models.Check) {
		c.CheckedAt = base
	}))
	middle := client.Create(factories.Check.For(monitor, "monitor").State(func(_ *factory.Faker, c *models.Check) {
		c.CheckedAt = base.Add(time.Minute)
	}))
	newest := client.Create(factories.Check.For(monitor, "monitor").State(func(_ *factory.Faker, c *models.Check) {
		c.CheckedAt = base.Add(2 * time.Minute)
	}))

	// When: they open the monitor's page.
	// Then: the checks prop lists them newest first.
	client.ActingAs(&user).Get(client.Route("monitors.show", "monitor", &monitor)).
		AssertOK().
		AssertInertia("Monitors/Show").
		AssertProp("checks.0.id", newest.ID).
		AssertProp("checks.1.id", middle.ID).
		AssertProp("checks.2.id", oldest.ID).
		AssertPropMissing("checks.3")
}

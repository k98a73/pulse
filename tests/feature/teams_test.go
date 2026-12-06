package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedFromTeamPagesToLogin(t *testing.T) {
	// Given: a team and no logged-in user.
	client := tests.New(t)
	team := client.Create(factories.Team)

	// When: a guest requests the team's page.
	// Then: they are redirected to the login page.
	client.Get(client.Route("teams.show", "team", &team)).AssertRedirect("/login")
}

func TestTheDashboardShowsTheUsersTeam(t *testing.T) {
	// Given: a logged-in user whose factory created their team.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they open the dashboard.
	// Then: the page renders with their team's name.
	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("team.name", user.Team.Name)
}

func TestUsersSeeTheirOwnTeamPage(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they open their own team's page.
	// Then: the page renders with the team.
	client.ActingAs(&user).Get(client.Route("teams.show", "team", user.Team)).
		AssertOK().
		AssertInertia("Team").
		AssertProp("team.slug", user.Team.Slug)
}

func TestUsersCannotSeeAnotherTeamsPage(t *testing.T) {
	// Given: a logged-in user and a team they do not belong to.
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.Team)

	// When: they request the other team's page.
	// Then: the response is 404 so the other team's existence is not revealed.
	client.ActingAs(&user).Get(client.Route("teams.show", "team", &other)).AssertNotFound()
}

func TestRequestingAMissingTeamReturns404(t *testing.T) {
	// Given: a logged-in user and a team ID that does not exist.
	client := tests.New(t)
	user := client.Create(factories.User)
	team := client.Create(factories.Team)

	// When: they request a team page beyond any existing ID.
	// Then: the response is 404.
	client.ActingAs(&user).Get(fmt.Sprintf("/teams/%d", team.ID+1_000_000)).AssertNotFound()
}

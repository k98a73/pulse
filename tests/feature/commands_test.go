package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTeamCreateCommandCreatesATeam(t *testing.T) {
	// Given: no teams.
	client := tests.New(t)

	// When: team:create runs with a name and no --slug.
	// Then: a team is stored with a slug derived from the name.
	client.CommandArgs([]string{"team:create", "Acme Inc"}).
		AssertSuccessful().
		AssertErrorOutputContains("acme-inc")

	client.AssertDatabaseHas("teams", db.Values{"name": "Acme Inc", "slug": "acme-inc"})
}

func TestTeamCreateCommandAcceptsAnExplicitSlug(t *testing.T) {
	// Given: no teams.
	client := tests.New(t)

	// When: team:create runs with --slug.
	// Then: the given slug is stored instead of a derived one.
	client.CommandArgs([]string{"team:create", "Acme Inc", "--slug=acme-custom"}).AssertSuccessful()

	client.AssertDatabaseHas("teams", db.Values{"name": "Acme Inc", "slug": "acme-custom"})
}

func TestUserCreateCommandCreatesALoginAbleUserInTheTeam(t *testing.T) {
	// Given: a team.
	client := tests.New(t)
	team := client.Create(factories.Team)

	// When: user:create runs with the team's slug.
	// Then: the user is stored on that team and can log in with the given password.
	client.CommandArgs([]string{"user:create", "Taylor", "taylor@example.com", "secret-password", "--team=" + team.Slug}).
		AssertSuccessful().
		AssertErrorOutputContains("taylor@example.com")

	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com", "team_id": team.ID})

	client.Post("/login", url.Values{
		"email":    {"taylor@example.com"},
		"password": {"secret-password"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()
}

func TestUserCreateCommandFailsForAnUnknownTeam(t *testing.T) {
	// Given: no team with slug "ghost".
	client := tests.New(t)

	// When: user:create runs with --team=ghost.
	// Then: the command fails without creating a user.
	client.CommandArgs([]string{"user:create", "Taylor", "taylor@example.com", "secret-password", "--team=ghost"}).
		AssertFailed().
		AssertErrorOutputContains("ghost")

	client.AssertDatabaseMissing("users", db.Values{"email": "taylor@example.com"})
}

func TestUserCreateCommandFailsForADuplicateEmail(t *testing.T) {
	// Given: a team and a user already using the email address.
	client := tests.New(t)
	team := client.Create(factories.Team)
	user := client.Create(factories.User)

	// When: user:create runs with the same email.
	// Then: the command fails with a friendly error instead of a raw unique violation.
	client.CommandArgs([]string{"user:create", "Taylor", user.Email, "secret-password", "--team=" + team.Slug}).
		AssertFailed().
		AssertErrorOutputContains(user.Email)
}

func TestUserCreateCommandRequiresTheTeamOption(t *testing.T) {
	// Given: a team that exists but is not passed.
	client := tests.New(t)
	client.Create(factories.Team)

	// When: user:create runs without --team.
	// Then: the command exits with a usage error.
	client.CommandArgs([]string{"user:create", "Taylor", "taylor@example.com", "secret-password"}).
		AssertExitCode(2)
}

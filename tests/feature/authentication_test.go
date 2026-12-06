package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedFromTheDashboardToLogin(t *testing.T) {
	// Given: no logged-in user.
	client := tests.New(t)

	// When: a guest requests the dashboard.
	// Then: they are redirected to the login page.
	client.Get("/dashboard").AssertRedirect("/login").AssertInertia("Login")
}

func TestSignedInUsersAreRedirectedFromLoginToTheDashboard(t *testing.T) {
	// Given: a logged-in user.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they request the login page.
	// Then: they are sent to the dashboard instead.
	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestUsersCanLogInWithValidCredentials(t *testing.T) {
	// Given: a user created by the factory (password is "password").
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they submit the login form with valid credentials.
	// Then: they are authenticated and land on the dashboard.
	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestLoggingInRemembersTheUserWhenRequested(t *testing.T) {
	// Given: a user created by the factory.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: they log in with "remember" checked.
	// Then: the remember cookie is set.
	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
		"remember": {"true"},
	}).AssertAuthenticatedAs(&user).AssertCookiePresent("remember_web")
}

func TestLoginFailsWithAWrongPassword(t *testing.T) {
	// Given: a user and a form posted from the login page.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: the password is wrong.
	// Then: the form redirects back with an error on email and stays a guest.
	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password"},
	}).AssertRedirectBackWithErrors("email").
		AssertInvalidMessage("email", "credentials").
		AssertGuest()
}

func TestLoginValidatesRequiredFields(t *testing.T) {
	// Given: a login form missing every field.
	client := tests.New(t)

	// When: it is submitted empty.
	// Then: both fields fail validation.
	client.Post("/login", url.Values{}).AssertInvalid("email", "password")
}

func TestLoginValidatesTheEmailFormat(t *testing.T) {
	// Given: a login form with a malformed email address.
	client := tests.New(t)

	// When: it is submitted.
	// Then: the email field fails validation.
	client.Post("/login", url.Values{
		"email":    {"not-an-email"},
		"password": {"password"},
	}).AssertInvalid("email").AssertValid("password")
}

func TestLoginRejectsWrongCredentialsForJSONClients(t *testing.T) {
	// Given: a user and a JSON login request.
	client := tests.New(t)
	user := client.Create(factories.User)

	// When: the password is wrong.
	// Then: the response is a 422 with a validation error on email.
	client.PostJSON("/login", map[string]any{
		"email":    user.Email,
		"password": "wrong-password", // betterleaks:allow intentional bad credential in test
	}).AssertUnprocessable().AssertInvalid("email")
}

func TestLoginAttemptsAreThrottled(t *testing.T) {
	// Given: a user whose password is guessed wrong five times in a row.
	client := tests.New(t)
	user := client.Create(factories.User)
	form := url.Values{"email": {user.Email}, "password": {"wrong-password"}} // betterleaks:allow intentional bad credential in test

	for range 5 {
		client.From("/login").Post("/login", form).AssertInvalid("email")
	}

	// When: a sixth attempt is made within the same minute.
	// Then: the email field reports throttling instead of checking credentials.
	client.From("/login").Post("/login", form).
		AssertInvalidMessage("email", "Too many login attempts").
		AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	// Given: a user logged in through the login form.
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertAuthenticated()

	// When: they log out.
	// Then: they are redirected home, become a guest, and can no longer reach the dashboard.
	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestGuestsPostingLogoutAreRedirectedToLogin(t *testing.T) {
	// Given: no logged-in user.
	client := tests.New(t)

	// When: a guest posts to the logout route.
	// Then: the auth middleware sends them to the login page.
	client.Post("/logout", nil).AssertRedirect("/login")
}

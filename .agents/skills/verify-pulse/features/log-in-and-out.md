# Log in and out

A user logs in with email and password on `/login`, lands on the dashboard showing their team name, can ask to be remembered, sees errors on bad credentials, and logs out from the dashboard. Guests are bounced to `/login` from protected pages; signed-in users are bounced away from `/login`.

## Sub-features

- `login-form` renders email, password, remember-me, and a submit button.
- `login-success` authenticates and redirects to `/dashboard`, which shows the user's team name.
- `login-remember` sets a `remember_web` cookie when Remember me is checked.
- `login-failure` redisplays the form with a validation error on wrong credentials.
- `guest-redirect` sends an unauthenticated `/dashboard` visit to `/login`.
- `auth-redirect` sends a signed-in `/login` visit to `/dashboard`.
- `logout` signs the user out and returns them to a logged-out state.

## How to get to it (user POV)

- Navigate directly to `http://127.0.0.1:$PORT/login` (the welcome page has no login link).
- Log out via the `Log out` button on `/dashboard`.

## Driving it with playwright-mcp

Preconditions:

- Pulse is healthy at `http://127.0.0.1:$PORT` (Doctor passed).
- Seeded user `verify@example.com` / `verify-pass-123` exists.

- **Render form.** `browser_navigate` to `/login`, then `browser_snapshot`. Textboxes `Email` and `Password`, checkbox `Remember me`, and button `Log in` are present; `Email` has focus.
- **Guest redirect.** `browser_navigate` to `/dashboard` while logged out → URL becomes `/login`.
- **Log in.** `browser_fill_form` with Email `verify@example.com`, Password `verify-pass-123`; `browser_click` button `Log in` → URL `/dashboard`, snapshot shows `Team: Verify Team` and link `Monitors`.
- **Remember cookie.** Log in a second time with checkbox `Remember me` checked, then `browser_evaluate` `() => document.cookie` or check `browser_network_requests` for the `remember_web` Set-Cookie header on the POST response.
- **Auth redirect.** While signed in, `browser_navigate` to `/login` → URL becomes `/dashboard`.
- **Log out.** `browser_click` button `Log out` on `/dashboard` → subsequent `/dashboard` navigation lands on `/login` again.
- **Failed login.** `browser_fill_form` with the right email and password `wrong-password`; submit → still on `/login`, the `Email` textbox becomes `[invalid]`, and an `alert` node reads `These credentials do not match our records.`
- **Proof.** Save ARIA snapshots of `/login`, `/dashboard`, and the failed-login state into `$EVIDENCE_DIR/login/`, plus a screenshot of the dashboard showing `Team: Verify Team`.

## Gotchas

- `user:create` prompts for the password on a TTY; pipe it through `script -q /dev/null` (see `../SKILL.md`). A failed seed means every recipe here fails at login.
- Inertia posts include the `XSRF-TOKEN` cookie automatically — use the real form, not a bare `curl -X POST`, or you'll get 419.
- The `Remember me` control is a styled checkbox; use the snapshot ref for `checkbox "Remember me"`, not a CSS guess.
- After logout, the dashboard redirect is the observable proof — the post-logout landing page itself is just `/` or a redirect; assert the `/dashboard → /login` bounce instead.

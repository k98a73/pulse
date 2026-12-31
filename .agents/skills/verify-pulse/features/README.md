# Pulse verification map

This directory is the maintained source for verifying the user-facing behavior of Pulse. Read the index before driving the app, then use the matching feature file as the recipe.

## Baseline preconditions

- Launch per `../SKILL.md`: scratch sqlite at `$RUN_DIR/database.sqlite`, app at `http://127.0.0.1:$PORT`, evidence in `$RUN_DIR/evidence/`.
- **Never** run without the env overrides from `../SKILL.md` — the repo `.env` points at a shared Postgres.
- Seed: team `verify` ("Verify Team"), user `verify@example.com` / `verify-pass-123`.
- Run the Doctor check and require `/up` = 200, our port owned, `verify` team + user present.
- Never drive an instance this run did not start.

## Driving conventions

- Start every recipe logged out at `/` unless its preconditions say otherwise.
- Prefer ARIA roles and accessible names from `browser_snapshot` over CSS selectors; refs change every snapshot — re-snapshot after each navigation.
- All navigation is client-side (Inertia); wait for the expected URL/heading rather than a fixed sleep.
- Mutating recipes should restore baseline state afterwards where feasible. Never remove proof artifacts during cleanup.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final screen.
- UI proof: ARIA snapshot plus a screenshot moved into `$EVIDENCE_DIR` (see the Playwright file quirk in `../SKILL.md`).
- Mutation proof: a read-only second view — reopen the record from its list page, or `sqlite3` on the run's own database file.
- Record the feature file and entry point used with every artifact.
- Report an unreachable path with the attempted command and the unmet precondition. Do not report a skipped entry point as verified through a different path.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the user-visible behavior, then exactly four H2 sections in this order: `Sub-features`, `How to get to it (user POV)`, `Driving it with playwright-mcp`, `Gotchas`. Keep implementation details out — name only user paths, stable handles, required state, and observable proof.

## Features

- [Log in and out](./log-in-and-out.md) — credential login, remember-me, failed login, logout, guest redirect.
- [Manage monitors](./manage-monitors.md) — list (empty and populated), create, view, edit, delete.
- [Manage notification channels](./notification-channels.md) — Slack webhook add, rejection of other URLs, delete.
- [Create an SSL certificate monitor](./ssl-monitor.md) — ssl type on the create form, the show page's expiry row, and rejection of private targets.
- [Pause and resume a monitor](./pause-monitor.md) — pause/resume from the index and the show page.
- [View recent monitor checks](./view-monitor-checks.md) — empty and populated recent-check results on the monitor detail page.
- [View the welcome page](./view-welcome-page.md) — the public `/` landing page.

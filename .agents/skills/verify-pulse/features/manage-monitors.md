# Manage monitors

A signed-in user lists their team's monitors, creates one (name, target URL, interval, timeout, expected status, optional keyword), opens its detail page, edits it, and deletes it through a confirmation dialog.

## Sub-features

- `list-empty` shows a `No monitors yet` empty state when the team has none.
- `list-populated` shows each monitor's name, target, interval, and one status badge: `Paused`, `Down` (open incident), `Not checked yet` (no check of the current target), `Up`, or `Failing`.
- `create` validates and stores a monitor, then lands on its show page.
- `create-tcp` stores a TCP monitor with a public `host:port` target. The form then shows `Host and port` instead of `Target URL`, and hides `Expected status` and `Keyword`.
- `create-validation` redisplays the form with field errors on invalid input.
- `show` displays type, target, interval, timeout, next check, and an `Active`/`Paused` badge. For HTTP monitors it also shows expected status and keyword; a TCP monitor omits both. A `Status` row reads the same five values as the list badge, and `Incident started` appears only while an incident is open.
- `edit` prefills the form and updates the record. Changing the target closes an open incident.
- `delete` asks for confirmation in a dialog, then removes the row and returns to the list.

## How to get to it (user POV)

- From `/dashboard`, choose the `Monitors` link.
- Navigate directly to `/monitors` (signed in).
- `New monitor` link on `/monitors` → `/monitors/create`.
- Monitor name link on the list → `/monitors/{id}`; `Edit` button → `/monitors/{id}/edit`.

## Driving it with playwright-mcp

Preconditions:

- Logged in as `verify@example.com` (see `log-in-and-out.md`).
- Doctor passed at `http://127.0.0.1:$PORT`.

- **Empty state.** `browser_navigate` to `/monitors`, `browser_snapshot` → heading `Monitors`, link `New monitor`, text `No monitors yet`.
- **Open create.** `browser_click` link `New monitor` → heading `New monitor`; textboxes `Name`, `Target URL`, `Keyword (optional)`; spinbuttons `Interval (s)`=60, `Timeout (s)`=10, `Expected status`=200.
- **Validation failure.** `browser_click` button `Create monitor` with an empty form → the browser's native `required` check blocks submit (Name and Target URL are invalid, no server request). To reach a server-side `FieldError`, submit inputs that pass native checks, such as `Timeout (s)` = 90 (Interval 60, Expected status 200). Observed text: `The timeout seconds field must not be greater than 60.` The form stays on `/monitors/create` and nothing is saved.
- **Create.** Fill `Name`=`Verify monitor`, `Target URL`=`https://example.com`, then `browser_click` `Create monitor` → URL `/monitors/1`, heading `Verify monitor`, badge `Active`, rows show `https://example.com` · `60s` · `10s` · `200` · `—`.
- **Create a TCP monitor.** On `/monitors/create`, choose `TCP port` in the `Type` select → the `Target URL` textbox becomes `Host and port`, and `Expected status` and `Keyword (optional)` are gone. Fill `Name`=`Verify TCP`, `Host and port`=`pypi.org:443`, submit `Create monitor` → show page reads `Type TCP port`, target `pypi.org:443`, and no expected status row. A loopback or private target such as `10.0.0.1:22` is rejected with an inline error and nothing is saved.
- **Confirm persistence.** Click `Back to monitors` → the list shows link `Verify monitor` and caption `https://example.com · every 60s`; `sqlite3 "$RUN_DIR/database.sqlite" "select name,target from monitors;"` shows the row.
- **Edit.** Open `Verify monitor` → `Edit` → change `Name` to `Verify monitor v2`, submit `Save changes` → show page heading reads `Verify monitor v2`. To check that a target change closes an open incident: while a `Down` monitor has `Incident started`, edit it and change `Target URL` (for example to `https://example.org/`) → the show page loses `Incident started` and `Status` reads `Not checked yet`; `sqlite3 "... select id,resolved_at from incidents;"` shows `resolved_at` set.
- **Delete.** Back on `/monitors`, `browser_click` button `Delete` on the row → dialog `Delete this monitor?` appears; `browser_click` its destructive `Delete forever` button → list returns and `Verify monitor v2` is gone.
- **Proof.** Save ARIA snapshots + screenshots for: empty list, populated list, show page, edit-prefilled form, delete dialog, post-delete list — under `$EVIDENCE_DIR/monitors/`. Keep the sqlite `select` output as `monitors-row.txt`.

## Gotchas

- Server validation rejects `Timeout` above 60 (observed message above). The `Interval` minimum of 30 is from an earlier map entry and was not re-checked in the 2026-12-27 pass.
- The delete confirmation is an `AlertDialog` with **two** buttons named close to `Delete`/`Cancel`; the destructive confirm is the `Delete forever` button *inside* the dialog footer — re-snapshot while the dialog is open and click that ref, not the row's trigger.
- Monitor IDs are per-database; `/monitors/1` assumes a fresh scratch DB — read the real URL after create instead of asserting the literal id.
- `Keyword` is optional and renders as `—` on the show page when empty.
- The `Type` control is a UI SDK `Select`, not a native `<select>`. Open it with a click on the combobox, then click the option by its role. This is the path the pass used.
- After delete, re-check `sqlite3` to prove the row is gone — the empty list alone also matches `list-empty`.

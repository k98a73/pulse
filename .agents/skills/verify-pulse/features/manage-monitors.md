# Manage monitors

A signed-in user lists their team's monitors, creates one (name, target URL, interval, timeout, expected status, optional keyword), opens its detail page, edits it, and deletes it through a confirmation dialog.

## Sub-features

- `list-empty` shows a `No monitors yet` empty state when the team has none.
- `list-populated` shows each monitor's name, target, interval, and `Paused` badge when paused.
- `create` validates and stores a monitor, then lands on its show page.
- `create-validation` redisplays the form with field errors on invalid input.
- `show` displays target, interval, timeout, expected status, keyword, next check, and an `Active`/`Paused` badge.
- `edit` prefills the form and updates the record.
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
- **Validation failure.** `browser_click` button `Create monitor` with an empty form → the browser's native `required` check blocks submit (Name and Target URL are invalid, no server request). To reach a server-side `FieldError`, submit inputs that pass native checks, such as `Timeout (s)` greater than `Interval (s)`; the exact text is framework-defined.
- **Create.** Fill `Name`=`Verify monitor`, `Target URL`=`https://example.com`, then `browser_click` `Create monitor` → URL `/monitors/1`, heading `Verify monitor`, badge `Active`, rows show `https://example.com` · `60s` · `10s` · `200` · `—`.
- **Confirm persistence.** Click `Back to monitors` → the list shows link `Verify monitor` and caption `https://example.com · every 60s`; `sqlite3 "$RUN_DIR/database.sqlite" "select name,target from monitors;"` shows the row.
- **Edit.** Open `Verify monitor` → `Edit` → change `Name` to `Verify monitor v2`, submit `Save changes` → show page heading reads `Verify monitor v2`.
- **Delete.** Back on `/monitors`, `browser_click` button `Delete` on the row → dialog `Delete this monitor?` appears; `browser_click` its destructive `Delete forever` button → list returns and `Verify monitor v2` is gone.
- **Proof.** Save ARIA snapshots + screenshots for: empty list, populated list, show page, edit-prefilled form, delete dialog, post-delete list — under `$EVIDENCE_DIR/monitors/`. Keep the sqlite `select` output as `monitors-row.txt`.

## Gotchas

- The form's `Interval` minimum is 30 and `Timeout` must not exceed it — server validation catches this even if the browser doesn't.
- The delete confirmation is an `AlertDialog` with **two** buttons named close to `Delete`/`Cancel`; the destructive confirm is the `Delete forever` button *inside* the dialog footer — re-snapshot while the dialog is open and click that ref, not the row's trigger.
- Monitor IDs are per-database; `/monitors/1` assumes a fresh scratch DB — read the real URL after create instead of asserting the literal id.
- `Keyword` is optional and renders as `—` on the show page when empty.
- After delete, re-check `sqlite3` to prove the row is gone — the empty list alone also matches `list-empty`.

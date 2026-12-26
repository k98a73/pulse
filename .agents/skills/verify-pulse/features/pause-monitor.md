# Pause and resume a monitor

A signed-in user pauses a monitor so checks stop, and resumes it later — from either the monitor list row or the monitor's show page. The `Active`/`Paused` badge and the button label flip accordingly.

## Sub-features

- `pause-from-index` pauses a monitor via its row's `Pause` button on `/monitors`.
- `pause-from-show` pauses via the `Pause` button on `/monitors/{id}`.
- `paused-state` shows badge `Paused` and button label `Resume` in both places.
- `resume` returns the monitor to `Active` and sets a new next-check time.

## How to get to it (user POV)

- On `/monitors`, choose `Pause` (or `Resume`) on a monitor row.
- On `/monitors/{id}`, choose `Pause` (or `Resume`) in the header.

## Driving it with playwright-mcp

Preconditions:

- Logged in as `verify@example.com`; at least one monitor exists (create `Verify monitor` per `manage-monitors.md`).

- **Pause from list.** `browser_navigate` to `/monitors`; `browser_click` the row's `Pause` button → snapshot shows badge `Paused` next to the name and the button now reads `Resume`.
- **Paused on show.** Click the monitor name → show page badge reads `Paused`, header button reads `Resume`.
- **Resume from show.** `browser_click` `Resume` on `/monitors/{id}` → the app redirects to `/monitors` (not back to the show page). Re-open the monitor to see badge `Active` and button `Pause`.
- **Confirm in DB.** `sqlite3 "$RUN_DIR/database.sqlite" "select name,is_paused,next_check_at from monitors;"` — `is_paused` toggles 0/1 across the actions.
- **Proof.** ARIA snapshot + screenshot of the list with the `Paused` badge visible, and of the show page in each state, under `$EVIDENCE_DIR/pause/`. Keep the sqlite output as `pause-states.txt` annotated with which action each row dump followed.

## Gotchas

- The `Pause`/`Resume` button is a single control whose label and form method (`post` vs `delete`) swap — re-snapshot after each click; a stale ref may target the pre-toggle state.
- Pausing clears `next_check_at` to null; resuming sets it to the current time. Assert `is_paused` and null/non-null `next_check_at`, not the timestamp format.
- The list row shows a `Paused` badge (or a `Down` badge for an open incident, which is hidden while paused); no `Active` badge is rendered on `/monitors`. `Active` appears only on the show page.
- Pause and resume from either entry point redirect to `/monitors`, whatever page they were clicked on.
- Both entry points (row button, show-page button) hit the same endpoint; verify each separately — proving one does not prove the other.

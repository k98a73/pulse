# View recent monitor checks

A signed-in user opens a monitor's detail page and sees the newest check results first, with success or failure, HTTP status, latency, error text, and the time each check ran. Before the engine first runs, the page says there are no checks yet.

## Sub-features

- `checks-empty` shows `No checks yet` for a monitor that has not run.
- `checks-populated` lists recent checks newest first on the monitor's show page.
- `check-success` shows an `OK` badge, status code, latency, and check time for a successful target.
- `check-failure` shows a `Failed` badge and the recorded error when the target cannot be checked.

## How to get to it (user POV)

- From `/monitors`, open a monitor by choosing its name.
- The `Recent checks` section appears below the monitor details on `/monitors/{id}`.
- Checks appear only after the background scheduler has run the due monitor; the user does not trigger them from the page.

## Driving it with playwright-mcp

Preconditions:

- Logged in as `verify@example.com`; a monitor exists (create `Verify monitor` per `manage-monitors.md`).
- Use a public target such as `https://example.com`. Loopback and private-network targets are deliberately refused by the check engine.
- The scratch app can reach the public internet. In a sandbox whose network allowlist omits the target, use another public host that the allowlist permits, such as `https://pypi.org/`, and say so in the evidence.

- **Empty state.** Immediately after creating the monitor, `browser_snapshot` on `/monitors/{id}` → heading `Recent checks` and text `No checks yet`.
- **Run the engine.** In the run shell, execute `go run . schedule:run` with the scratch env from `../SKILL.md`. The command may stay busy for most of a minute because sub-minute tasks repeat inside that minute. Expect `run-due-checks` in its output.
- **Populated state.** Reload `/monitors/{id}` and take a fresh `browser_snapshot` plus screenshot → `Recent checks` contains `OK`, the expected status such as `200`, a latency such as `143ms`, and the check timestamp.
- **Confirm persistence.** `sqlite3 "$RUN_DIR/database.sqlite" "select ok,status_code,latency_ms,error,checked_at from checks order by checked_at desc;"` shows the same result; `select next_check_at from monitors` has advanced by the monitor interval.
- **Failure state.** When a recipe needs a failure, edit the monitor and change `Expected status` to `500` while keeping `https://example.com` as the target. Run `schedule:run` again and reload the page → the newest row shows `Failed`, status `200`, and an unexpected-status error. Do not use loopback as the target; the form rejects it and the engine refuses non-public targets.
- **Proof.** Save before/after ARIA snapshots and a screenshot under `$EVIDENCE_DIR/checks/`, plus the scheduler output and sqlite rows as text.

## Gotchas

- `serve` alone does not sweep monitors. Run `schedule:run` explicitly in the scratch environment. Production runs `schedule:work` (see `docker-entrypoint.sh`); `schedule:run` is the one-shot form this recipe uses.
- The engine's scheduled task is `run-due-checks`, which runs every 10 seconds without overlap.
- The unexpected-status error text is `expected status 500, got 200` when the target answers 200.
- `https://example.com` is the preferred live target because it is public, stable, and already passes monitor validation. Where the sandbox blocks it, `https://pypi.org/` (200) passes the same validation and gives the same results.
- Do not assert exact latency or timestamps. Assert the presence of a status code, a nonnegative latency, and a timestamp consistent with the check row.
- Loopback test servers do not prove this production path because the engine refuses non-public targets. Automated engine tests cover loopback with a test-only transport.

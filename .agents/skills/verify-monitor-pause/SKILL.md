---
name: verify-monitor-pause
description: Model-check the pause/resume/update lifecycle of a monitor row with TLC. Use whenever you change handlers/monitors/monitors.go, handlers/pauses/pauses.go, the Monitor model's IsPaused or NextCheckAt fields, or add any code that reads then saves a monitor — to confirm a pause or resume cannot be silently lost and a paused monitor never gets scheduled.
---

# Verify monitor pause lifecycle

## What is checked, in plain words

Two properties of one `monitors` row, checked by the TLC model checker over
every interleaving of two concurrent web requests:

- **PausedMeansUnscheduled** — a paused monitor is never scheduled for a
  check (`is_paused` implies `next_check_at IS NULL`). Harm if broken: the
  check engine fires checks on a monitor the user explicitly stopped.
- **PauseResumeSticks** — once a pause or resume commits, the row still
  shows it until a newer pause/resume commits. Harm if broken: a user
  pauses (or resumes) a monitor and a concurrent monitor edit silently
  reverts it.

## Expected result today

**Both invariants are expected to pass.** Pause and resume use targeted
model-query updates that always write `is_paused` and `next_check_at` in one
SQL statement. Monitor edit uses `model.Update` for the form columns, does not
write `is_paused`, and computes `next_check_at` in the same SQL statement with
a `CASE` expression over the row's current `is_paused` value.

Because no handler writes a stale in-memory copy of the row, a monitor edit
cannot restore an old pause state, and a pause cannot be left with a non-null
`next_check_at` by an edit that started before it.

If either invariant fails, treat it as a real regression unless the model no
longer describes the code — see "Keeping it in sync".

## How to run

Run the TLA+ spec `MonitorPause.tla` in this skill's directory with its
config `MonitorPause.cfg` through the `/pstack:statechart` skill. Invoke
that skill and hand it the spec and config; it runs TLC and prints each
invariant violation as a numbered path plus (when the check passes) a
chart of how the row moves between states. The run takes seconds once the
toolchain is installed (first run installs TLC + Java; `brew install mise`
is needed for that bootstrap).

Point `--out` (or the equivalent the skill offers) at a scratch dir outside
the repo.

## Telling a real bug from a modeling error

- `Begin(kind, s)` = the handler's `TeamMonitor`/`model.FromRoute` SELECT.
- `Commit(s)` = the handler's targeted UPDATE statement.
- The request record has no local row copy because the writes no longer use
  the SELECTed pause or scheduling values.

Each `Apply` case in the spec is annotated with the exact Go lines it
mirrors. If a counterexample mentions a step that code cannot produce —
e.g. a handler starts writing `is_paused` during a settings edit, or the
`CASE` expression is replaced with the Go value loaded before validation —
the model is stale, not the code. Replay the counterexample against
`handlers/monitors/monitors.go` and `handlers/pauses/pauses.go` line by
line; if it cannot happen, fix the model, never the property.

## Coverage record

Files and functions the model mirrors:

| Spec piece | Code | File |
|---|---|---|
| `Init` | `monitors.Store` (create: unpaused, scheduled) | `handlers/monitors/monitors.go` |
| `Apply("update")` | `monitors.updateMonitor` (locked re-read + `model.Update` with `CASE`, one transaction) | `handlers/monitors/monitors.go` |
| `Apply("pause")` | `pauses.Store` + model-query `Update` | `handlers/pauses/pauses.go` |
| `Apply("resume")` | `pauses.Destroy` + model-query `Update` | `handlers/pauses/pauses.go` |
| Begin/Commit split | `TeamMonitor` SELECT → targeted UPDATE | `handlers/monitors/monitors.go` |

Not covered (out of scope): `monitors.Destroy`/`Index`/`Show`/`Edit`,
the form columns of `monitors.Update` and the incident it closes when the
target changes (neither touches `is_paused`; incident behavior is covered in
`tests/feature/incidents_test.go`),
multi-monitor interactions, real timestamps (`next_check_at` is modeled as
set-or-NULL), more than two concurrent requests, and liveness ("a check
eventually runs"). The check engine's conditional schedule update is also
outside this web-request model; its pause and newer-schedule races are covered
directly in `tests/feature/checks_test.go`. Extend this model if those engine
semantics change or if the web handlers start sharing more scheduling state
with it.

**Sync commit:** the spec was last confirmed against code at `f384cfe`
(branch `claude/K98-66-reverb-live-dashboard`, 2026-12-27). Since `e84a1a2`,
`handlers/pauses/pauses.go` and `models/monitor.go` did not change, and
`handlers/monitors/monitors.go` changed only in `updateMonitor` (locked re-read
in a transaction, `CloseIncident` on target change; `is_paused` is still not
written), so `Apply("update")` still matches. `checks/checks.go` now locks the
row and writes incidents, but writes no pause or schedule field beyond the
existing conditional claim (`WHERE is_paused = false AND next_check_at = ?`),
so it stays outside the model. TLC passed at `f384cfe`. Earlier history: since
`550e89a`, the covered
file `handlers/monitors/monitors.go` changed (type and keyword columns, a
per-team create limit); `models/monitor.go` changed only in constants for
the other fields, and `handlers/pauses/pauses.go` did not change. Each
`Apply` case was re-read against that code and still matches. The record is
in `docs/verification/README.md`, section 1. K98-64 later moved the
monitor update into a transaction that locks and re-reads the row; `Apply("update")`
still matches because `is_paused` is not written. If any covered file changes
after that commit, diff it and re-confirm each `Apply` case before trusting a
pass. Move the sync commit forward only after you have verified the spec
describes the code at the new commit.

## When the covered code changes

1. Read the diff of the covered handlers.
2. Update the matching `Apply` case (or add a `kind`) in
   `MonitorPause.tla` so it mirrors the new Go lines.
3. Re-run the check. Judge each invariant against the table in "Expected
   result today": a newly breaking invariant is either a real regression
   or a stale model — decide by replaying the trace in the Go code.
4. If the race semantics change again (for example, a handler starts using
   values loaded before validation), collapse or expand `Begin`/`Commit`
   accordingly and re-check both invariants.
5. Update the sync commit.

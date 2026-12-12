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

## Expected result today (known finding)

**PauseResumeSticks is EXPECTED TO FAIL.** This is a real bug in the
current code, reported as a finding, not a modeling error:

1. Request A `POST /monitors/{m}/pause` loads the row (`monitors.TeamMonitor`).
2. Request B `POST /monitors/{m}` (update) loads the same row before A saves.
3. A saves `is_paused=true, next_check_at=NULL` (`pauses.Store`).
4. B saves its stale copy: `is_paused=false, next_check_at=now`
   (`monitors.Update` → `model.Save` writes every column).

The pause is silently reverted. The symmetric trace (resume reverted by a
stale update) also exists. Root cause: `TeamMonitor` + `model.Save` is a
read-modify-write with no transaction or version check.

**PausedMeansUnscheduled currently holds** — no existing handler can write
`is_paused=true` together with `next_check_at<>NULL`. It exists to catch
regressions (e.g. an update that schedules unconditionally, or a
pause/resume that forgets a field).

If your run shows different results than the above, either you fixed the
bug (update this section and the sync commit) or the model no longer
describes the code — see "Keeping it in sync".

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
- `Commit(s)` = the handler's `model.Save` UPDATE.
- `req[s].local` = the handler's in-memory `models.Monitor`.

Each `Apply` case in the spec is annotated with the exact Go lines it
mirrors. If a counterexample mentions a step that code cannot produce —
e.g. `model.Save` turns out to write only changed columns, or a
transaction is added around load+save — the model is stale, not the code.
Replay the counterexample against `handlers/monitors/monitors.go` and
`handlers/pauses/pauses.go` line by line; if it cannot happen, fix the
model, never the property.

## Coverage record

Files and functions the model mirrors:

| Spec piece | Code | File |
|---|---|---|
| `Init` | `monitors.Store` (create: unpaused, scheduled) | `handlers/monitors/monitors.go` |
| `Apply("update")` | `monitors.Update` + `model.Save` | `handlers/monitors/monitors.go` |
| `Apply("pause")` | `pauses.Store` | `handlers/pauses/pauses.go` |
| `Apply("resume")` | `pauses.Destroy` | `handlers/pauses/pauses.go` |
| Begin/Commit split | `TeamMonitor` SELECT → `model.Save` UPDATE | `handlers/monitors/monitors.go` |

Not covered (out of scope): `monitors.Destroy`/`Index`/`Show`/`Edit`,
multi-monitor interactions, the check engine (not yet implemented), real
timestamps (`next_check_at` is modeled as set-or-NULL), more than two
concurrent requests, and liveness ("a check eventually runs").

**Sync commit:** the spec was last confirmed against code at `95c672a`
(branch `ft/k98-62-monitor-crud-http`). If any covered file changed after
that commit, diff it and re-confirm each `Apply` case before trusting a
pass. Move the sync commit forward only after you have verified the spec
describes the code at the new commit.

## When the covered code changes

1. Read the diff of the covered handlers.
2. Update the matching `Apply` case (or add a `kind`) in
   `MonitorPause.tla` so it mirrors the new Go lines.
3. Re-run the check. Judge each invariant against the table in "Expected
   result today": a newly breaking invariant is either a real regression
   or a stale model — decide by replaying the trace in the Go code.
4. If the race itself is fixed in code (e.g. save becomes conditional, or
   load+save becomes atomic), collapse `Begin`/`Commit` accordingly and
   expect `PauseResumeSticks` to start passing — then delete or rewrite
   the "known finding" section.
5. Update the sync commit.

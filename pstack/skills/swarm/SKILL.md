---
name: swarm
description: "Fan out N parallel workers, drain them, and return one report. Use for /pstack:swarm, 'swarm this', or parallel coverage, races, gauntlets, and exploration."
triggers:
  - user
model: swe
---

# Swarm

## Start

Open a todolist with one entry per phase before launching anything.

1. Frame
2. Fan out
3. Aggregate
4. Report

## Phase A: Frame

1. State the done predicate and the artifact or report the swarm must return.
2. Choose the shape. Partition into slices, race N workers on identical briefs, or mix both. For a race or mixed shape, declare `first pass`, `rank all`, or `best-of` before spawning.
3. Use SWE for every worker. `run_subagent` has no per-call model argument in Devin, so choose the profile instead: `pstack:poteto-agent` for write-capable workers when available, `pstack:swe-explorer` for read-oriented verification or review, and `subagent_general` as the fallback. All pstack profiles and this skill pin `model: swe`; `subagent_general` inherits SWE from the parent skill. The `swarm workers` line in `~/.config/devin/pstack-models.md` documents this assignment; a missing file or line also means `swe`.
4. Give each worker its own writable output when it writes. Use a separate git worktree for repository edits. When workers verify or measure commits, each brief names the exact SHAs. A measurement brief also names the method (sample count, what one sample is, order). The worker records both in its result.

## Phase B: Fan out

Spawn all N workers in one message with `is_background: true` and the chosen profile. Cursor's `environment: "cloud"` and `cloud_base_branch` parameters are skipped in Devin. Run workers locally in separate worktrees unless the user explicitly asks for separate Devin cloud sessions.

Every brief stands alone. Include the goal, scope, exact slice or race arm, how to verify, and what to report. Reports use `PASS`, `ISSUES`, or `BLOCKED` with evidence. A worker that can prove a defect reports `ISSUES` and lists every issue it can prove, not only the first.

If a worker drops out, proceed with N-1 and note it.

## Phase C: Aggregate

Read the terminal results. Drop a result that does not record the SHAs and method its brief names, and respawn that worker once. After a second miss, record a gap. A gap does not count as a pass. For coverage, every required slice needs a result. For a race, apply the selection rule declared up front. Use first pass, rank all, or best-of. Do not paste raw worker dumps.

## Phase D: Report

Return one consolidated in-chat report with a result table, issue one-liners, gaps or dropouts, and the race rule when used.

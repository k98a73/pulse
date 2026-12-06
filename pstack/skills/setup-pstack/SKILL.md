---
name: setup-pstack
description: Configure this Devin adaptation of pstack to use SWE models and write the user-level pstack model settings file. Use for /pstack:setup-pstack, "configure pstack models", or repairing a legacy pstack model file.
triggers:
  - user
model: swe
---

# Setup pstack

Write Devin's pstack model settings to `~/.config/devin/pstack-models.md`.

This Devin adaptation uses `swe` for every role. Cursor-specific reasoning budgets, vendor panels, concrete vendor model slugs, and reasoning-level suffixes are skipped. Devin's `run_subagent` does not accept a per-call model argument; the SWE assignment is enforced by `model: swe` in the pstack skills and custom subagent profiles.

## Steps

### 1. Load current state

Read `~/.config/devin/pstack-models.md` if it exists. Treat every legacy non-SWE model slug as stale. If the file already matches the shape in step 4, tell the user it is already current and stop unless they asked for a rewrite.

### 2. Confirm overwrite

If the file exists and differs, use `ask_user_question` before overwriting it. Offer these choices, with the first marked as recommended:

- `Write SWE defaults (recommended)`
- `Keep the existing file unchanged`

If the user keeps the file, stop and report that legacy entries are interpreted as `swe` by this adaptation.

### 3. Validate

Create `~/.config/devin/` when it does not exist. Do not write the file anywhere else. Do not write real model names other than `swe`.

### 4. Write the settings file

Overwrite the file with exactly this content:

```markdown
# pstack model configuration for Devin. One line per role.
# This adaptation uses Devin's SWE model everywhere. Repeated entries in panel roles control panel size.
# defaults: swe
feature, refactoring: swe
bug-fix: swe
perf-issue: swe
hillclimb: swe
judgment and prose: swe
arena runners: swe, swe, swe
arena cross-judge pool: swe
swarm workers: swe
interrogate reviewers: swe, swe, swe
```

### 5. Confirm

Tell the user which file was written. pstack skills read it when they pick a panel size or document a role's model. Re-running this skill repairs legacy non-Devin model files that were copied into the Devin path.

### 6. Offer verification skills (optional)

Check whether the project has a way to drive the real app for proof (a `verify-*` skill, or an existing harness). If not, offer once: "want a project-local verification skill, so agents can drive the app the way a user does and prove changes work? I can generate one with /pstack:create-verification-skill." On yes, invoke `/pstack:create-verification-skill`. On no, move on without pushing.

Check whether the project already has a formal verification skill (a project skill that runs a model checker, a proof, or another verifier against the code). If not, offer once: "want a formal verification skill, so agents can prove a key property of your code holds in every case in scope, not only the cases tests reach? I can generate one with /pstack:create-formal-verification-skill." On yes, invoke `/pstack:create-formal-verification-skill`. On no, move on without pushing.

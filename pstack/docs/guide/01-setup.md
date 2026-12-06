# Setup

## Install the plugin

From the parent project directory, run:

```bash
devin plugins install --local ./pstack
```

Devin installs the plugin skills under the `pstack:` namespace, for example `/pstack:poteto-mode`.

## Write the SWE settings file

Run:

```text
/pstack:setup-pstack
```

This adaptation uses Devin's `swe` model alias for every role. It writes `~/.config/devin/pstack-models.md`, which records the role mapping and panel sizes. Cursor-style model detection, vendor panels, reasoning budgets, and reasoning-level suffixes are skipped.

## Start a task

Use `/pstack:poteto-mode` with a goal and a check that can pass or fail:

```text
/pstack:poteto-mode reproduce the ordering race, fix the root cause, and prove the fix against the real API
```

Devin does not have Cursor Custom Modes. Start each new task with `/pstack:poteto-mode` when you want the full workflow.

## Verification skills

After setup, pstack can offer to generate:

- `/pstack:create-verification-skill` — a project-local skill that drives the real app like a user;
- `/pstack:create-formal-verification-skill` — a project-local formal verification workflow where tests cannot reach the important cases.

Both are optional. Generate the verification skill when the project has no scripted way to prove behavior.

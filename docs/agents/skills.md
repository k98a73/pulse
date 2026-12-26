# Agent Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
- `pr-report` — Generating a standalone HTML report explaining a PR's changes and assessing merge risk.
- `code-proof` — Proving or refuting a spec for a few functions with Lean 4 (breeze lane only). See the section below before running it.

## code-proof (from facebookresearch/code-proof)

Use it to check whether a few functions, sequential or concurrent, meet a spec, or to search for a counterexample. The result is about a hand-written Lean model of the code, not the code itself. For the monitor pause/resume lifecycle, use `verify-monitor-pause` instead.

- Only the breeze lane is vendored. Ignore the flight and cert instructions in its `SKILL.md`.
- If `lake` is missing, run `bash .claude/code-proof/setup.sh` first. The first run downloads about 600 MB, so raise the command timeout or run it in the background.
- Run `source .claude/code-proof/env.sh` in every shell that calls `lake` or the breeze scripts.
- Runs are written to `.code-proof/`, which is git-ignored. In a cloud session, copy any report worth keeping to a tracked path and commit it, or it is lost with the session.

Origin, license notes, and update steps are in `.claude/code-proof/SOURCE.md`.

## pstack (cursor/plugins 由来)

`.agents/skills/` の `poteto-*`, `principle-*`, `architect`, `arena`, `interrogate`, `tdd` などは、cursor/plugins の `pstack` (v0.15.51) から取り込んだ汎用スキルです。取得元とローカルの変更点は `.claude/pstack/SOURCE.md` にあります。

Overlap with repo skills (use the repo skill for this repo's own work; use pstack for general method):

- `grilling` / `grill-with-docs` vs `interrogate` — Interview-style stress test vs adversarial review that needs a run to prove findings.
- `domain-modeling` vs `principle-model-the-domain` — Repo glossary and ADR work vs a general modeling principle.
- `pr` vs `technical-writing` — This repo's PR body format vs general writing rules.
- `verify-pulse` vs `create-verification-skill` — The Pulse-specific check vs a generator for new project check skills.

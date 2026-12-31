# Pulse — Laravel Go Application

Pulse is a multi-tenant uptime monitoring service with public status pages, built on Laravel Go (0.x beta) with an Inertia + React + TypeScript + Tailwind frontend. Users register monitors (HTTP / TCP / keyword / SSL); a background engine checks them and broadcasts down/recovery events to dashboards and notifications; an unauthenticated page at `/status/<team>` publishes uptime history.

- Local dev database: SQLite (`DATABASE_URL=sqlite:storage/database.sqlite`, driver `sqlite.Driver` in `bootstrap/app.go`).
- Public status pages are served on subdomains: `pulse.<custom-domain>`.

## Project Docs (read on demand)

Read these only when the task touches the area — they are not needed for every change:

- `docs/agents/product.md` — Domain overview, planned data model, roadmap. Read before working on monitors, checks, incidents, or status pages.
- `docs/agents/architecture.md` — Feature-to-framework mapping (scheduler, tasks, queues, events, broadcasting) and planned package layout. Read before implementing the check engine or background plumbing.
- `docs/agents/layout.md` — What lives in each top-level package. Read before creating a new package or when unsure where code belongs.
- `docs/agents/skills.md` — Index of `.agents/skills/` and when to load each. Read before loading a skill.
- `docs/agents/testing.md` — Per-repo test strategy and rules. Read before writing or editing tests.
- `docs/agents/operations.md` — Deployment model, production env requirements, and GitHub repo settings. Read for deployment, CI, or repo-setting changes.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)
- Enable git hooks (secret scanning via betterleaks): `brew install betterleaks pre-commit && pre-commit install --hook-type pre-commit --hook-type pre-push`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Avoid `git worktree add`. Use a worktree only when the work cannot be done in the current checkout. If you create one, remove it with `git worktree remove <path>` as soon as it is no longer needed, and check with `git worktree list` that nothing is left behind.
- When implementing UI, load the `ui-sdk` skill first and check whether the UI you're building can reuse any of UI SDK's React components before writing custom ones.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Production verification

- After checking a change on production (https://pulse.k98a73.com/), delete any test data you created there, such as test monitors, once the check is done. Leaving them running keeps checks and database rows accumulating.
- Only delete the data you created. Do not change existing monitors or other records.

## Keeping docs current

The user-facing docs are `README.md` and `docs/setup.md`, `docs/architecture.md`, `docs/environment.md`, `docs/deployment.md`, plus `docs/agents/operations.md` and the system diagram `docs/architecture/pulse-system.drawio` (with its export `pulse-system.drawio.svg`). When a change affects what they describe, update them in the same change (same PR). Leave them alone when the change does not affect them.

- Setup steps, required tools, versions, or commands (`go.mod`, `package.json` engines and scripts): `docs/setup.md`, and the stack table in `README.md`.
- Environment variables added, removed, renamed, or with a changed default: `.env.example` and `docs/environment.md`.
- Check flow, monitor types or limits, routes, data model or migrations, scheduled jobs, or features that are implemented or still planned: `docs/architecture.md`, and the feature list and roadmap in `README.md`.
- CI workflows, deployment, production configuration, cron/scheduler, monitoring, or GitHub repository settings: `docs/deployment.md` and `docs/agents/operations.md`.
- Services or infrastructure in the system diagram: edit `pulse-system.drawio` and re-export `pulse-system.drawio.svg`.

Write `README.md` and `docs/setup.md`, `docs/architecture.md`, `docs/environment.md`, `docs/deployment.md` in Japanese. `docs/agents/` and this file stay in English. Never write email addresses, project IDs, account names, or secrets in these docs, since the repository is public.

## Recording work in docs/articles

When work hits a snag, fails, or requires non-obvious troubleshooting, record it in `docs/articles/` as raw material for future technical articles. Follow the template at [docs/articles/_template.md](docs/articles/_template.md): one file per service/tool named after it (no dates), topics appended as `##` sections. Never include secrets, account emails, project IDs, or tokens.

For Laravel Go specifically, use [docs/articles/laravel-go.md](docs/articles/laravel-go.md). Record anything that would interest someone evaluating Laravel Go — not just snags, but also good points, bad points, and gotchas (e.g. differences from Laravel PHP, framework beta rough edges, undocumented APIs you had to read the source for).

## Skills

Load the relevant skill under `.agents/skills/` for the area you are working in — see `docs/agents/skills.md` for the index.

pstack skills (`/poteto-mode`, `/architect`, `/interrogate`, and the rest) are written with Cursor names. Before you follow one in a session, read the adapter for your agent once: Claude Code uses `.agents/docs/harness/claude-code.md`, Antigravity uses `.agents/docs/harness/antigravity.md`. Model roles come from the user's own pstack rule, not from this file.

To prove or refute a spec for a few functions with Lean 4, use the `code-proof` skill (breeze lane only). If Lean is missing, run `bash .claude/code-proof/setup.sh` first; see `docs/agents/skills.md`.

## Agent skills

### Issue tracker

Issues are tracked in the Linear `pulse` project (k98a73 workspace), not GitHub Issues. See `docs/agents/issue-tracker.md`.

Work branches must be named `<prefix>/<Issue ID>-<チケット内容>`:

- `prefix`: change type such as `fix`, `ft`
- `Issue ID`: the Linear issue ID (e.g. `K98-62`)
- `チケット内容`: what the ticket implements, in concise English, kebab-case
- Example: `ft/k98-62-monitor-crud-http`. Never include personal identifiers (username, email local part, etc.) in branch names.

### Domain docs

Single-context: `GLOSSARY.md` at the repo root, ADRs under `docs/adr/`. See `docs/agents/domain.md`.

# pstack in Devin

This file is the Devin adapter note for the ported pstack copy. The operational mapping is also embedded in `skills/poteto-mode/SKILL.md`.

## Implemented conversions

| Cursor concept | Devin adaptation |
| --- | --- |
| `Task` | `run_subagent` |
| `subagent_type: generalPurpose` | `profile: subagent_general` |
| read-only subagents | `profile: pstack:swe-explorer` when available, otherwise `subagent_general` with explicit read-only instructions |
| `run_in_background: true` | `is_background: true` |
| Cursor cloud agents and `cloud_base_branch` | local background subagents in separate git worktrees |
| `AskQuestion` | `ask_user_question` |
| `disable-model-invocation: true` | `triggers: user` in skill frontmatter |
| `.cursor/skills/` | `.agents/skills/` |
| `~/.cursor/skills/` | `~/.config/devin/skills/` |
| Cursor model slugs and reasoning suffixes | `model: swe` in skills and custom subagent profiles |
| transcript mining | exported ATIF transcripts from `devin --export <path>` only |

## Skipped Cursor-only features

Write `Skipped in Devin: <step>. <reason>.` when one of these appears in a workflow and continue with the next implementable step:

- Custom Modes
- Cursor `/loop`
- Cursor `/deslop`
- `control-ui` and `control-cli` from `cursor-team-kit`
- Cursor cloud-agent machine semantics and dashboards
- Cursor Automations, webhook routines, `update_state`, and secret-request cards
- Bugbot-specific setup or wait steps
- Cursor plugin marketplace installation commands
- path-triggered skill activation from Cursor `paths:` frontmatter

## Replacements that are implementable

- For UI verification, use a project `verify-*` skill, Devin browser tools, Playwright, or CDP.
- For CLI/TUI verification, use tmux, a PTY, or scripted terminal output.
- For repeated checks, use a watcher subagent or timed shell loop.
- For skill authoring, use Devin's `SKILL.md` format or an available `skill-creator` skill.
- For PR automation, use `gh` or the forge CLI named by the playbook.

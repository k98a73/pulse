# pstack for Devin

This is a Devin adaptation of [`backnotprop/pstack`](https://github.com/backnotprop/pstack), itself a standalone mirror of Cursor's `cursor/plugins/pstack` skills.

pstack is a set of rigorous engineering workflows: `poteto-mode`, focused playbooks, review panels, verification workflows, and short principle skills. The goal is not more generated code. The goal is smaller, better-verified changes.

## What changed in this copy

- Converted the plugin layout to Devin's plugin format with `.devin-plugin/plugin.json`.
- Converted Cursor's `disable-model-invocation` skill flag to Devin `triggers: user`.
- Pinned every pstack skill and custom subagent to Devin's `swe` model alias.
- Converted Cursor `Task` subagent instructions to Devin `run_subagent` profiles.
- Added `pstack:swe-explorer` for read-oriented SWE exploration and review.
- Converted project/user skill paths to `.agents/skills/` and `~/.config/devin/skills/`.
- Cursor cloud-agent fan-out is mapped to local background subagents in separate git worktrees.
- Cursor transcript mining is available only through exported Devin ATIF transcripts (`devin --export <path>`); otherwise those mining steps are skipped explicitly.
- Cursor-only features that have no Devin equivalent are skipped rather than emulated: Custom Modes, `/loop`, `/deslop`, `control-ui`, `control-cli`, Cursor Automations, Bugbot-specific automation setup, webhook routines, and secret-request cards.
- The upstream Benny automation pack and Cursor marketplace metadata are intentionally omitted from this adaptation.

## Install locally

From the parent project directory:

```bash
devin plugins install --local ./pstack
```

When installed, plugin skills are namespaced:

```text
/pstack:poteto-mode <task>
/pstack:setup-pstack
/pstack:arena <task>
/pstack:swarm <task>
```

## Models

This adaptation uses `swe` everywhere. Devin's `run_subagent` does not accept a per-call model argument, so SWE is enforced structurally:

- every `skills/*/SKILL.md` has `model: swe`;
- `agents/poteto-agent.md` has `model: swe`;
- `agents/comment-sicko.md` has `model: swe`;
- `agents/swe-explorer.md` has `model: swe`.

`subagent_general` inherits the parent model, so workers spawned from these skills also run on SWE. Review panels use multiple independent SWE subagents. Diversity comes from separate context, separate worktrees, and independent verification rather than mixing model vendors.

Run `/pstack:setup-pstack` once to write `~/.config/devin/pstack-models.md`. The file records the SWE role mapping and panel sizes.

## Main entry point

Use `/pstack:poteto-mode` for non-trivial work:

```text
/pstack:poteto-mode reproduce the ordering race, fix the root cause, and prove the fix against the real API
```

`poteto-mode` chooses a playbook, delegates focused work to SWE subagents, verifies against the real artifact, and keeps a decision trail for long runs.

## Important skills

| Skill | Use it for |
|---|---|
| `/pstack:poteto-mode` | Non-trivial engineering work with rigorous verification |
| `/pstack:setup-pstack` | Write or repair the SWE model configuration |
| `/pstack:architect` | Settle types and module shape before implementation |
| `/pstack:arena` | Generate several independent attempts and synthesize the best one |
| `/pstack:swarm` | Parallel checks, slices, races, and exploration |
| `/pstack:interrogate` | Adversarial review; only runtime-proven findings survive |
| `/pstack:blast-radius` | Prove what a small diff can break outside itself |
| `/pstack:how` | Explain how code works now |
| `/pstack:why` | Explain why code or a decision came to be |
| `/pstack:no-comments` | Remove unjustified comments using an independent reviewer |
| `/pstack:unslop` | Remove AI tells from prose |
| `/pstack:create-verification-skill` | Generate a project-local skill that drives the real app |
| `/pstack:maintain-verification-skill` | Keep that verification skill and feature map current |
| `/pstack:show-me-your-work` | Keep a decision log for long or unattended work |
| `/pstack:automate-me` | Turn working conventions into a personal mode skill |
| `/pstack:reflect` | Turn lessons from a finished run into skill edits |
| `/pstack:poteto-help` | Help choosing a skill, playbook, or principle |

## Verification surfaces

Use the project's generated `verify-*` skill when one exists. Otherwise:

- web and Electron: Devin browser tools, Playwright, or CDP;
- CLI and TUI: tmux, a PTY, or scripted terminal output;
- services and APIs: real HTTP requests plus observable state;
- UI evidence: screenshots or recordings captured from the running app.

## Transcript-dependent workflows

`recall`, `automate-me`, `reflect`, eval contamination checks, and session pickup can use exported ATIF transcripts. Start Devin with `devin --export <path>` when you want those workflows to inspect a session later. Without exports, they skip transcript mining explicitly and use live repository state instead.

## License

MIT. See [`LICENSE`](LICENSE). Upstream pstack is by Lauren Tan / poteto.

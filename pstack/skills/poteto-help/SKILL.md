---
name: poteto-help
description: Guides users through this Devin adaptation of pstack, /pstack:poteto-mode, and picking the skill, playbook, or principle for a task. Type /pstack:poteto-help with a question.
triggers:
  - user
model: swe
---

# Poteto help

Answer the user's question about pstack, hand them a prompt they can send, and link the file the answer came from. For a help question, do not start the work. The user asked how, and a pstack run spends real tokens, so let them send the prompt.

A message that asks for work, such as "use pstack to fix this bug", is not a help question. Read [`poteto-mode`](../poteto-mode/SKILL.md), do the work under it, and mention once that Devin has no Cursor Custom Mode, so the user should invoke `/pstack:poteto-mode` for each new task where they want the full workflow.

This file maps questions to the skills and guide pages that hold the answers. Those files own the details. Read the file you route to before quoting it, and trust it when it disagrees with this map. Link local files when useful.

## Find out what they need

Infer the need from the message and the conversation. If the need is unclear, use `ask_user_question` with these options, then answer only the section they pick:

- Get set up
- Start a task with `/pstack:poteto-mode`
- Pick a skill for a situation
- Fix a run that went wrong
- Make pstack my own

Check state that changes the answer:

- No `~/.config/devin/pstack-models.md` means `/pstack:setup-pstack` has not run. The default is still `swe` for every role, so setup is mainly confirmation and panel sizing.
- No `verify-*` skill in `.agents/skills/` means agents have no scripted way to drive the app. Mention `/pstack:create-verification-skill` when the question is about proving a change works.
- No formal verification skill means no property is checked past what tests reach. Mention `/pstack:create-formal-verification-skill` when the question is about a race, invariant, or another case tests rarely hit.

## Get set up

1. Install this copy from the parent project directory with `devin plugins install --local ./pstack`.
2. Run [`/pstack:setup-pstack`](../setup-pstack/SKILL.md). It writes `~/.config/devin/pstack-models.md` with `swe` for every role and records panel sizes.
3. Start a real task with `/pstack:poteto-mode`, a goal, and a check that can pass or fail.

Installing changes nothing until the user invokes a skill. The [README](../../README.md) and [guide page 1](../../docs/guide/01-setup.md) have details.

If cost is the worry, say where the tokens go and how to spend fewer. pstack spends extra tokens on subagents and review panels. Use a shorter panel, fewer workers, or a smaller task slice. Every role uses `swe`; there is no cheaper vendor role in this adaptation. Save `/pstack:poteto-mode` for work that needs rigor.

## Start a task with `/pstack:poteto-mode`

`/pstack:poteto-mode` matches the task to a playbook, copies the playbook's steps into the todo list, and runs other skills as the steps need them. A good prompt states the goal and how to tell it is done. It does not list skills, because a hand-written sequence tends to drop or reorder steps the playbook would keep. Read [`references/prompting.md`](references/prompting.md) before helping word one. [Guide page 2](../../docs/guide/02-poteto-mode.md) has examples.

Devin has no Cursor Custom Modes. Start each new task with `/pstack:poteto-mode` when you want the full workflow. Mid-chat, saying "new task" makes the mode match a fresh playbook.

`/pstack:poteto-mode` uses `pstack:poteto-agent` for implementation subagents and `pstack:swe-explorer` for read-oriented exploration when those plugin profiles are available. Both are pinned to `swe`.

## Pick a skill

The default answer is `/pstack:poteto-mode`, which runs most of the others when its steps need them. Name a skill directly when the user wants more or less of something than the playbook gives. Read the skill before recommending it, and give one example prompt.

| The user wants to | Skill |
|---|---|
| Do any non-trivial task with rigor | [`/pstack:poteto-mode`](../poteto-mode/SKILL.md) |
| Check that the agent understood the goal before it starts | [`/pstack:in-your-own-words`](../in-your-own-words/SKILL.md) |
| Get a prompt rewritten deeper, not bigger | [`/pstack:sharpen`](../sharpen/SKILL.md) |
| Learn expert words for what they are building | [`/pstack:reframe`](../reframe/SKILL.md) |
| Know how code works now, or where new code should live | [`/pstack:how`](../how/SKILL.md) |
| Know why code is shaped this way | [`/pstack:why`](../why/SKILL.md) |
| Understand a change or subsystem plainly | [`/pstack:teach`](../teach/SKILL.md) |
| Catch up on their own recent exported transcripts | [`/pstack:recall`](../recall/SKILL.md) |
| Catch up on what changed in this chat | [`/pstack:ketchup`](../ketchup/SKILL.md) |
| Know what a small diff could break outside itself | [`/pstack:blast-radius`](../blast-radius/SKILL.md) |
| Settle types and module shape before code | [`/pstack:architect`](../architect/SKILL.md) |
| Get several attempts at one brief, merged into the best one | [`/pstack:arena`](../arena/SKILL.md) |
| Run parallel checks over slices, or race workers | [`/pstack:swarm`](../swarm/SKILL.md) |
| Have independent SWE reviewers attack a diff | [`/pstack:interrogate`](../interrogate/SKILL.md) |
| Fix a bug test-first when a cheap local test exists | [`/pstack:tdd`](../tdd/SKILL.md) |
| Strip comments before review | [`/pstack:no-comments`](../no-comments/SKILL.md) |
| Clean AI tells out of prose | [`/pstack:unslop`](../unslop/SKILL.md) |
| Write docs or PR prose to a standard | [`/pstack:technical-writing`](../technical-writing/SKILL.md) |
| Give agents a scripted way to drive the app | [`/pstack:create-verification-skill`](../create-verification-skill/SKILL.md) |
| Maintain that verification skill | [`/pstack:maintain-verification-skill`](../maintain-verification-skill/SKILL.md) |
| Formally verify a race or invariant | [`/pstack:create-formal-verification-skill`](../create-formal-verification-skill/SKILL.md) |
| Maintain a formal verification | [`/pstack:maintain-formal-verification-skill`](../maintain-formal-verification-skill/SKILL.md) |
| Vet a performance number | [`/pstack:benchmark-checklist`](../benchmark-checklist/SKILL.md) |
| Run a large or cross-cutting change | [`/pstack:figure-it-out`](../figure-it-out/SKILL.md) |
| Keep a decision log during a run | [`/pstack:show-me-your-work`](../show-me-your-work/SKILL.md) |
| Write or repair the SWE role mapping | [`/pstack:setup-pstack`](../setup-pstack/SKILL.md) |
| Turn working habits into a personal mode skill | [`/pstack:automate-me`](../automate-me/SKILL.md) |
| Turn lessons from a finished run into skill edits | [`/pstack:reflect`](../reflect/SKILL.md) |
| Stop agents from repeating the same mistakes | [`/pstack:correct`](../correct/SKILL.md) |
| Audit agent-facing prose and delete what does not earn tokens | [`/pstack:no-prose`](../no-prose/SKILL.md) |
| Find their way around pstack | `/pstack:poteto-help` |

If a skill directory next to this one is missing from the table, read its frontmatter and route by its description. `make-bot-ui` intentionally reports `Skipped in Devin` because Cursor Automations are not portable.

Close calls:

- `/pstack:how` explains what the code does. `/pstack:why` explains the reasons. `/pstack:teach` runs one or both and explains the result plainly.
- `/pstack:arena` gives every worker the same brief and merges the best parts. `/pstack:swarm` splits work into slices or a race and returns one report.
- `/pstack:interrogate` reviews the diff. `/pstack:blast-radius` looks for breakage outside the diff and proves the one fact that makes the change safe.
- `/pstack:recall` rebuilds context across exported transcripts. `/pstack:ketchup` covers only this chat since the user's last message.
- `/pstack:figure-it-out` designs one rigorous run. The Autonomous run playbook drives one task to a finish condition.
- `/pstack:correct` starts from recurring agent mistakes and encodes fixes. `/pstack:no-prose` audits existing docs, rules, and skills top-down.

Not in this Devin adaptation:

- `/deslop`, `control-cli`, and `control-ui` are Cursor-team-kit features and are skipped.
- Cursor `/loop` and built-in `create-skill` are skipped or replaced with Devin equivalents.
- Cursor Automations and webhook routines are skipped.
- pstack has no `/orchestrate` skill.

## Playbooks and principles

Playbooks are step lists inside `/pstack:poteto-mode`, not skills, so they have no slash command. Inside `/pstack:poteto-mode`, describing the task picks one, and these phrases name one directly:

- "babysit this pr" or "check on pr 123" runs Babysit.
- "land the stack" runs Shipping.
- "take over this branch" runs Session pickup.
- "pause safely" runs Pause safely.
- "full autopilot on this queue" runs Autopilot-full. "autopilot, don't merge" runs Autopilot-stack.
- "run the eval playbook" runs Eval.

The Playbooks section of [`poteto-mode`](../poteto-mode/SKILL.md) lists every playbook. [Guide page 6](../../docs/guide/06-verify-and-ship.md) covers opening, babysitting, and landing a PR.

Principles are one-rule skills that `/pstack:poteto-mode` reads and cites in its replies. The user rarely invokes one. They steer with the names instead, as in "apply prove it works. show me the real output." Typing `/pstack:principle-<name>` still loads one on demand. [Guide page 8](../../docs/guide/08-principles.md) lists them.

## Fix a run that went wrong

| Symptom | Fix |
|---|---|
| The workflow faded after a few turns | Devin has no Custom Mode. Start the next task with `/pstack:poteto-mode` again. |
| A question got treated as the next step of the last task | Say "new task", or say the turn does not need the mode. |
| A new setup choice had no effect | The settings file is consulted at setup/read time. Re-run `/pstack:setup-pstack` or inspect `~/.config/devin/pstack-models.md`. |
| Runs cost more than expected | See the cost paragraph under Get set up. |
| A skill did not load on its own | These skills are user-triggered or invoked by `poteto-mode`; they do not auto-load from Cursor path triggers. |
| Parallel agents overwrote each other | Give each agent its own worktree before starting. |
| An overnight run moved but finished nothing | Use a check that can pass or fail, not a duration. See [guide page 7](../../docs/guide/07-overnight.md). |
| The reply claims success from a green build | Ask for the real command, flow, stored value, or profile. That is the prove-it-works principle. |

For a run that drifts, [`references/prompting.md`](references/prompting.md) has one-line steers. [Guide page 10](../../docs/guide/10-recipes-and-pitfalls.md) has more pitfalls and recipes.

## Make pstack my own

- [`/pstack:automate-me`](../automate-me/SKILL.md) drafts a personal mode skill from exported transcripts or explicit habits.
- [`/pstack:reflect`](../reflect/SKILL.md) after a session turns its lessons into skill edits the user approves.
- `/pstack:poteto-mode write a skill for <workflow>` runs the authoring playbook. The eval playbook tests a skill change blind.
- Fix a misbehaving skill in its own change, not inside the feature work where it went wrong.

[Guide page 9](../../docs/guide/09-make-it-yours.md) covers each of these.

## Reply

Lead with the answer. Give at most one example prompt in a code block, adapted from [`references/recipes.md`](references/recipes.md) when one fits, then the link to that file. Keep it short unless the user asked for the whole map.

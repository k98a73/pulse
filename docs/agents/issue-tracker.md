# Issue tracker: Linear

Issues and specs for this repo live in **Linear**, in the `pulse` project of the `k98a73` workspace:

- Project: https://linear.app/k98a73/project/pulse-19dc6cfe47d4/issues
- Default view: board layout, ordered by priority, grouped by workflow state

Do not use `gh issue` or `glab` for issue work in this repo.

## Conventions

- Use the Linear MCP tools to read and write issues when the session has them.
  Without them, use the Linear API (`https://api.linear.app/graphql`) with the user's
  API key if available; otherwise ask the user to paste issue content and present new
  issues/comments as drafts for them to apply.
- Use Linear's native sub-issues and blocking relations for hierarchy/dependencies.
- Write issue titles and bodies in Japanese.

## When a skill says "publish to the issue tracker"

Create an issue in the Linear `pulse` project (or draft it for the user to create).

## When a skill says "fetch the relevant ticket"

Fetch it from Linear as described above.

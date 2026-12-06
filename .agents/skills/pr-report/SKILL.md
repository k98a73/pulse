---
name: pr-report
description: "Generate a standalone HTML report for a pull request: a concise Japanese explanation of its changes plus a merge-risk assessment, styled on the Digital Agency design system. Use when asked for a PR report, a written explanation of a PR's changes, or a merge-risk review."
metadata:
  credits:
    skill: merge-risk
    url: "https://github.com/warpdotdev/common-skills/blob/main/.agents/skills/merge-risk/SKILL.md"
---

Produce a single self-contained HTML report that combines an explanation of a
PR's changes and a merge-risk assessment. Copy [`template.html`](template.html)
from the same directory and replace every `{{PLACEHOLDER}}`.

## Writing the report

- Write all report body text in Japanese (です・ます style), in short,
  concise sentences.
- Keep identifiers such as file names, function names, and commands in
  English inside `<code>`.
- Do not repeat in prose what a table or diagram already conveys.

## Process

### 1. Gather the PR's information

- If a PR number is given, run `gh pr view <N> --json title,body,author,files,baseRefName,headRefName,additions,deletions,url` and `gh pr diff <N>`.
- Otherwise look up the current branch's PR with `gh pr view`. If no PR
  exists yet, use `git merge-base origin/main HEAD` and diff from there.
- Read the PR description and linked Issues too (needed for the alignment
  assessment). Where `gh` is unavailable, fall back to `git log` /
  `git diff`.

### 2. Write the change explanation

- `CHANGE_OVERVIEW`: context, purpose, and a summary of the changes in 2-3
  sentences.
- `KEY_CHANGES`: 4-8 `<li>` items, one line each. Cover additions,
  removals, new dependencies, config changes, and breaking changes
  without omission.
- `FILE_TABLE_ROWS`: `<tr>` rows covering every file in the diff (path,
  kind, what changed, +/-). Group related files; bundle trivial files
  under "その他".
- `DIAGRAM`: one minimal figure (`<pre>` text diagram or inline SVG) that
  best conveys the point — call tree, file structure, or data/control
  flow. If not needed, delete the whole figure block.

### 3. Assess the merge risk

Evaluate all five axes in the assessment table (do not omit rows), each
marked ✅ / 👀 / ⚠️. In the gap column, list risk-raising points concisely,
referencing relevant files with `<code>` or a link to the PR diff. Write
「特になし」 when there is no gap.

| Axis | ✅ | 👀 | ⚠️ | Criteria |
| --- | --- | --- | --- | --- |
| 整合性 (Alignment) | 良好 | 概ね一致 | 不整合 | Does the code match the PR description and Issue? Assumptions about behavior and drive-by changes must be stated. |
| 影響範囲 (Impact) | 小 | 中 | 大 | Is the change contained, avoiding sensitive paths? This repo's critical paths: the monitor check engine, down/recovery detection and incident events, notification delivery, public status pages, and multi-tenant data isolation. Any change touching these — or broadcasting, queues, scheduling, auth/policies, secrets, migrations, dependency updates, infra/config — is high risk regardless of diff size. Always flag changes that widen access, loosen validation, cross team boundaries, or log sensitive data. |
| 検証状況 (Verification) | 十分 | 一部不足 | 不足 | Is the behavior verified? Behavior changes need feature tests (`go test ./...`) per the `testing-laravel-go-apps` skill — HTTP tests with subsystem fakes for handlers, direct tests for jobs/listeners/scheduled logic. Frontend changes need `npm run types:check` at minimum. Before/after evidence is preferred. Are edge cases tested, or documented if untested? |
| ロールバックコスト (Rollback cost) | 低 | 中 | 高 | Can it be reverted after merge? Two-way doors are low cost; one-way doors (destructive operations, hard-to-reverse decisions) are high cost. |
| エラー検知 (Error detection) | 良好 | 一部不足 | 不足 | If it breaks in production, do we notice before users report it? Any swallowed errors or fallbacks that mask breakage? N/A (treated as ✅) when not applicable. |

Overall risk (低 / 中 / 高):

- ⚠️=3, 👀=2, ✅=1
- Weights: Impact ×2, Verification ×2, Rollback cost ×1.5, Error
  detection ×1, Alignment ×1
- Weighted average: <1.5 → 低, 1.5-<2.25 → 中, ≥2.25 → 高

Keep the numbers and calculation internal; do not print them in the
report.

### 4. Generate the HTML

1. Copy `template.html` and replace every `{{PLACEHOLDER}}`. Leave no
   placeholder behind.
2. Blocks wrapped in `<!-- OPTIONAL -->` are deleted entirely when
   unused.
3. Verdict chips use `<span class="verdict v-good|v-mid|v-bad">` with
   "icon + Japanese label" (e.g. `<span class="verdict v-bad">⚠️ 不足</span>`).
   N/A uses `v-good`.
4. The overall panel uses the `r-low` / `r-medium` / `r-high` class with
   the label 低 / 中 / 高.
5. Write the output as `pr-<N>-report.html` (`pr-report.html` when there
   is no PR) at the repository root, then tell the user the file path.

The HTML must be self-contained with no JavaScript and only inline CSS
(no external dependencies other than CDN web fonts). Colors are always
dark (light only when printed); do not add a theme toggle.

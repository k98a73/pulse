# pstack in Google Antigravity

pstack skills are written with Cursor names. In Antigravity, read this file once per session, then map each Cursor name in a skill with the tables below. If a Cursor name has no row, drop it and say so.

出典: https://antigravity.google/docs/skills.md 、https://antigravity.google/docs/subagents/ 、https://antigravity.google/docs/models?app=antigravity 、https://antigravity.google/docs/sdk/subagents/ (確認日 2026-12-22)

## Skills

| Item | Antigravity |
| --- | --- |
| Location | `<workspace>/.agents/skills/<name>/SKILL.md`。このリポジトリの pstack スキルはここにある。 |
| Frontmatter | `name`、`description`(必須)、`disable-slash-command`(任意)。 |
| Invocation | エージェントが自動で使う。`/<skill-name>` でも呼べる。 |

Antigravity の frontmatter には `disable-model-invocation` の定義がありません。pstack の多くのスキルはこの欄で自動起動を止めています。Antigravity では自動起動が止まらない可能性があります。その場合は `disable-slash-command` で `/` メニューからは隠せますが、自動起動は止まりません。

## Subagents

| Cursor | Antigravity |
| --- | --- |
| `Task` | ツール `invoke_subagent` を呼ぶ。新しい並行セッションが専用の役割と初期プロンプトで起動する。 |
| `subagent_type: generalPurpose` | 組み込みの subagent は `research`、`browser`、`image-generator`、`self`。汎用の役割が必要なら、`research` を使うか、下のカスタム subagent を作る。 |
| `poteto-agent`、`comment-sicko` | カスタム subagent として `.agents/agents/<name>.md` に置く。このリポジトリでは未作成。`.claude/agents/` の版は Claude Code 専用。 |
| `readonly: true` | frontmatter の `tools` を読み取り系だけにし、本文に編集禁止と書く。 |
| `environment: "cloud"`、`run_in_background` | 省略する。 |
| `resume` | 新しく起動し、前回の結果を指示に貼る。 |

カスタム subagent の frontmatter は次のとおりです。

- `name`、`description`(必須)
- `tools`(既定 `[]`)。例は `read_file`、`edit_file`、`write_file`、`run_command`、`send_message`。公式は完全な一覧を載せていません。存在しない名前を書くと、subagent が止まることがあるとされています。
- `model`(既定 `inherit`)。指定できるのは `inherit`、`flash`、`pro` の**段階**だけです。モデル名は書けません。
- `subagent: true` で `invoke_subagent` から呼べる。

## Models

| Cursor | Antigravity |
| --- | --- |
| `claude-<family>-<version>-<effort>` | Antigravity は Claude Sonnet 5.5 (thinking) と Claude Opus 5.5 (thinking) を提供している。ただし、このリポジトリの方針は Google モデルなので、Claude 指定は使わない。 |
| `gemini-*` | 会話全体のモデルは `/model` または `agy --model` で選ぶ。CLI の例は `gemini-4-neon-xhigh`、`gemini-helium-xhigh`、`gemini-pro-orchestrator`。`agy models` で一覧が出る。 |
| subagent の `model` | `inherit`、`flash`、`pro` のいずれか。Gemini 系 seat は `inherit` にする。 |
| `auto` or `inherit-parent` | `inherit` |

モデルの役割割り当ては、ユーザーのグローバル設定 `pstack-models` に従います。ここには書きません。SDK の `SubagentConfig.model` は、名前の文字列（例 `gemini-4-hydrogen`）を受け付けます。ただし、これは SDK の Python 設定であり、Markdown の frontmatter とは別物です。

## Cursor-only features

Antigravity には Cursor Automations、Bugbot、Cursor cloud agents、組み込みの PR ツールがありません。該当する手順は、返信に一行 `Antigravity では省略: <手順>. <理由>.` と書いて次へ進みます。PR は `gh pr create` を使います。

## Unverified mappings

次の項目は公式ドキュメントに記載がありません。使うときは、その場で挙動を確かめてから従ってください。

- `AskQuestion`: 対応するツールは未確認。通常のテキストで質問する。
- Todolist: 対応するツールは未確認。進捗は返信内に書く。
- `Grep`、`Glob`: 対応するツールは未確認。`run_command` で `rg` と `find` を使う。
- ユーザー向けのスキル自動起動制御: `disable-model-invocation` の対応は未確認。

## Paths

| Cursor | Antigravity |
| --- | --- |
| `.cursor/skills/` | `.agents/skills/` |
| `.cursor/rules/*.mdc` | `AGENTS.md`(リポジトリ直下) |
| `https://github.com/cursor/plugins/blob/main/pstack/<path>` | `.agents/docs/guide/` など、同梱のローカルコピーを読む。 |

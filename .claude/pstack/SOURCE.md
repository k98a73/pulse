# pstack の取得元

- 元: https://github.com/cursor/plugins の `harness/pstack/claude-code/`(Claude Code 用に生成された公式コピー)
- コミット: 6ddd43568b1b1629fa4a51a7e834324e8fae88eb(2026-12-17)
- バージョン: 0.15.51(`plugin.json`)

## 配置

| 元のパス | このリポジトリ |
| --- | --- |
| `skills/` | `.claude/skills/` |
| `agents/` | `.claude/agents/` |
| `docs/` | `.claude/docs/` |
| `README.md`, `LICENSE`, `.claude-plugin/plugin.json` | `.claude/pstack/` |

プラグインではなくプロジェクトのスキル・エージェントとして読み込まれるため、コマンドに `pstack:` は付きません(例: `/poteto-mode`)。

## 元から変えた点

- `.claude/docs/harness/claude-code.md` の冒頭に、この配置での名前の読み替えを追記
- `.claude/skills/poteto-help/SKILL.md` の README へのリンクを `../../pstack/README.md` に変更
- `.claude/.gitignore` で statechart のテスト用 `*.out` を除外対象から戻した

更新するときは元のディレクトリを取り直して上の表どおりに上書きし、この3点をもう一度当てる。

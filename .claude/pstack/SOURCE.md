# pstack の取得元

- 元: https://github.com/cursor/plugins の `pstack/`(Cursor 版が正。Claude Code 用の生成物 `harness/pstack/claude-code/` は参照のみ)
- コミット: 559923e0c8236ab1ca43d0ccf56a634248053548
- バージョン: 0.15.51(`plugin.json`)

## 配置

| 元のパス | このリポジトリ | 理由 |
| --- | --- | --- |
| `skills/` | `.agents/skills/`(正) + `.claude/skills/` は各スキルへのシンボリックリンク | Antigravity と Claude Code の両方が読む |
| `docs/guide/` | `.agents/docs/guide/`(正) + `.claude/docs/guide` はシンボリックリンク | スキルの相対リンクを両方で解決するため |
| `docs/harness/` | `.agents/docs/harness/`(正) + `.claude/docs/harness` はシンボリックリンク | ハーネスごとの読み替え表 |
| `agents/` | `.claude/agents/` | Claude Code 専用のサブエージェント |
| `README.md`, `LICENSE`, `plugin.json` | `.claude/pstack/` | Claude Code 側の参照用 |

## ローカルで変えた点

- `.agents/docs/harness/claude-code.md` の冒頭に、この配置での名前の読み替えを追記
- `.agents/docs/harness/antigravity.md` を新規作成(Antigravity 用の読み替え表。未検証)
- `.claude/.gitignore` で statechart のテスト用 `*.out` を除外対象から戻した
- `AGENTS.md`(`CLAUDE.md` はこれへのシンボリックリンク)に、ハーネス別の読み替え表への案内を追記

## 更新手順

元の `pstack/` を取り直し、`skills/` と `docs/guide/` を `.agents/` 側へ上書きする。ハーネス用の読み替えは `.agents/docs/harness/` の2ファイルに残す。Claude 専用の `agents/` は `.claude/agents/` に上書きする。

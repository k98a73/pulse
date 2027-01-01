# Third-party notices

このリポジトリには、第三者が作成した以下のファイルを含みます。これらのファイルには、このリポジトリのMIT Licenseではなく、それぞれの元のライセンスが適用されます。

## mattpocock/skills

- 取り込んだもの: `.agents/skills/` の `domain-modeling`, `grill-with-docs`, `grilling`, `pr`, `prototype`, `research`, `to-spec`, `to-tickets`, `wayfinder`(`.claude/skills/` はシンボリックリンク。取り込んだコミットは `skills-lock.json` に記載)
- 元: https://github.com/mattpocock/skills
- ライセンス: MIT License、Copyright (c) 2026 Matt Pocock
- 全文: [third_party/licenses/mattpocock-skills.txt](third_party/licenses/mattpocock-skills.txt)

## cloudflare/security-audit-skill

- 取り込んだもの: `.agents/skills/security-audit`(取り込んだコミットは `skills-lock.json` に記載)
- 元: https://github.com/cloudflare/security-audit-skill
- ライセンス: MIT License、Copyright (c) 2025-2026 Cloudflare, Inc.
- 全文: [third_party/licenses/cloudflare-security-audit-skill.txt](third_party/licenses/cloudflare-security-audit-skill.txt)

## vercel-labs/ui

- 取り込んだもの: `.agents/skills/ui-sdk`(取り込んだコミットは `skills-lock.json` に記載)
- 元: https://github.com/vercel-labs/ui
- ライセンス: Apache License 2.0
- 全文: [third_party/licenses/vercel-labs-ui.txt](third_party/licenses/vercel-labs-ui.txt)
- 取り込み後に手を加えたファイルがあれば、ここにそのファイルと変更内容を書く(Apache License 2.0 第4条(b))

## humanlayer/skills

- 取り込んだもの: `.agents/skills/pr` の Summary 節(mattpocock/skills の `pr` が HumanLayer の `show-me` スキルをほぼそのまま取り込んだもの。経緯は [.agents/skills/pr/CREDITS.md](.agents/skills/pr/CREDITS.md))
- 元: https://github.com/humanlayer/skills
- ライセンス: MIT License、Copyright (c) 2026 HumanLayer
- 全文: [third_party/licenses/humanlayer-skills.txt](third_party/licenses/humanlayer-skills.txt)

## laravel/go

- 取り込んだもの: アプリの雛形から生成したファイル(`main.go`、`bootstrap/`、`routes/` など。雛形から手を加えたものを含む)と、`.agents/skills/` の `auth-and-authorization`, `database-and-models`, `inertia-frontend`, `queues-and-workflows`, `testing-laravel-go-apps`, `upgrading-laravel-go`, `validation-and-input`, `writing-laravel-go-apps`(雛形に含まれるスキル。手を加えたものを含む)
- 元: https://github.com/laravel/go
- ライセンス: MIT License、Copyright (c) Laravel Holdings Inc.
- 全文: [third_party/licenses/laravel-go.txt](third_party/licenses/laravel-go.txt)

## cursor/plugins の pstack

- 取り込んだもの: `.agents/skills/` のうち pstack のスキル、`.agents/docs/`、`.claude/agents/`(詳細は [.claude/pstack/SOURCE.md](.claude/pstack/SOURCE.md))
- 元: https://github.com/cursor/plugins/tree/main/pstack
- ライセンス: MIT License、Copyright (c) 2026 Lauren Tan
- 全文: [.claude/pstack/LICENSE](.claude/pstack/LICENSE)

## facebookresearch/code-proof

- 取り込んだもの: `.agents/skills/code-proof`(詳細は [.claude/code-proof/SOURCE.md](.claude/code-proof/SOURCE.md))
- 元: https://github.com/facebookresearch/code-proof
- ライセンス: Apache License 2.0
- 全文: [.agents/skills/code-proof/LICENSE](.agents/skills/code-proof/LICENSE)

## anthropics/skills

- 取り込んだもの: `.agents/skills/skill-creator`
- 元: https://github.com/anthropics/skills
- ライセンス: Apache License 2.0
- 全文: [.agents/skills/skill-creator/LICENSE.txt](.agents/skills/skill-creator/LICENSE.txt)

# code-proof の取得元

- 元: https://github.com/facebookresearch/code-proof の `skills/code-proof/`
- コミット: a9855841611852b50c570ee90a2f27e60556946c(2026-12-18)
- バージョン: 0.3.0
- 取り込んだ範囲: breeze レーンのみ。関数の手書きモデルを Lean 4 で検証する

## 配置

| 元のパス | このリポジトリ | 理由 |
| --- | --- | --- |
| `skills/code-proof/`(下記を除く) | `.agents/skills/code-proof/`(正) + `.claude/skills/code-proof` はシンボリックリンク | 他のスキルと同じ配置 |
| `LICENSE` | `.agents/skills/code-proof/LICENSE` | 再配布にはライセンス文の同梱が必要 |
| なし(このリポジトリで作成) | `.claude/code-proof/setup.sh`, `env.sh` | Lean の導入と PATH の設定 |

## 取り込んでいないもの

- `semantics/`: flight レーン用の Lean 意味論
- `proofcert/`: cert レーン用の検証器
- `tests/`: 元のリポジトリの開発用テスト

`SKILL.md` には flight と cert の説明も残っているが、ここでは動かない。preflight が出す `semantics not found` の NOTE は、breeze では問題ない。

## ライセンス

Apache License 2.0。ただし元の `LICENSE` は、冒頭に標準の文面にはない次の一文がある。同梱したファイルにもそのまま残している。

> Codebase is not intended for use to train, fine-tune, distill, evaluate, or otherwise develop ML models.

## ローカルで変えた点

元のファイルは変更していない。ルートの `.gitignore` に、ビルド成果物(`.lake/`、`__pycache__/`)と検証結果(`.code-proof/`)の除外を追加した。

`skills-lock.json` には載せていない。一部を除いて取り込んだため、pstack と同じくこのファイルで管理する。

## 使い方

```bash
bash .claude/code-proof/setup.sh        # Lean がなければ入れて、breeze の preflight まで実行する
source .claude/code-proof/env.sh        # lake や breeze_check.py を使うシェルごとに実行する
```

- 必要なもの: Python 3.11 以上、`curl`、`tar`。初回は Lean を約 600MB(zip 版は約 930MB)ダウンロードし、`~/.elan` に置く。シェルの設定ファイルは変更しない
- 並行処理用の意味論(`sc`)も先にビルドするときは、`setup.sh --semantics wp,sc` とする
- Linux x86_64 では、`setup.sh` が GitHub Releases から elan と Lean を取得する。elan の取得先(`release.lean-lang.org`)が、クラウド環境の既定の許可ドメインにないため
- クラウドの Bash は既定で 2 分で打ち切られる。`setup.sh` はタイムアウトを延ばすか、バックグラウンドで実行する
- 検証結果は `.code-proof/breeze/<name>/` に出る。Git の対象外で、クラウドのセッションが終わると失われる。残すレポートは `docs/` などへコピーしてコミットする

## 更新手順

1. 元のリポジトリを取り直し、`skills/code-proof/` を `semantics/`、`proofcert/`、`tests/` を除いて `.agents/skills/code-proof/` に上書きする。元で消えたファイルは削除する。`LICENSE` も上書きする
2. `breeze/lean/lean-toolchain` の版が変わったら、`setup.sh` の `lean_pinned` と `lean_linux_x86_64_*` を更新する。値は `gh api repos/leanprover/lean4/releases/tags/v<版>` の `digest` で確認する
3. elan を上げるときは、`elan_version` と `install_elan` のチェックサム 3 つを同じ方法で更新する
4. `setup.sh` を実行し、`breeze/bin/breeze_check.py` で `breeze/examples/` の例が `PASS` になることを確認する
5. このファイルのコミットとバージョンを書き換える

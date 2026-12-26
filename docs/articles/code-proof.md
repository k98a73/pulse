# code-proof

Lean 4 でコードを検証するスキル code-proof（facebookresearch/code-proof）関連の作業記録。技術記事化のための素材メモ。

## breeze レーンをリポジトリに取り込んだ記録

手元の Mac と Claude Code のクラウド環境の両方で動くように、code-proof をリポジトリに同梱した記録。

### 背景

- クラウドのセッションにはコミット済みのファイルしか渡らないため、ユーザースコープへのインストールでは足りない
- 3 つあるレーンのうち、任意の言語を手書きの Lean モデルで検証する breeze だけを取り込んだ

### 全体の流れ

1. `semantics/`、`proofcert/`、`tests/` を除いてスキルをコピーした（約 1.6MB）
2. elan と Lean を入れる `setup.sh` と、PATH を通す `env.sh` を書いた
3. 同梱の例を `breeze_check.py` で検証し、証明・反証ともに `PASS` になることを確認した

### ハマりポイントと解決(記事の核)

#### 1. elan の標準の取得先がクラウドの許可ドメインにない

症状: elan は Lean を `release.lean-lang.org` 系から取得するが、このドメインは Claude Code のクラウド環境の既定の許可リストに載っていない。
原因: 許可リストに載っているのは GitHub や主要なパッケージレジストリなど。
解決: 同じアーカイブが GitHub Releases にもある。チェックサムを照合して `~/.elan/toolchains/leanprover--lean4---v<版>` に展開すると、elan はインストール済みのツールチェーンとして扱った。

#### 2. zstd がない環境では tar.zst を展開できない

原因: Linux 版の Lean は `.tar.zst` と `.zip` で配布されている。
解決: zstd がなければ `.zip` を使う。Python の `zipfile` は実行権限を復元しないので、展開後に自前で戻す。zip 版はシンボリックリンクが実体のファイルになっているが、展開後の中身は tar 版と一致した。

#### 3. macOS 標準の python3 が古い

症状: Homebrew の新しい Python があっても、PATH の先頭にある `/usr/bin/python3`（3.9）が使われ、3.11 以上を求める breeze が動かない。
解決: `env.sh` が `python3` の版を調べ、古いときだけ Homebrew 側を PATH の先頭に置く。

### 記事化するときの切り口候補

- 大きなツールチェーンが必要なスキルを、クラウドのコーディングエージェントでも動かす方法
- 「証明が通った」の対象は手書きのモデルであり、元のコードそのものではないという breeze の限界

### 掲載時の注意

- Linux (Claude Code のクラウド環境) での実行: 2026-12-26 に、別のクラウドセッションで実行できたことを、ユーザーが報告しています（ユーザーの報告で、このセッションでは再確認していない）。取得・照合・展開は macOS 上で確認した

## 日次集計の保持ルールの証明で詰まった点 (2026-12-26)

対象: `checks/uptime.go` の `RollUpAndPrune`。モデルと結果は [docs/verification/](../verification/README.md) にある。

- **状態の読み方で `omega` が通らない**: `wp_eval` は `σ.gv "x"` を `σ.glob.vars {name := "x"}` に展開する。仮定の書き方が混ざると、`omega` は同じ値を別の原子として扱い、証明が閉じない。`simp only [gv_def, lv_def]` で揃えると通った。
- **ループの不変条件に入口の値を入れる**: `N` と `R` は、ループの中で書かれないが、不変条件に書かないと出口で `C = N - R` の値が結べない。入口の値を `obtain ⟨N0, hN0⟩ : ∃ n, … = n` で固定して、不変条件の引数にすると書けた。
- **`unfold` が必要な場面**: 本体の目標に `inv` が残っていて、`simp only [inv]` が「進展なし」で失敗した。`unfold inv` で展開できた。
- **誤った版は別ファイルに**: `Verify.lean` のフリーズ範囲 (仕様まで) を変えないよう、1 日早く止まる版は `Mutant.lean` に分けた。反例は `not_holds_of_runMain` で示した。

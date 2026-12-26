# pre-commit

git フックの管理ツール pre-commit 関連の作業記録。技術記事化のための素材メモ。

## SHA-256 リポジトリでリモートブランチの削除が失敗する

不要になったリモートブランチを手元から削除しようとすると、pre-push フックがエラーになり削除できなかった記録。

### 背景

- リポジトリのオブジェクト形式は SHA-256(`git rev-parse --show-object-format` が `sha256`)
- pre-commit の pre-push フックで secret 検出を実行している

### 全体の流れ

1. クラウドのセッションから `git push origin --delete <branch>` を実行すると HTTP 403 で拒否された
2. 手元の Mac の GitHub Desktop から削除すると、pre-commit が `CalledProcessError` で失敗した
3. エラーを読むと、存在しないリビジョンとの `git diff` を実行していた

### ハマりポイントと解決(記事の核)

#### 1. ブランチの削除が通常のプッシュとして扱われる

症状: `git diff --name-only ... <リモートのハッシュ>..<64桁の0>` が `fatal: Invalid revision range` で失敗し、`failed to push some refs` になる。
原因: git は pre-push フックに、削除するブランチのローカル側ハッシュを「すべて 0」で渡す。SHA-256 では 64 桁になる。pre-commit の `commands/hook_impl.py` は 40 桁の `0`(`Z40`)と比較して削除を判定するため、一致せずに差分を取りにいく(4.7.0 のソースで確認。手元の版は未確認)。
解決: 削除のときだけ `git push --no-verify origin --delete <branch>` を使う。削除では何も送らないため、secret 検出を飛ばしても影響はない。GitHub の画面から削除すれば、手元のフックは動かない。通常のプッシュには `--no-verify` を付けない。

#### 2. 自作のフックスクリプトにも同じ前提がある

`scripts/betterleaks-pre-push.sh` も 40 桁の `0` で削除と新規ブランチを判定している。今回のエラーは pre-commit の段階で起きるため、このスクリプトまでは届いていない。スクリプトは未修正。

### 記事化するときの切り口候補

- 「SHA-256 リポジトリで壊れる、40 桁のゼロを決め打ちしたフック」
- 「pre-push フックでブランチ削除を判定するときは、桁数に依存せず『すべて 0』で調べる」

### 掲載時の注意

- エラー出力を載せるときは、ユーザー名を含むパスとコミットハッシュをプレースホルダに置き換える

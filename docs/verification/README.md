# 形式検証の記録

確認日: 2026-12-26 (ブランチ `claude/K98-69-daily-uptime-rollup`、確認時の HEAD は `e84a1a2`)

ここには、Pulse の 2 つの部分について形式検証で実際に確認した内容を記録します。どちらも、Go のコードそのものではなく、手書きのモデルを対象にしています。

| 対象 | 手法 | 結果 | 手順 |
| --- | --- | --- | --- |
| モニターの一時停止と再開の並行実行 (`handlers/monitors`, `handlers/pauses`) | TLA+ / TLC 2.19 | 仕様どおりの 2 つの不変条件はエラーなし (32 状態を全探索、深さ 5)。わざと誤った版では `PauseResumeSticks` の反例を確認 | [1 節](#1-モニターの一時停止と再開-tla--tlc) |
| 日次集計の保持ルール (`checks/uptime.go` の `RollUpAndPrune`) | Lean 4 / code-proof の breeze レーン (`wp`) | 保持期間を任意の 0 日以上として `rollup_ok` を証明 (breeze_check PASS)。1 日早く止まる誤った版は反例で refute | [2 節](#2-日次集計の保持ルール-lean-4--code-proof-breeze) |

## 1. モニターの一時停止と再開 (TLA+ / TLC)

### 対象と確認した性質

- 仕様: `.agents/skills/verify-monitor-pause/MonitorPause.tla` と `MonitorPause.cfg`
- 性質:
  - `PausedMeansUnscheduled`: 一時停止中のモニターには次回チェックの予定 (`next_check_at`) がない
  - `PauseResumeSticks`: 確定した一時停止や再開は、新しい一時停止か再開が確定するまで行に残る (並行する編集で元に戻らない)

### 同期の確認

仕様は、`handlers/monitors/monitors.go` と `handlers/pauses/pauses.go` の動きを写したものです。前回の同期コミット `550e89a` から HEAD までで変わったのは次のとおりです。

- `handlers/monitors/monitors.go`: 種別 (`type`) と keyword の保存、チームごとの作成上限 (トランザクション内で件数を数えてから作成)。`Update` は、`is_paused` を書かず、`next_check_at` を現在の `is_paused` による `CASE` で更新します。`Store` は `NextCheckAt = now`、`IsPaused` は既定値の `false` です。
- `models/monitor.go`: 種別の定数と上限の定数を追加。`IsPaused` と `NextCheckAt` のフィールドは変わっていません。
- `handlers/pauses/pauses.go`: 変更なし。

よって、仕様の全 `Apply` (update、pause、resume) と `Begin`/`Commit` の分割は、HEAD のコードと一致することを読んで確認しました。

K98-64 では、`handlers/monitors/monitors.go` の `Index` と `Show` に、進行中の障害を読む処理を足しました。どちらも読み取りだけで、モデルの対象外です。このブランチで TLC を再実行し、両方の性質が成立することを確かめました (97 状態、異なる状態 32 個)。

その後、`Update` を `updateMonitor` にまとめ、1 つのトランザクションでモニターの行をロックして読み直してから更新し、監視先が変わったら進行中の障害を閉じるようにしました。`is_paused` は書かず、`next_check_at` の `CASE` も同じなので、`Apply("update")` は一致します。障害の行はモデルの対象外で、`tests/feature/incidents_test.go` で確かめています。この変更のあとも TLC を実行し、両方の性質が成立しました。

### 実行結果

正しい仕様 (`MonitorPause.cfg`):

```
Model checking completed. No error has been found.
97 states generated, 32 distinct states found, 0 states left on queue.
The depth of the complete state graph search is 5.
```

2026-12-27 に HEAD `f384cfe` で再実行しました。結果は上と同じ (97 生成、32 種類、深さ 5、エラーなし)。同じ日に、更新が `is_paused` を `FALSE` で書く版も確かめ、`PauseResumeSticks` の違反を確認しました (`Apply("update")` を書き換えた一時的な複製で実施)。

感度確認: 更新が `is_paused` を、リクエスト開始時に読んだ古い値で書き戻す版 (`MonitorPauseStaleUpdate.tla`)。

```
Error: Invariant PauseResumeSticks is violated.
```

最短の反例 (5 状態、4 手順) は次の流れです。

1. 更新 (リクエスト 2) が開始し、`is_paused = false` を読む。
2. 一時停止 (リクエスト 1) が開始する。
3. 一時停止が確定する (`is_paused = true`, `next_check_at = NULL`)。
4. 更新が確定する。古い `false` を書き戻し、一時停止が消える。`intendedPaused` は `TRUE` のままなので、不変条件が破れる。

違反で止まるまでの状態数は実行ごとに変わります (TLC は並列で動くため)。確認では、175 生成・85 種類・深さ 7 の実行と、191 生成・82 種類・深さ 8 の実行 (本ディレクトリの複製から再実行したもの) の両方で同じ違反を確認しました。

### 仮定と限界

- `next_check_at` は「値あり」か「NULL」かだけを表す。実際の時刻は扱わない。
- 並行するリクエストは 2 つ。`Destroy`、`Index`、`Show`、フォームの列の更新は扱わない。
- チェックエンジン (スケジューラ側の条件付き更新) は、この仕様の対象外。`tests/feature/checks_test.go` で扱う。
- 生存性 (チェックがいつか実行される) は確認していない。

## 2. 日次集計の保持ルール (Lean 4 / code-proof breeze)

### 対象

`checks/uptime.go` の `RollUpAndPrune`。仕様はコードのコメントから作りました。

- 「前回の集計日から、昨日までの日を集計し、その後に保持期間より古いチェックを削除する」
- 「集計を先に行うので、集計されていないチェックは削除されない」
- 「削除は日単位で切る」

確認した性質: 削除されるチェックの日 `d` (`d < C`) は、集計済みの日 `T` 以下である (`C ≤ T + 1`)。

### モデル (`Verify.lean`)

- 時刻を UTC の日の番号 (整数) にしました。`utcMidnight` は日の番号そのもの、`checked_at < midnight(D)` は `day < D` です。
- 入力: `N` (今日)、`R` (保持期間の日数)、`hasU`/`U` (`uptime_daily` の最新日)、`hasC`/`O` (`checks` の最古の日)。
- 出力: `skip` (何もしなかった)、`from` (集計の開始日)、`T` (最後に集計した日)、`C` (削除の境界の日)。
- 集計ループ `for day := from; !day.After(yesterday)` を `WHILE d ≤ N-1` で表しました。
- 境界 `utcMidnight(now - 90d)` を `C := N - R` で表しました。

仕様 (`spec`): 事前条件は `0 ≤ R` などの入力条件。事後条件は `skip = 1 ∨ C ≤ T + 1`。

証明は、ループの不変条件 `N` と `R` が入口の値のまま、`d ≤ N`、`T + 1 = d` で行いました。出口では `d = N` なので `C = N - R ≤ N = T + 1` です (`R ≥ 0`)。

### 実行結果

```
breeze-check: PASS rollup_ok (wp proof)
```

- `Verify.lean` は `lake env lean` で終了コード 0、警告なし。`sorry` も `native_decide` も使っていません。
- 中身の例 (`decide`) は、入力 `N=10, R=90, hasC=1, O=5` で `(C, T) = (-80, 9)` になることなどを確認しています。
- breeze の結論: **no bug found in the encoding, under assumptions** (モデルの範囲で、仮定のもと)。

### 感度確認 (誤った版)

`Mutant.lean` は、集計ループの終端を 1 日早くした版です (`d < N-1`。`!day.After(yesterday)` の 1 日ずれを模したもの)。仕様は同じです。

```
Mutant.lean: theorem mutant_not_ok : ¬ Holds spec prog   (終了コード 0)
```

反例 (refute の証拠) は、今日が 10 日目、保持期間 0 日、チェックが昨日 (9 日目) に 1 件、の場合です。誤った版は 9 日目を集計せずに、そのチェックを削除します。

保持期間 `R = 90` では、この誤った版も仕様を満たします。削除されるのは 90 日前より古い日で、それらは必ず集計済みだからです。つまり、実際の 90 日の保持期間では、この 1 日のずれは削除の結果に影響しません。

### ネイティブの再現 (`replay.py`)

`replay.py` は、`RollUpAndPrune` の Python への書き直し (`sqlite3` のメモリ上の DB) で、反例と同じ状況を実行します。**Go のコードそのものを実行したものではありません。**

```
correct, R=0: checks_left=0 tallied=['1970-01-10T00:00:00+00:00'] -> NOT REPRODUCED
mutant (loop stops a day early), R=0: checks_left=0 tallied=[] -> REPRODUCED (check on day 9 deleted, day 9 not tallied)
mutant, R=90 (the code's retention): checks_left=1 tallied=[] -> NOT REPRODUCED
```

(終了コード 42 は「誤った版で再現した」を表す)

### 仮定と限界

| 項目 | 扱い |
| --- | --- |
| 時刻を UTC の日に丸める | 正確 (日単位の比較だけを使う) |
| 保持期間 90 日 | モデルでは任意の `R ≥ 0` として証明 (コードは `R = 90`) |
| 古い日は集計済み (`firstDayToTally` のコメント) | **仮定 A**。この仕様では証明していない。 |
| `RollUpDay` の中身 (監視ごとの件数) | 抽象化。集計の範囲だけを扱う |
| 集計中に `checks` へ新しく入るチェック | 扱わない (並行性なし) |
| トランザクションの境界 | 扱わない |
| Go のコードの実行 | 行っていない。`replay.py` は書き直しで、Go のテストは実行していない |

breeze の結論は、このモデルと仮定のもとでのみ成り立ちます。`RollUpAndPrune` の正しさは、この記録からは言えません。

## 3. 再現手順

リポジトリのルートで実行します。`R=$PWD` のように、絶対パスを使ってください。

環境 (確認時): macOS (arm64)、Lean `v4.35.0` (`.agents/skills/code-proof/breeze/lean/lean-toolchain`)、Python 3.15.2 (Homebrew)、Java `temurin-25.0.5.1` (`mise`)、TLC 2.19 (`tla2tools.jar` の rev 5a47802)。

```sh
R=$PWD

# 1 TLC: 正しい仕様 (作業ディレクトリを一時ディレクトリにして states/ を作らない)
JAR=/path/to/tla2tools.jar   # TLA+ 公式の tla2tools.jar
W=$(mktemp -d) && cp .agents/skills/verify-monitor-pause/MonitorPause.tla .agents/skills/verify-monitor-pause/MonitorPause.cfg "$W"/
cd "$W" && mise exec java@temurin-25 -- java -XX:+UseParallelGC -cp "$JAR" tlc2.TLC -workers auto -config MonitorPause.cfg MonitorPause.tla

# 2 TLC: 感度確認 (誤った版。違反が出るのが正しい)
cp "$R"/docs/verification/tla/MonitorPauseStaleUpdate.tla "$R"/docs/verification/tla/MonitorPauseStaleUpdate.cfg "$W"/
cd "$W" && mise exec java@temurin-25 -- java -XX:+UseParallelGC -cp "$JAR" tlc2.TLC -workers auto -config MonitorPauseStaleUpdate.cfg MonitorPauseStaleUpdate.tla
cd "$R"

# 3 Lean: 準備 (初回のみ。Lean が無いとき)
bash .claude/code-proof/setup.sh
source .claude/code-proof/env.sh
cd .agents/skills/code-proof/breeze/lean
lake env lean "$R"/docs/verification/uptime-retention/Verify.lean    # 出力なし、終了コード 0
lake env lean "$R"/docs/verification/uptime-retention/Mutant.lean    # 出力なし、終了コード 0
cd "$R"

# 4 breeze のチェッカー
python3 .agents/skills/code-proof/breeze/bin/breeze_check.py "$R"/docs/verification/uptime-retention/Verify.lean   # PASS rollup_ok (wp proof)

# 5 ネイティブの再現 (Python 標準ライブラリのみ)
python3 -I docs/verification/uptime-retention/replay.py   # 終了コード 42 は誤った版で再現
```

注意:

- 手順 3 の `setup.sh` は、Lean が無いときだけ Lean (約 600MB) を取得します。確認時は取得済みでした。
- TLC の `-workers auto` と `states/` の扱いは、確認時の実行に合わせています。
- 手順 4 の `breeze_check.py` は、ファイルと同じ場所の `LEDGER.md` の `frozen:` の値 (`1dc37794d0fe06ba6175fdbb276c52626cf1e672412d6a2d61005f7706d64c3d`) を、`Verify.lean` の仕様部分のハッシュと比べます。

## 4. ファイル

| ファイル | 内容 |
| --- | --- |
| `tla/MonitorPauseStaleUpdate.tla` / `.cfg` | 感度確認用の誤った仕様 (更新が古い `is_paused` を書き戻す)。正しい仕様との差分は、`Update` の `Commit` のみ |
| `tla/TLC_stale_update_output.txt` | 誤った仕様の TLC の出力 |
| `uptime-retention/Verify.lean` | 集計と保持ルールのモデルと証明 (`rollup_ok`) |
| `uptime-retention/Mutant.lean` | 1 日早く止まる誤った版と、その反例 (`mutant_not_ok`) |
| `uptime-retention/INPUT.md` / `LEDGER.md` | breeze の入力 (元のコードの sha256 を含む) と、近似の一覧、凍結ハッシュ |
| `uptime-retention/replay.py` | 反例の Python による再現 |

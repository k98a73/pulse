# アーキテクチャ

Pulse の内部の構成と、チェックが実行されるまでの流れを説明します。全体像の図は [README](../README.md#システム構成図) にあります。

## 全体の構成

- **Web サーバー**: Go で書いた 1 つのバイナリ。Laravel for Go のルーティング、認証、セッションを使う
- **画面**: Inertia v3 と React 19 (TypeScript、Tailwind CSS 4)。サーバーが画面の名前と props を返し、React が描画する
- **データベース**: 開発は SQLite、本番は PostgreSQL
- **定期処理**: 本番では Cloud Scheduler が HTTP で `/cron/*` を呼ぶ。ローカルでは `schedule:work` が、チェック (10 秒ごと) と日次集計 (毎日 00:05 UTC) を呼ぶ

## ルート

`routes/` に定義しています。`go run . route:list` で一覧を確認できます。

| 種類 | ルート | 役割 |
| --- | --- | --- |
| 公開 | `GET /`、`/login` | ウェルカムページ、ログイン |
| 要ログイン | `/dashboard`、`/teams/{team}` | ダッシュボード、チームの表示 |
| 要ログイン | `/monitors` (CRUD)、`/monitors/{monitor}/pause` | モニターの作成・編集・削除、一時停止と再開 |
| Cron (Bearer) | `POST /cron/check-runs` | 期限が来たモニターを実行する |
| Cron (Bearer) | `POST /cron/uptime-rollups` | 日次集計と古いチェックの削除をする |
| 運用 | `/up` | ヘルスチェック |

`/cron/*` はセッションも CSRF も使わず、`CRON_TOKEN` の Bearer トークンだけで守っています (`middleware/cron.go`)。トークンが空のときは、すべて `401` を返します。

## モニターの種類と制限

`handlers/monitors/monitors.go` と `models/monitor.go` で定めています。

| 項目 | 内容 |
| --- | --- |
| 種類 | `http`、`tcp`、`ssl`。HTTP では期待するステータスコードと、本文に含むキーワードを指定できる。`ssl` は証明書の期限を監視し、30 / 14 / 7 日以内になると警告する。警告は障害にせず、同じしきい値では一度だけ通知する。接続や検証に失敗したチェックも障害にはしないので、画面の状態は `Failing` のままになる。失敗に変わった最初のチェックだけ、チームの Slack 通知先に「SSL Down (接続失敗 / 証明書の期限切れ)」を送る（連続して失敗するあいだは送らない）。失敗のあとに成功に戻った最初のチェックでは「SSL 回復: 監視名」を 1 回送る
| 対象 | 公開アドレスだけ受け付ける。`localhost`、プライベート IP、ユーザー情報付きの URL は拒否する |
| 間隔 | 30 秒から 86,400 秒 |
| タイムアウト | 1 秒から、間隔と 60 秒のうち小さいほど |
| 上限 | チームあたり 50 件 |

## チェックの流れ

`checks/checks.go` の `RunDueChecks` が、次の順に処理します。

1. 一時停止中でなく、`next_check_at` が現在時刻 (1 秒の余裕付き) 以前のモニターを、期限の早い順に取り出す
2. 最大 10 件を並列に処理する。開始から 150 秒を過ぎたら、新しいモニターは開始せず、次回の実行に回す
3. 1 件ごとに、`next_check_at` を条件付きで更新して「claim」する。更新できなかったモニターは、別の実行がすでに処理しているので飛ばす
4. HTTP なら公開アドレスにだけ接続し、ステータスコードとキーワードを確認する。応答本文は 1 MiB までしか読まない。TCP なら指定のホストとポートに接続する。SSL なら同じ先に TLS 接続し、証明書の期限を読む (チェーンとホスト名も検証し、期限切れの証明書は失敗になる)
5. 結果を `checks` テーブルに 1 行保存する

`claim` によって、2 つの `/cron/check-runs` が同時に呼ばれても、同じ期限のチェックは 1 回だけ保存されます。

`claim` は実際の確認 (プローブ) の前に行うため、結果の保存 (`INSERT`) に失敗すると、その期限のチェック結果は残りません。次の期限は予定どおり進みます。二重保存を防ぐことを優先し、DB エラー時に 1 回分を失う方を選んでいます。

## 障害 (incident) の検知

`checks/incidents.go` の `trackIncident` が、チェック結果の保存と同じトランザクションで判定します。

- 連続 2 回失敗したら、`incidents` に障害を 1 件作り、`MonitorDown` イベントを発火する。障害の開始時刻は、連続の最初の失敗の時刻
- 単発の失敗では障害を作らない。成功と失敗が交互に来る場合 (flap) も作らない
- 障害が開いている間の失敗は、新しい障害を作らず、イベントも発火しない
- 障害が開いている間に成功したら、障害の `resolved_at` を埋め、`MonitorRecovered` イベントを発火する

チェック結果の保存の前にモニターの行を `FOR UPDATE` でロックするので、同じモニターの判定が並行して走ることはありません。判定に失敗すると、そのチェック結果もロールバックされて残りません。イベントはトランザクションのコミット後に届きます。

連続とみなすのは、間隔の 2 倍 (ただし 1 分未満にはしない) 以内に続き、同じ監視先で行われた失敗だけです。一時停止のあとの失敗や、監視先を変える前の失敗は、連続とみなしません。チェック結果には、確認したときの監視先を `checks.target` に保存しています。`listeners/incidents.go` が、`MonitorDown` と `MonitorRecovered` をモニター ID と障害 ID とともにログに出します。`listeners/notifications.go` は、同じ `MonitorDown` / `MonitorRecovered` を受けて、チームの Slack 通知先ごとに `jobs.SendSlackNotification` をキューに積みます。ジョブが Webhook へ POST し、失敗したらキューが再試行します。障害は 1 回しか開かず閉じないので、同じ障害で通知が繰り返されることはありません。

監視先を変えると、進行中の障害は、変更した時刻で閉じます (`checks.CloseIncident`)。新しい監視先が復旧したわけではないので、`MonitorRecovered` は発火しません。新しい監視先が連続 2 回失敗すると、新しい障害ができます。一時停止では障害を閉じず、再開後のチェックに引き継ぎます。

一覧と詳細の画面は、次の順で状態を決めます (`resources/js/lib/monitor-status.ts`)。

1. 一時停止中なら「Paused」
2. `resolved_at` が空の障害があれば「Down」
3. 今の監視先のチェック結果がなければ「Not checked yet」
4. 最後のチェックが成功なら「Up」、失敗なら「Failing」

一覧は、各モニターの最後のチェックを 1 回のクエリーで読みます (`checks.LatestChecks`)。モニターごとに `(monitor_id, checked_at)` の索引を 1 件だけ引くので、保持しているチェックの件数が増えても読む量はほぼ変わりません。

## 日次集計と保持期間

`checks/uptime.go` の `RollUpAndPrune` が、日次の処理をします。

- 最後に集計した日 (その日も含めて再集計する) から、昨日までの各日について、モニターごとの成功数と総数を数える
- 結果は `uptime_daily` に `upsert` で書く。値は加算せず、再計算した値で上書きするので、同じ日を何度集計しても件数は増えない
- 集計が終わったあとで、90 日より古い `checks` を削除する。集計されていない日のチェックは削除しない

ローカルでは `schedule:work` が毎日 00:05 UTC に呼び、本番では Cloud Scheduler が `/cron/uptime-rollups` から呼びます。

## 公開アドレスの制限

チェック先に内部ネットワークへ接続させないために、2 段階で確かめています。

1. **入力時**: `rules/public_url.go` が、ホスト名と IP アドレスが公開アドレスかを確かめる
2. **接続時**: `checks/transport.go` の `dialPublic` が、名前解決の結果を見て、公開アドレスにだけ接続する

入力時だけの判定では、名前解決で内部 IP を指す場合を防げません。そのため接続時にも確かめています。

## データモデル

`database/migrations/` の 12 本のマイグレーションで作ります。アプリのモデルは次の 5 つです。

| テーブル | 主な列 | 役割 |
| --- | --- | --- |
| `teams` | `name`、`slug` | テナント。ユーザーは 1 つのチームに属する |
| `users` | `team_id`、`email`、`password` | ログインユーザー。サインアップはなく、CLI で作る |
| `monitors` | `team_id`、`type`、`target`、`interval_seconds`、`timeout_seconds`、`expected_status`、`keyword`、`is_paused`、`next_check_at`、`ssl_expires_at`、`ssl_warned_within_days` | 監視対象。`ssl_expires_at` は直近の成功した `ssl` チェックで読んだ証明書の期限、`ssl_warned_within_days` は通知済みの最も狭いしきい値（0 は未通知）
| `checks` | `monitor_id`、`checked_at`、`ok`、`status_code`、`latency_ms`、`error`、`target`、`monitor_type` | チェックの 1 回の結果。`checked_at` に索引がある |
| `uptime_daily` | `monitor_id`、`date`、`ok_count`、`total_count` | 日ごとの集計。`(monitor_id, date)` が一意 |
| `incidents` | `monitor_id`、`started_at`、`resolved_at` | 障害。`resolved_at` が空の行が進行中の障害。`(monitor_id, resolved_at)` に索引がある |
| `notification_channels` | `team_id`、`type`、`target` | 通知先。`type` は `slack` のみで、`target` は Slack Incoming Webhook URL。URL は画面に表示しない |

フレームワークの `cache`、`jobs` テーブルも使っています。

## リアルタイム更新

チェックの結果と、それに伴う障害の開始・解決を保存した後に `MonitorChecked` イベントを送ります（トランザクションのコミット後）。イベントはチームの private チャネル `teams.<team_id>` に届き、ダッシュボードのモニター一覧と詳細は Inertia のライブプロップで再読み込みします。チャネルの認可は `routes/channels.go` で行い、そのチームのメンバーだけが購読できます。`BROADCAST_CONNECTION` が `log` か `discard` のときは、画面の再読み込みが起きないだけで、チェックや画面の表示は通常どおり動きます。本番では `PUSHER_APP_KEY` を設定したときだけ、放送を Pusher の HTTP API に送ります。ブラウザは Pusher の WebSocket で受け取ります。

放送が失敗しても、チェック結果と障害は保存済みなので、巡回は止めません。巡回を失敗にすると、同じ巡回で後に続くモニターのチェックと heartbeat が飛ぶためです。放送に失敗した巡回は、終わりに `laravel.Report` で Error を 1 件だけ報告し、ERROR ログとエラー追跡（Sentry）に出ます。Error には失敗件数、失敗したモニター ID（昇順。20 件を超える分は「ほか N 件」）、最初のエラーを含みます。失敗がなければ Error は出ません。件数に含むのは、時間予算内に開始したモニターの分だけです。障害のリスナーが失敗したときも、チェックと障害は残ります。`db.Transaction` が `AfterCommitError` として報告し、戻り値には含まれません。放送は同期で 1 回だけ送り、再試行はしません。通知を送るリスナー（K98-65）は、キューのジョブとして再試行付きで送ります。本番では、Cloud Scheduler が毎分 `/cron/queue-work` を呼んで処理します。放送（`MonitorChecked`）は `BroadcastNow` でキューを通さず送るため、Pusher を設定した本番でも、ダッシュボードの更新は遅れません。放送先（Reverb / Pusher）への 1 回の送信は 2 秒で打ち切ります（`bootstrap/app.go` の `reverbPublishTimeout`。フレームワークの既定は 10 秒）。1 回の放送は 1 件の HTTP 要求で、その要求の上限が 2 秒です。放送先が無応答のとき、100 件のモニターを 1 回巡回する時間は、見積もりで約 20 秒です（式は「100 件 ÷ 並列 10 × 2 秒」。前提は、モニター 100 件、放送先に無応答の Reverb 役のサーバー、DB は SQLite、並列数 10。実測の記録はなく、リポジトリのテストでは再現しません）。テスト（`tests/feature/monitor_broadcast_test.go`）は 1 件のモニターで、放送先が無応答でも巡回が 3 秒未満で終わることを確かめます。

## 実装していないもの

次の機能は、コードにまだありません。

- 公開ステータスページ (`/status/<team>`)。ルートがなく、`/status/...` は `404` を返す
- メールへの障害の通知。Slack への通知は実装済み
- 日次集計の画面表示。`uptime_daily` にはデータが入るが、読み出す画面はない

計画は [プロダクト概要](agents/product.md) に書いています。

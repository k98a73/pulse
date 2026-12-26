# デプロイと運用

本番環境の構成と、CI/CD の流れを説明します。手順の詳細 (gcloud コマンドなど) は [運用資料](agents/operations.md) にあります。

> 注: 日次集計、Cloud Scheduler による定期処理 (`/cron/*`)、PostgreSQL 向けの CI ジョブは、ブランチ `claude/K98-69-daily-uptime-rollup` の変更です。main にはまだマージしていないので、本番にはまだ反映されていません。下の表で、現在の main とマージ後の構成を分けて書いています。

## 本番の構成

| 項目 | 現在の main (デプロイ済み) | このブランチをマージした後 |
| --- | --- | --- |
| 実行環境 | Cloud Run のサービス 1 つ。`min-instances=1`、`max-instances=1`、`--no-cpu-throttling` | `min-instances=0`、`max-instances=1`、CPU のスロットリング有効。リクエストがないときは 0 台まで縮む |
| キュー | `QUEUE_CONNECTION=database`。コンテナ内の `queue:work` が処理する | `QUEUE_CONNECTION=sync`。キューの worker は持たない |
| 定期処理 | コンテナ内の `schedule:work` が、10 秒ごとにチェックを実行する | Cloud Scheduler が `/cron/*` を HTTP で呼ぶ |

共通の構成は次のとおりです。

- **データベース**: PostgreSQL (本番は Supabase)
- **起動処理**: コンテナの `docker-entrypoint.sh` が、先に `migrate --force` を実行してから `serve` を起動する
- **秘密の値**: `APP_KEY`、`DATABASE_URL`、CA 証明書は Secret Manager から読む

マージ後はキューの worker がないので、`QUEUE_CONNECTION=sync` にします。今のアプリはキューに積む処理を持たないので、問題は起きません。キューの処理を追加するときは、worker か別の方式を決めてから追加します。

## CI/CD

`.github/workflows/ci.yml` で定義しています。

| ジョブ | 対象 | 内容 |
| --- | --- | --- |
| `changes` | すべて | コードに影響する変更があるかを判定する。`docs/` や `*.md` だけの変更なら、後続を省く |
| `secrets` | PR | Betterleaks で秘密の混入を検査する |
| `go` | PR と main | `gofmt`、`go vet`、`go test ./...` (SQLite) |
| `go-postgres` | PR と main | PostgreSQL 17 に対して、日次集計・チェック・cron のテストを実行する (このブランチで追加。main にはまだない) |
| `frontend` | PR と main | 型検査、`npm run check`、ビルド |
| `build` | main への push | バイナリとアセットを作り、Docker イメージを Artifact Registry に push する |
| `deploy` | main への push | Cloud Run にデプロイし、`/up` が `200` を返すか確かめる |

認証は Workload Identity Federation を使います。サービスアカウントの鍵は GitHub に置いていません。

## 定期処理

このブランチをマージした後、本番では Cloud Scheduler が次の 2 つを呼びます。どちらも `Authorization: Bearer` でトークンを送ります。

| ルート | 頻度 (UTC) | 役割 |
| --- | --- | --- |
| `POST /cron/check-runs` | 毎分 | 期限が来たモニターを実行する。成功したら Healthchecks に ping する |
| `POST /cron/uptime-rollups` | 毎日 00:05 | 前日までの日次集計と、90 日より古いチェックの削除 |

次の値は、コードとルートの設定を合わせたものです。

- 1 回の実行で、開始から 150 秒を過ぎたモニターは新しく開始しない
- ルートのタイムアウトは 240 秒、Cloud Run のリクエストタイムアウトは 300 秒

Cloud Scheduler は 1 分より短い間隔で呼べません。そのため、間隔が 30 秒から 59 秒のモニターは、実際には 60 秒ごとにチェックされます。

## 監視

- **外部からの死活監視**: Cloud Monitoring のアップタイムチェックが `/up` を 60 秒ごとに確かめる。複数地域で失敗が続くと通知する
- **Cloud Run のアラート**: 5xx の急増と、メモリ使用率の高止まりを検知する
- **エラー追跡**: `SENTRY_DSN` を設定すると、エラーログとエラーを Sentry に送る
- **定期処理の生存確認**: チェックが成功したときに Healthchecks に ping する。ping が途絶えると、失敗が見える

詳しい設定と、本番の通知先は [運用資料](agents/operations.md) を参照してください。

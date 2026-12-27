# デプロイと運用

本番環境の構成と、CI/CD の流れを説明します。手順の詳細 (gcloud コマンドなど) は [運用資料](agents/operations.md) にあります。

## 本番の構成

| 項目 | 内容 |
| --- | --- |
| 実行環境 | Cloud Run のサービス 1 つ。`min-instances=0`、`max-instances=1`、CPU のスロットリング有効。リクエストがないときは 0 台まで縮む |
| キュー | `QUEUE_CONNECTION=database`。同じコンテナで `queue:work` を常駐させる（`QUEUE_WORKER_ENABLED`） |
| 定期処理 | Cloud Scheduler が `/cron/*` を HTTP で呼ぶ |

共通の構成は次のとおりです。

- **データベース**: PostgreSQL (本番は Supabase)
- **起動処理**: コンテナの `docker-entrypoint.sh` が、先に `migrate --force` を実行してから `serve` を起動する
- **秘密の値**: `APP_KEY`、`DATABASE_URL`、CA 証明書は Secret Manager から読む

キューは `database` に積み、`docker-entrypoint.sh` が `serve` と並べて `queue:work` を起動します。worker が処理を続けるため、Cloud Run は `--min-instances=1 --no-cpu-throttling` で動かします（CPU を常時使えるようにするため、費用が増えます）。`max-instances=1` なので worker は 1 つだけ動きます。通知の送信は、失敗時に再試行されます（`SendSlackNotification` の `JobOptions`）。放送ジョブも同じキューを通ります。本番の放送は `log` のままです。

停止時、Cloud Run が worker に SIGTERM を渡すかは、この構成では確認していません。`QUEUE_WORKER_ENABLED=false` にすると worker は起動しません。

## CI/CD

`.github/workflows/ci.yml` で定義しています。

| ジョブ | 対象 | 内容 |
| --- | --- | --- |
| `changes` | すべて | コードに影響する変更があるかを判定する。`docs/` や `*.md` だけの変更なら、後続を省く |
| `secrets` | PR | Betterleaks で秘密の混入を検査する |
| `go` | PR と main | `gofmt`、`go vet`、`go test ./...` (SQLite) |
| `go-postgres` | PR と main | PostgreSQL 17 に対して、日次集計・チェック・障害・cron のテストを実行する |
| `frontend` | PR と main | 型検査、`npm run check`、ビルド |
| `build` | main への push | バイナリとアセットを作り、Docker イメージを Artifact Registry に push する |
| `deploy` | main への push | Cloud Run にデプロイし、`/up` が `200` を返すか確かめる |

認証は Workload Identity Federation を使います。サービスアカウントの鍵は GitHub に置いていません。

## 定期処理

本番では Cloud Scheduler が次の 2 つを呼びます。どちらも `Authorization: Bearer` でトークンを送ります。ジョブの作成と有効化の手順は [運用資料](agents/operations.md) の「Scheduled work」にあります。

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

# 環境変数

`.env` で設定する値の一覧です。ひな形は `.env.example` にあります。秘密の値はこの文書に書きません。

## アプリケーションが直接読む変数

| 変数 | 必須 | 既定値 (`.env.example`) | 役割 |
| --- | --- | --- | --- |
| `APP_KEY` | 必須 | 空 | 暗号化とセッションに使う鍵。`go run . key:generate` で生成する |
| `APP_ENV` | 必須 | `local` | `local` か `production`。`production` では、対話できないコマンド (`migrate` など) が「The application is in production.」で止まる |
| `APP_DEBUG` | 必須 | `true` | エラー画面に詳細を出すかどうか。本番では `false` にする |
| `APP_URL` | 必須 | `http://localhost:8000` | アプリの公開 URL |
| `DATABASE_URL` | 必須 | `sqlite:storage/database.sqlite` | データベース接続先。SQLite と PostgreSQL に対応する |
| `CRON_TOKEN` | 任意 | 空 | `/cron/*` を呼ぶための Bearer トークン。空のときはすべて `401` になる |
| `HEALTHCHECKS_SCHEDULER_PING_URL` | 任意 | 空 | 定期チェックが成功したときに ping する Healthchecks の URL。空なら ping しない |
| `HEALTHCHECKS_QUEUE_PING_URL` | 任意 | 空 | キューの生存確認に ping する URL。空なら ping しない |
| `SENTRY_DSN` | 任意 | 空 | エラーを Sentry に送る。空なら送らない |

`CRON_TOKEN` は、本番では Secret Manager などで管理します。空のままだと、外部から `/cron/*` を叩く経路が閉じた状態になります。

## 実行環境で使う変数 (任意)

`.env.example` には、次の変数もあります。

- `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`、`OTEL_EXPORTER_OTLP_TRACES_HEADERS`、`OTEL_TRACES_SAMPLER`、`OTEL_TRACES_SAMPLER_ARG`: トレースの送信設定。例はコメントアウトされている。送信先の設定は本番の運用資料に従う
- `LOG_CHANNEL`、`LOG_LEVEL`、`LOG_FORMAT`: ログの出力先、レベル、形式。コンテナでは `stderr` と `json` を使う (Dockerfile の設定)

## フレームワークの設定

次の変数は、Laravel for Go が読む設定です。このアプリのコードは直接参照していません。値は `.env.example` の初期値のままで動きます。

- データベース関連: `DB_READ_HOSTS`、`DB_STICKY`
- セッション: `SESSION_DRIVER`、`SESSION_CONNECTION`、`SESSION_TABLE`、`SESSION_LIFETIME`、`SESSION_ENCRYPT`
- キャッシュ: `CACHE_STORE`、`DB_CACHE_*`
- キュー: `QUEUE_CONNECTION`、`DB_QUEUE_*`、`REDIS_QUEUE_*`、`SQS_*`
- Redis: `REDIS_URL`、`REDIS_DB`、`REDIS_CACHE_DB`
- 放送 (WebSocket): `BROADCAST_CONNECTION`、`REVERB_*`、`VITE_REVERB_*`、`VITE_PUSHER_APP_KEY`、`VITE_PUSHER_APP_CLUSTER`
- Inertia: `INERTIA_SSR`
- パスワードのハッシュ: `BCRYPT_ROUNDS`
- メール: `MAIL_MAILER`、`MAIL_FROM_*`、`RESEND_API_KEY`
- ファイル: `FILESYSTEM_DISK`、`AWS_*`
- SMS と Slack: `SMS_*`、`TELNYX_*`、`SLACK_*`

放送は、チェック結果ごとに `MonitorChecked` を送るときに使います。ローカルでは Reverb に送ります。本番では Pusher の HTTP API に送り、ブラウザは Pusher の WebSocket で受け取ります。`BROADCAST_CONNECTION=log` のときは購読を拒否するだけで、チェックは動きます。メール、SMS、Redis は、この時点ではアプリの機能として使っていません。Slack は、通知先の Incoming Webhook URL をアプリで登録して使います（環境変数は使いません）。[プロダクトの計画](agents/product.md) に含まれる予定です。

本番の Pusher は、GitHub の `production` 環境の変数 `PUSHER_APP_ID`、`PUSHER_APP_KEY`、`PUSHER_APP_CLUSTER` で設定します。`PUSHER_APP_KEY` を空のままにすると、本番の放送は無効のままです。`PUSHER_APP_KEY` を設定すると、deploy ジョブは `REVERB_HOST=api-<cluster>.pusher.com`、`REVERB_PORT=443`、`REVERB_SCHEME=https` などを Cloud Run に設定し、秘密の値 `REVERB_APP_SECRET` を Secret Manager の `pulse-pusher-app-secret` から読みます。フロントには `VITE_PUSHER_APP_KEY` と `VITE_PUSHER_APP_CLUSTER` をビルド時に渡します（値を変えたら再ビルドが必要です）。手順は [運用資料](agents/operations.md) の「Pusher live updates」を参照してください。

## 本番で変える値

本番の設定は CI の deploy ジョブで決まります。主な値は次のとおりです。詳しくは [デプロイと運用](deployment.md) を参照してください。

- `APP_ENV=production`、`APP_DEBUG=false`
- `QUEUE_CONNECTION=database`: キューは DB に積み、Cloud Scheduler が毎分 `/cron/queue-work` を呼んで処理する（K98-65 で追加）。放送（`MonitorChecked`）はキューを通さず送るので、リアルタイム更新は遅れない
- `REVERB_ENABLED=false`: コンテナ内で Reverb は起動しない
- `BROADCAST_CONNECTION`: `PUSHER_APP_KEY` があれば `reverb`（Pusher に送る）、なければ `log`（放送は無効で、チェックごとに log へ 1 行出ます）
- `SESSION_DRIVER=database`、`CACHE_STORE=database`、`DB_MAX_CONNECTIONS=3`
- `APP_KEY`、`DATABASE_URL`、CA 証明書は Secret Manager から読む

# Pulse

Laravel for Go と Inertia + React で作った、稼働監視サービスです。HTTP・TCP・SSL の監視対象を定期的に確かめ、チームごとに管理します。

<!-- 作者の動機 (なぜ作ったか) は、本人の確認後に追記する -->

## 概要

Pulse は、外部の Web サイトや TCP ポートの応答、SSL 証明書の期限を定期的に確かめるサービスです。

- 監視対象 (HTTP、TCP、SSL) を登録すると、設定した間隔でチェックします
- チェックの結果は 1 件ずつ保存し、日ごとの成功数と総数も集計します
- 監視対象はチーム単位で管理します。ユーザーは 1 つのチームに属し、サインアップはありません

公開ステータスページとメールの通知は、まだ実装していません。Slack の Incoming Webhook には、障害の開始と解決をそれぞれ 1 回通知します（設定は「通知」画面）。放送を設定したとき（ローカルは Reverb、本番は Pusher）は、ダッシュボードがチェック結果ごとに、障害の開始と解決も含めてリアルタイムで更新されます。本番では、Pusher の設定が入るまで無効です。[今後の予定](#今後の予定) を参照してください。

## デモ

公開デモはありません。アカウントは招待制です。モニター一覧の画面の例を示します。監視対象ごとに、最新のチェック結果が Up か Down で表示されます (画面の文言は英語です)。

![モニター一覧画面。2 件の監視対象に、それぞれ Down と Up が表示されている](docs/images/K98-66/monitors-before.png)

## 主な機能

実装済みの機能です。

- **ログイン**: CLI で作ったユーザーがログインする
- **モニターの管理**: 作成、一覧、詳細、編集、削除、一時停止と再開
- **HTTP チェック**: 期待するステータスコードと、本文に含むキーワードを確かめる
- **TCP チェック**: 指定したホストとポートに接続できるかを確かめる
- **SSL チェック**: 指定したホストとポートで TLS 接続し、証明書の期限が 30 / 14 / 7 日以内になったら警告する。警告は障害として扱わず、同じしきい値では一度だけ通知する
- **定期実行**: 期限が来たモニターを、並列に最大 10 件ずつ実行する
- **障害の検知**: 連続 2 回失敗したら障害を開き、成功したら解決する。一覧と詳細に Up/Down を表示する
- **日次集計**: 日ごとの成功数と総数を保存し、90 日より古いチェックを削除する
- **公開アドレスの制限**: 内部ネットワークのアドレスは監視対象にできず、接続時にも確かめる

制限値は次のとおりです。間隔は 30 秒から 1 日、タイムアウトは最大 60 秒、チームあたりのモニターは 50 件までです。詳しくは [アーキテクチャ](docs/architecture.md) を参照してください。

## 使用技術と選定理由

| 分類 | 技術 | 選んだ理由 |
| --- | --- | --- |
| バックエンド | Go 1.27、Laravel for Go v0.4.0 (0.x ベータ) | ルーティング、認証、マイグレーション、テストの仕組みが一通りそろっている。単一のバイナリにまとまる |
| 画面 | Inertia v3、React 19、TypeScript | サーバーのルートから画面を返すので、別の API を作らずに済む |
| スタイル | Tailwind CSS 4、shadcn/ui 形式のコンポーネント | UI の部品を手元のコードとして持てる |
| データベース | SQLite (開発)、PostgreSQL (本番) | 開発はデータベースサーバーなしで動く。本番は PostgreSQL で動かす。どちらも同じマイグレーションで動く |
| 実行環境 | Cloud Run | リクエストがないときは 0 台まで縮められるので、常駐の費用がかからない  |
| 定期実行 | Cloud Scheduler | 常駐の worker を持たず、HTTP で定期処理を呼べる |
| CI/CD | GitHub Actions (Workload Identity Federation) | 鍵をリポジトリに置かずに、Artifact Registry へ push し Cloud Run にデプロイできる |
| 監視 | Sentry、Healthchecks、Cloud Monitoring | エラーの追跡と、定期処理が止まったことの検知 |
| 形式検証 | TLA+ (TLC)、Lean 4 (code-proof の breeze レーン) | 一時停止と再開の並行実行を TLC で全探索し、日次集計の保持ルールを Lean で証明した。どちらも手書きのモデルの検証で、Go のコードそのものではない。詳細は [docs/verification/](docs/verification/README.md) |

## システム構成図

![Pulse system architecture](docs/architecture/pulse-system.drawio.svg)

SVG には draw.io のソースが埋め込まれているので、[app.diagrams.net](https://app.diagrams.net/) で開いて編集できます (File > Open)。編集用のソースは [`docs/architecture/pulse-system.drawio`](docs/architecture/pulse-system.drawio) です。
## 設計の工夫と苦労した点

- **定期実行を HTTP にした**: 常駐の worker をやめて、Cloud Scheduler が `/cron/*` を呼ぶ構成にしました。認証は Bearer トークンで行い、トークンが空のときは拒否します。1 回の実行は 150 秒で新しいモニターの開始をやめ、残りは次回に回します ([docs/articles/laravel-go.md](docs/articles/laravel-go.md))
- **二重のチェックを防ぐ**: チェックの前に `next_check_at` を条件付きで更新し、更新できたものだけを実行します。2 つの実行が重なっても、同じ期限のチェックは 1 回だけ保存されます
- **内部ネットワークへの接続を防ぐ**: 入力時の判定だけでは、名前解決の結果が内部 IP を指す場合を防げません。接続時にも公開アドレスかを確かめています ([docs/articles/laravel-go.md](docs/articles/laravel-go.md))
- **集計を再計算する**: 日次集計は加算せず、再計算した値で上書きします。何度実行しても件数が増えません。90 日より古いチェックは、集計が終わったあとに削除します
- **PostgreSQL の索引作成で詰まった**: `Online()` で索引を作ると、migration が永久に待ちました。通常の作成に戻し、大きくなったら作り方を見直す方針にしました ([docs/articles/laravel-go.md](docs/articles/laravel-go.md))
- **Cloud Run で詰まった**: Supabase の transaction pooler では prepared statement が使えず、CA 証明書は OS の証明書では検証できませんでした。どちらも記録しています ([docs/articles/laravel-go.md](docs/articles/laravel-go.md))

## 形式検証

形式検証の結果を [docs/verification/](docs/verification/README.md) にまとめています。どちらも、Pulse の Go コードそのものではなく、手書きのモデルを対象にしています。

- **モニターの一時停止と再開 (TLA+ / TLC)**: 2 つのリクエストの並行実行を、モデルで全探索しました。一時停止中のモニターには次回チェックの予定がないこと、確定した一時停止や再開が並行する編集で元に戻らないことを確認しました。エラーは見つかりませんでした (32 状態)。わざと誤った版では、一時停止が編集で元に戻る反例が見つかりました。
- **日次集計の保持ルール (Lean 4、code-proof の breeze レーン)**: `checks/uptime.go` の `RollUpAndPrune` の削除ルールを Lean で書き、集計されていない日のチェックは削除されないことを証明しました (保持期間は 0 日以上の任意の値)。仮定は、古い日はすでに集計されていることと、集計中に新しいチェックが入らないことです。集計を 1 日早く止める誤った版では、保持期間 0 日の場合に反例が見つかりました。実際の 90 日の保持期間では、この誤った版でも削除の結果は変わりません。

限界は次のとおりです。

- どちらのモデルも、Go のコードを人が読んで写したものです。コードを変えたときは、モデルも合わせて直す必要があります。
- モデルと実装がずれていれば、証明や検査は実装について何も保証しません。

code-proof は、手元の Mac のほか、Claude Code のクラウド環境でも実行できます。

## セットアップ

clone してローカルで起動するまでの手順は、[セットアップ手順](docs/setup.md) にまとめています。

## テスト

```sh
DATABASE_URL=sqlite:storage/database.sqlite go test ./...
```

テストは `tests/feature/` にあり、HTTP のテストが中心です。CI では、日次集計、チェック、cron のテストを PostgreSQL 17 に対しても実行します。フロントエンドは `npm run types:check` と `npm run check` で検査します。

## ディレクトリ構成

| ディレクトリ | 役割 |
| --- | --- |
| `bootstrap/` | アプリの設定。ルート、ミドルウェア、DB、コマンドなどを登録する |
| `routes/` | Web、API、Cron のルート定義 |
| `handlers/` | リソースごとのリクエスト処理 |
| `checks/` | チェックの実行と日次集計 |
| `models/` | データベースのモデル |
| `database/` | マイグレーション、シーダー、ファクトリー |
| `commands/` | CLI コマンドと、定期実行の登録 |
| `jobs/`、`listeners/`、`events/` | キューのジョブ、イベントとリスナー |
| `services/`、`middleware/`、`rules/`、`actions/` | 設定の読み込み、ミドルウェア、検証ルール、共通の処理 |
| `resources/js/` | React の画面とコンポーネント |
| `tests/` | テスト |
| `docs/` | ドキュメント、図、記録 |

## ドキュメント

- [セットアップ手順](docs/setup.md): clone から起動、テストまで
- [アーキテクチャ](docs/architecture.md): チェックの流れ、データモデル、実装していない機能
- [環境変数](docs/environment.md): `.env` の設定項目
- [デプロイと運用](docs/deployment.md): 本番の構成、CI/CD、定期処理
- [開発記録](docs/articles/laravel-go.md): Laravel for Go で詰まったことと、わかったこと

## ライセンス

[MIT License](LICENSE)

外部から取り込んだスキルなどには、それぞれの元のライセンスが適用されます。一覧は [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) にあります。

## 今後の予定

[プロダクト概要](docs/agents/product.md) の計画に沿っています。

- 公開ステータスページ (`/status/<team>`)。稼働率と障害の履歴を表示する
- メールへの障害の通知
- 日次集計の画面表示

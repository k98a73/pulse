# セットアップ手順

リポジトリを clone して、ローカルでログイン・監視・テストまで動かすための手順です。
ここで書いたコマンドは、`git archive` で取り出した作業コピーで実際に実行して確かめました。

## 前提ツール

| ツール | バージョン | 備考 |
| --- | --- | --- |
| Go | 1.27 以上 | `go.mod` の `go 1.27` に合わせる。確認: `go version` |
| Node.js | `^22.18.0 \|\| ^24.11.0 \|\| >=26.0.0` | `package.json` の `engines`。確認: `node -v` |
| npm | Node.js に付属するもので可 | 依存のインストールに使う |
| Git | 任意の新しいもの | clone に使う |

データベースは SQLite を使うので、別途サーバーを用意する必要はありません。Go の SQLite ドライバは CGO を使わない実装です。

任意で `laravel` CLI も使えます。この手順ではすべて `go run .` で書いているので、CLI は必須ではありません。

## 1. clone と依存のインストール

```sh
git clone https://github.com/k98a73/pulse.git
cd pulse
npm ci
```

## 2. 実行時に使うディレクトリを作る

`storage/` は Git 管理の対象外です。clone 直後には存在しないので、先に作ります。

```sh
mkdir -p storage/framework/sessions storage/logs
```

これを省くと、`migrate` が `unable to open database file` で止まります。

## 3. `.env` を作り、アプリケーションキーを生成する

```sh
go run . key:generate
```

`.env` がなければ `.env.example` から作り、`APP_KEY` を書き込みます。`APP_KEY` は暗号化に使うので、外部に出さないでください。

`.env.example` の既定値は SQLite (`DATABASE_URL=sqlite:storage/database.sqlite`) です。ほかの設定は変えなくても起動できます。設定の意味は [環境変数](environment.md) にまとめています。

## 4. マイグレーションを実行する

```sh
go run . migrate
```

`.env` の `APP_ENV` は `local` なので、本番向けの確認プロンプトは出ません。`APP_ENV` を `production` にしたままだと、対話できないコマンドは「The application is in production.」で中止されます。

## 5. サンプルデータを入れる (任意)

```sh
go run . db:seed
```

`test@example.com` のユーザーと、そのユーザーが属するチームが作られます。パスワードは乱数なので、このユーザーではログインできません。ログインするには、次の手順 6 でユーザーを作ります。

## 6. チームとログイン用ユーザーを作る

公開のサインアップはありません。チームを作り、そのチームに所属するユーザーを CLI で作ります。

```sh
go run . team:create "デモチーム" --slug demo-team
go run . user:create "山田 太郎" yamada@example.com --team demo-team
```

- `team:create` は名前から slug を作ります。日本語の名前では slug も日本語のままになるので、`--slug` で指定することをおすすめします。`--slug` を指定しないと、`user:create --team demo-team` は「No team found」で止まります。
- `user:create` は `--team` にチームの slug を指定します。パスワードは端末で対話的に入力します。
- パスワードの入力には端末が必要です。パイプや CI から実行すると「nobody can give one」というエラーで止まります。

## 7. 開発サーバーを起動する

```sh
npm run dev
```

次の 3 つのプロセスが同時に起動します。

| プロセス | 中身 | 確認できること |
| --- | --- | --- |
| `server` | `air` 経由で `go run` し、`serve` を起動 | `http://127.0.0.1:8000` |
| `queue` | `air` 経由で `queue:work` を起動 | `Processing jobs from database:default` と表示される |
| `vite` | Vite の開発サーバー (アセットの配信) | `ready` と表示される。ブラウザでは開かず、画面は手順 8 のアドレスで開く (`http://localhost:5173/` は 404 を返す) |

起動直後に `air` が `build.bin is deprecated` と警告を出しますが、動作には影響しません。

## 8. 動作を確認する

ヘルスチェックのエンドポイントが `200` を返すか確認します。

```sh
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8000/up
```

ブラウザで `http://127.0.0.1:8000/login` を開き、手順 6 のユーザーでログインします。ログイン後にモニターを作れます。

ログイン後の画面操作は、この手順書の作成時には確認していません。

## テスト

テストは SQLite に対して実行します。`.env` の `DATABASE_URL` がリモートを指している場合でも、テストが本番 DB を使わないように環境変数で上書きします。

```sh
DATABASE_URL=sqlite:storage/database.sqlite go test ./...
go vet ./...
```

フロントエンドは次のコマンドで確認できます。

```sh
npm run types:check
npm run check
npm run build
```

作業コピーでは、上記の `go test`、`go vet`、`npm run types:check`、`npm run check`、`npm run build` がすべて成功しました。

PostgreSQL に対するテストは、CI の `Go (PostgreSQL)` ジョブで実行しています。ローカルでは確認していません。CI が実行しているコマンドは次のとおりです。

```sh
DATABASE_URL=postgres://postgres@127.0.0.1:5432/postgres?sslmode=disable \
  go test ./tests/feature -run 'RollUp|RunDueChecks|Cron|Incident|Streak' -count=1
```

## ローカルで Reverb を使う

ダッシュボードのリアルタイム更新は、Reverb を起動したときだけ動きます。`.env` で次の値を設定し、別のターミナルで Reverb を起動します。

```ini
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=local-app
REVERB_APP_KEY=local-key
REVERB_APP_SECRET=local-secret
VITE_REVERB_APP_KEY="${REVERB_APP_KEY}"
```

```sh
go run . reverb:start
```

`npm run dev` は Reverb を起動しません。`VITE_REVERB_APP_KEY` は Vite のビルド時に読むので、値を変えたら `npm run dev` を再起動します。

## ローカルでチェックを定期実行する (未確認)

`npm run dev` はサーバー、キュー、Vite を起動しますが、モニターのチェックを定期的に実行する `schedule:work` は含みません。チェックを回す場合は、別のターミナルで次のコマンドを実行します。

```sh
go run . schedule:work
```

`commands/schedule.go` では、チェックを 10 秒ごとに実行する設定になっています。このコマンドは作業コピーでは実行していません。

## PostgreSQL で動かす (未確認)

`.env` の `DATABASE_URL` を次の形式にすると、PostgreSQL に接続できます。

```ini
DATABASE_URL=postgres://ユーザー名:パスワード@ホスト:ポート/データベース名
```

`bootstrap/app.go` には PostgreSQL のドライバが登録されています。ただし、この手順は作業コピーでは確かめていません。本番と同じ PostgreSQL 17 を使う CI で確かめています。

## よくあるつまずき

| 症状 | 原因と対処 |
| --- | --- |
| `unable to open database file` | `storage/` ディレクトリがない。手順 2 の `mkdir` を実行する |
| `crypt: no application encryption key has been specified` (500 エラー) | `APP_KEY` が空。`go run . key:generate` を実行する |
| `user:create` が「needs an answer, but nobody can give one」で止まる | パスワードの対話入力ができない環境。端末で直接実行する |
| `go test` の結果が想定と違う、または PostgreSQL の `SQLSTATE` エラーが出る | `.env` の `DATABASE_URL` が SQLite 以外を指している。`DATABASE_URL=sqlite:storage/database.sqlite` を付けて実行する |
| `migrate` が「The application is in production.」で止まる | `APP_ENV` が `production` になっている。ローカルでは `local` にする |
| `air` の `build.bin is deprecated` 警告 | 動作には影響しない |

`go test` が PostgreSQL に複製データベースを作る件は、[開発記録](articles/laravel-go.md) にも書いています。

## 次に読むもの

- [アーキテクチャ](architecture.md): 処理の流れとデータモデル
- [環境変数](environment.md): `.env` の設定項目
- [デプロイと運用](deployment.md): 本番環境と CI/CD

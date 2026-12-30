# Laravel Go

Laravel Go (`go.laravel.com`) 関連の作業記録。技術記事化のための素材メモ。

<!-- トピックごとに「## <トピック名>」で継ぎ足す。1ファイル=1サービス。ファイル名は日付を付けずサービス名のみ。 -->

<!-- 想定読者: Laravel Go を使ってみたい・導入を検討している人。以下のような観点で記録する。
  - 良い点: Laravel PHP ライクな API が Go で書けて助かった点、型安全で嬉しかった点
  - 悪い点: Laravel PHP と比べて欠けている機能、0.x beta 由来の不安定さ・破壊的変更
  - 詰まった点: ドキュメントにない・PHP 版と仕様が違う・ソースを読んで解決した点
-->

## authentication.md のスロットリング例がコンパイルできない

ログインエンドポイントに `rate.PerMinute(5)` のスロットリングを実装した記録。

### 背景

- go.laravel.com v0.2.0、招待制テナント基盤(K98-61)で email+password ログインを実装
- authentication.md の「Throttling login attempts」例をそのまま写そうとした

### ハマりポイントと解決(記事の核)

#### 1. ドキュメント例の `_, _ = rate.Hit(...)` は戻り値が多い

`docs/authentication.md` の例は `_, _ = rate.Hit(r, key, limit)` と2値を受けているが、実際の `rate.Hit(ctx, key, limit)` は `error` を1つだけ返す。このまま書くとコンパイルエラーになる。
原因: ドキュメントが実装より古い(または未修正)。v0.2.0 時点ではソースが正しい。
解決: `rate/rate.go` のシグネチャを読み、`_ = rate.Hit(r, key, limit)` に直した。`rate.Check` は `(Quota, error)`、記録しない(読み取りのみ)こともソースで確認した。

#### 2. 例が `errors.AsType` を使っている

ドキュメントは `errors.AsType[*rate.TooManyAttemptsError](err)` を使う。これは Go 1.26 で追加されたジェネリック版 `errors.As` 相当で、`go.mod` の `go 1.27` なら使える。古い Go なら `errors.As` に書き換える必要がある。

### 良かった点(任意)

- `TooManyAttemptsError.On("email", "...")` がそのまま validation エラーになり `web.Fail` に渡せる設計は分かりやすい
- `client.Command(...)` / `CommandArgs` でコマンドも feature test できる。`AssertErrorOutputContains` で stderr、`AssertExitCode` で終了コードを検証できる

### 記事化するときの切り口候補

- 「Laravel Go のドキュメントは写経できないことがある(0.x beta の実態)」
- 「Laravel Go のレートリミット API 設計」

### 掲載時の注意

- メールアドレス、プロジェクト ID/番号、トークン・シークレット類は記事に載せない
- コマンド出力を貼る場合はプレースホルダに置き換える

## Cloud Run + Supabase へのデプロイ前提を調べた記録

Pulse を Cloud Run + Supabase(PostgreSQL) + Secret Manager で動かし、Cloudflare で管理する独自ドメインを割り当てる準備として調べた記録。Cloud Run への試行で得た結果も含む。本番運用のデプロイはまだ行っていない。

### 背景

- go.laravel.com v0.3.0
- Web サーバー、キューワーカー、スケジューラを1つのコンテナで動かす `Dockerfile` と `docker-entrypoint.sh` がある
- Cloud Run は reverse proxy 経由でアプリへリクエストを転送する
- DB は Supabase の PostgreSQL を使う。Supabase の Auth や Storage は使わない

### ハマりポイントと解決(記事の核)

#### 1. trusted proxies を設定しないと `r.IP()` がプロキシの IP になる

症状: Cloud Run のようなロードバランサー配下で `r.IP()` が利用者ではなくプロキシの IP になり、アプリが生成する URL も `http` 扱いになる。Pulse はログインのスロットリングに `r.IP()` を使うので、全利用者で同じキーを共有してしまう。
原因: Laravel Go は Laravel Cloud 以外では `Proxies` を自動で `"*"` にしない。`middleware.md` と `deployment.md` では、`bootstrap/app.go` で明示する案内になっている。
解決: `bootstrap/app.go` の `Middleware` の先頭に `m.Proxies = []string{"*"}` を入れる方針にした。v0.3.0 の `"*"` は、X-Forwarded-For の全要素を信用する設定ではなく、直接アプリを呼んだプロキシだけを信頼する設定。

#### 2. `APP_URL` と `TrustHosts` の関係で `run.app` が `400` になる

症状: 独自ドメインを `APP_URL` にすると、Cloud Run が自動で用意する `run.app` の URL へのアクセスは `400` になる。
原因: production では `TrustHosts` が `APP_URL` のホストとそのサブドメインだけを許可する。
解決: 独自ドメインが最初から決まっているなら、初回デプロイの環境変数に `APP_URL=https://<app-domain>` を入れる。`run.app` で `400` になるのは異常ではないと手順に書く。環境変数は `--set-env-vars` ではなく `--update-env-vars` を使う。`set` は既存の環境変数を消すので、後から更新した値が再デプロイで消える。

#### 3. Supabase の Transaction pooler では prepared statement が使えない

症状: Supabase の接続方法には Direct connection、Session pooler、Transaction pooler がある。Transaction pooler(port 6543)は、shared pooler では prepared statement を使えない。
原因: Laravel Go の PostgreSQL driver は pgx / database/sql 経由で接続する。pgx は prepared statement を使うことがある。Supabase も transaction mode の制限として案内している。
解決: IPv4 でそのままつながり、prepared statement も使える Session pooler(port 5432)を使う。Direct connection は通常 IPv6 が必要で、IPv4 add-on は有料プランの追加機能。Cloud Run でも Direct VPC egress の dual-stack を設計すれば IPv6 を使えるが、初心者向けの最小構成ではない。Supabase は migration に Direct connection を推奨しているが、Prisma の案内では session mode も migration 用に使える。今回の手順でも Session pooler に寄せたが、実デプロイでの確認はまだ。

#### 4. Supabase の証明書は OS の CA bundle では検証できない

症状: `sslmode=require` だけでは、pgx は暗号化するがサーバー証明書を検証しない。かといって `sslrootcert=system` を付けても、Supabase の CA は OS の公開 CA bundle に入っていないので検証できない。
原因: Supabase の PostgreSQL 証明書は `Supabase Root 2021 CA` という Supabase 独自の root で署名されている。ダウンロードした `prod-ca-2021.crt` を `openssl x509` で見ると subject / issuer が同じ root だった。
解決: Supabase Dashboard から CA 証明書を取得し、`sslmode=verify-full&sslrootcert=<path>` を付ける。Cloud Run では CA 証明書を Secret Manager に入れ、`--update-secrets=/secrets/supabase-ca.crt=<secret>:latest` でファイルとして mount する。pgx は URL query の `sslrootcert` に `/` を含む絶対パスを書けることを小さな Go コードで確認した。ParseConfig の時点でファイルを読むので、Cloud Run 用とローカル用でパスが違う接続文字列が必要。

#### 5. migration には2本以上の DB connection が必要

症状: `DB_MAX_CONNECTIONS=1` では migration が動かない。
原因: Laravel Go の migrator は migration lock 用と実行用に2本以上必要で、不足時は明示的なエラーになる。
解決: 初期値は10だが、今回は Web・queue worker・scheduler が別プロセスで同じコンテナに入るため `DB_MAX_CONNECTIONS=3` に抑える方針にした。1インスタンス構成でも、プロセスごとに pool ができる点に注意が必要。

#### 6. `schedule:run` を1分間隔の shell loop で回すと sub-minute task に向かない

症状: `docker-entrypoint.sh` は `schedule:run; sleep 60` を繰り返す。sub-minute task を使うと `schedule:run` がその分の残りの時間まで動くため、次の分の起動を逃す可能性がある。
原因: `scheduling.md` では、sub-minute task が due の間、`schedule:run` はその分の終わりまで動き続けるとある。cron が毎分起動する前提の仕組み。
解決: uptime check engine の導入時に `schedule:work` へ変えた。`schedule:work` は次の分の run を前の run と並行して始めるので、sub-minute task が前の分いっぱいまで動いても次の分を逃さない。

#### 7. Cloudflare を前に置くと trusted proxies が難しくなる

症状: Cloudflare の proxy を有効にすると、リクエストは Cloudflare → Cloud Run の proxy → アプリという経路になる。`"*"` は直接の呼び出し元だけを信頼するので、利用者 IP ではなく Cloudflare の IP が残る可能性がある。
原因: Laravel Go のドキュメントにも、CDN を含む複数 proxy では `"*"` が CDN のアドレスを返すとある。
解決: 初期構成では Cloudflare を DNS only(gray cloud)にする。Cloudflare proxy を使うなら、信頼する proxy 群を別途設計する。Cloud Run domain mapping の certificate 発行では、Cloudflare の Always use HTTPS が検証を妨げる場合があると Google も案内している。

#### 8. `key:generate` でも起動時に `DATABASE_URL` が読まれる

症状: Cloud Run 用の `DATABASE_URL` を export したあとに `go run . key:generate --show` を実行すると、ローカルにない `/secrets/supabase-ca.crt` を pgx が読もうとして失敗する。
原因: CLI command の実行でもアプリ起動時に DB 設定を parse する。pgx は ParseConfig の時点で `sslrootcert` のファイルを読む。
解決: key 生成だけなら、そのコマンドに限って `DATABASE_URL='sqlite:storage/database.sqlite'` を渡す。production の `DATABASE_URL` 変数自体は残る。

#### 9. DB ホスト名を間違えると Cloud Run は port timeout だけを報告する

症状: Cloud Run deploy は `container failed to start and listen on the port` で失敗するが、実際のログには `hostname resolving error ... no such host` が出ていた。
原因: `docker-entrypoint.sh` は `serve` の前に `migrate --force` を実行する。Supabase の接続文字列から host を切り出すとき、パスワードのような別の値を `SUPABASE_POOLER_HOST` に入れると、migration の時点で DNS 解決に失敗して `serve` まで到達しない。
解決: `SUPABASE_POOLER_HOST` には `...pooler.supabase.com` で終わるホスト名だけを入れ、ユーザー名・パスワード・ポート番号は含めない。Secret Manager に入れた `DATABASE_URL` を更新したあと、新しい revision をデプロイする。

#### 10. Secret 更新前の環境変数ミスはログの内容で切り分ける

症状: 同じ `container failed to start` でも、1回目は `no such host`、2回目は `password authentication failed` だった。host を直したあとは、DB まで到達できて認証だけが失敗している状態。
原因: Secret Manager の `DATABASE_URL` には shell の `DB_PASSWORD` を埋め込んでいる。`DB_PASSWORD` が空・古い・未エンコードのままだと、Secret を作り直すまで revision は同じ認証失敗を繰り返す。
解決: `DB_PASSWORD` を Supabase の Database password に合わせ、`DATABASE_URL` と `LOCAL_DATABASE_URL` を作り直す。`gcloud secrets versions add` で `pulse-database-url` に新しい version を追加し、再デプロイする。`postgres.<project-ref>` と pooler host が正しいかも合わせて確認する。

### 良かった点(任意)

- `deployment.md` に trusted proxies、マイグレーション、キューワーカー、スケジューラの本番要件がまとまっている
- `middleware.md` の trusted proxies の説明が具体的で、`"*"` の意味もソースとテストで裏取りできた
- pgx v5.12.0 は URL query の `sslrootcert` を読み、CA ファイルの有無まで ParseConfig 時点で確かめる。小さな Go コードで挙動を確認しやすかった

### 後片付け

- `m.Proxies` は `bootstrap/app.go` に追加済み。Cloudflare proxy を使う構成では、信頼する proxy 群を再設計する
- Cloud Run domain mapping は preview で、Google は production に推奨していない。`asia-northeast1` は custom domain の高遅延が出やすい既知の問題にも挙がっている。小さく試す用途と本番運用を分けて考える
- Cloud Run domain mapping では wildcard certificate を使えない。公開ステータスページをテナント別サブドメインにする設計とは、将来衝突する可能性がある
- `gcloud domains verify` は Search Console を開くだけなので、Site Verification API を有効にする必要はない。`gcloud domains list-user-verified` は App Engine API か Cloud Run API を使う。Cloud Run API を有効にする手順なら追加の API は要らない
- `team:create` / `user:create` はあるが、`team:delete` / `user:delete` はない。初期データを試行錯誤するなら削除コマンドか admin UI が欲しくなる

### 記事化するときの切り口候補

- 「Laravel Go を Cloud Run に置くときに必要な本番設定」
- 「Laravel Go + Supabase の接続文字列は、pooler と TLS を先に決める」
- 「Laravel Cloud 前提の初期値と、自分で運用するときの差」

### 掲載時の注意

- メールアドレス、プロジェクト ID/番号、トークン・シークレット類は記事に載せない
- コマンド出力を貼る場合はプレースホルダに置き換える


## model.Save の全列更新で並行した変更が失われる

モニターの編集と一時停止・再開が同時に走ると、先に保存された変更が消える指摘をレビューで受けた。原因と直し方を記録する。

### 背景

- go.laravel.com v0.3.0
- モニター編集、一時停止、再開は、どれも `TeamMonitor` で行を読んでから `model.Save` で保存していた
- `model.Save` は `id` と `created_at` を除く全列を書き戻す

### ハマりポイントと解決(記事の核)

#### 1. 読み込んだ行のコピーを全列で書き戻すと、別リクエストの保存を古い値に戻す

症状: 編集と一時停止が近いタイミングで実行されると、両方とも成功に見えるのに、片方の変更だけが残る。
原因: 両方の handler が、更新前に読んだ `models.Monitor` をもとに `model.Save` していた。先に別リクエストが保存しても、後から実行される `model.Save` が自分が変更していない列まで古い値で上書きする。
解決: 必要な列だけを更新する。モニター編集は `model.Update` でフォームの列だけを書き、`next_check_at` は `CASE WHEN is_paused THEN next_check_at ELSE ? END` で、更新時点の DB 上の `is_paused` を見て決める。`is_paused` 自体は編集で書かない。一時停止と再開は `is_paused` と `next_check_at` の2列を `model.Query[models.Monitor]().Update` で書く。

#### 2. Laravel PHP の感覚で `save` を使うと、書く列の範囲を読み違えやすい

症状: handler の中では数項目だけを代入していても、実際の UPDATE は全列になる。
原因: Laravel Go の `model.Save` は、モデルで変更した列だけを選ぶのではなく、主キーと作成日時を除く全列を書く。一部分だけを書く API は `model.Update` で、こちらは `updated_at` も更新し、指定列を読み戻す。
解決: 並行して更新されうる行では、先に `model.Update` で書く列を明示できないかを考える。SQL の現在値を使う必要がある列は `db.Raw` を使い、読み込んだ Go の値に依存しないようにする。

#### 3. `model.Update` は手元のモデルと同じ値を書き込まない

症状: 一時停止や再開を `model.Update` に変えただけでは、同じ状態への重複した操作と並行した逆向きの操作が重なったときに、必要な列が書かれないことがある。
原因: `model.Update` は指定した値を手元のモデルの現在値と比較し、変わらない列を UPDATE から外す。手元のモデルが古いと、DB の現在値では必要な列でも省略される。`db.Raw` を渡した列は必ず書かれる。
解決: 一時停止・再開のように、実行時点の DB に対して必ず状態を書きたい操作は、単一モデルの `model.Update` ではなく `model.Query[models.Monitor]().Update` を使う。query の `Update` は手元のモデルと比較せず、指定した列を1本の UPDATE で書き、`updated_at` も更新する。

### 良かった点(任意)

- `model.Update` に「指定した列だけを書き、`updated_at` を更新し、値を読み戻す」用途が明確に用意されている
- `db.Raw` を `model.Update` の値に渡せるので、列の現在値を使う式を1本の UPDATE に書ける
- query の `Update` は複数行だけでなく1行の状態遷移にも使え、フレームワークが `updated_at` を面倒見てくれる

### 後片付け

- TLA+ の `MonitorPause.tla` も全列保存のモデルだったため、部分更新のモデルへ合わせて直した
- PostgreSQL では長い URL を `varchar(255)` に入れられないことも分かったため、`target` は `Text` 列にした

### 記事化するときの切り口候補

- 「Laravel Go の model.Save は全列更新。並行更新では model.Update を検討する」
- 「読み込んだ値と DB の現在値、どちらを UPDATE に使うべきか」

### 掲載時の注意

- メールアドレス、プロジェクト ID/番号、トークン・シークレット類は記事に載せない
- コマンド出力を貼る場合はプレースホルダに置き換える

## schedule:run を shell loop で回すときのずれと sub-minute task

本番コンテナで scheduler を `while true; do ./app schedule:run; sleep 60; done` で回していたところ、分境界からのドリフトで一部の分にタスクが実行されない可能性に気づいた。

### 背景

- Cloud Run 単一コンテナで serve / queue:work / schedule:run ループ / Reverb を同居させている
- heartbeat 監視のために `EveryMinute()` のタスクを追加した

### ハマりポイントと解決(記事の核)

#### 1. 固定 sleep では実行分が抜ける

`schedule:run` は「現在の分に due のタスク」だけを実行する。ループは実行時間分ずつ後ろにドリフトするので、例えば 12:00:59 → 12:02:02 のように実行されると 12:01 分のタスクは一生実行されない。
原因: Laravel PHP の cron は分境界で正確に起動される前提であり、`schedule:run` は取りこぼしの catch-up をしない(ドキュメント明記)
解決: 当時はループの sleep を `sleep $(( (60 - $(date +%s) % 60) % 60 + 1 ))` に変え、毎回分境界の直後に起動するようにした

#### 2. sub-minute task があると分をまたいで次の実行が遅れる

症状: `EveryTenSeconds()` のタスクを追加すると、`schedule:run` は起動した分の残り時間ずっと動き続ける。最後の repeat が次の分に食い込むと、shell loop はその分の起動機会を逃し、さらに次の分境界まで待つ。
原因: sub-minute task の repeat は `schedule:run` の中で処理される。外側の loop はそのプロセスが終わるまで次の分を起動できない。
解決: 本番コンテナでは shell loop をやめ、`./app schedule:work &` にした。`schedule:work` は次の分の run を前の run の終了を待たずに開始する。sub-minute task は短く保ち、長い処理は queued job に分ける前提は変わらない。

### 良かった点(任意)

- Sentry 連携は logging.md / errors.md / tracing.md にコピペできる完成度の例があり、OTLP トレースは環境変数だけで有効化できた。beta でもこの領域は整っている
- `EveryMinute()` のタスク登録や `s.Job(...)` のスケジュール dispatch は PHP 版とほぼ同じ感覚で書ける

### 記事化するときの切り口候補

- 「Laravel Go を本番運用して分かった scheduler の落とし穴」
- 「Laravel Go の observability まわりは意外とちゃんとしている」

## check engine が内部ネットワークへ接続しないようにする

ユーザーが登録した URL をバックグラウンドで取得する uptime check engine で、DNS 再解決と redirect から内部ネットワークへ接続しないようにした記録。

### 背景

- go.laravel.com v0.3.0、Pulse の uptime check engine (K98-63) を実装
- Monitor 登録時の validation は、ホスト名や IP リテラルが公開 URL に見えるかだけを見る。DNS 解決結果と redirect 先はそこでは確定しない

### ハマりポイントと解決(記事の核)

#### 1. 入力時の公開 URL 判定だけでは SSRF を止められない

症状: 登録時は公開ホストに見えても、後から DNS が private address を返すことがある。redirect 先に private address を指定されることもある。
原因: validation は文字列としてのホストを見るだけで、実際に接続する IP を決めていない。HTTP client が接続のたびに DNS を解決すると、検証した答えと接続先がずれる。
解決: `httpclient.Transport` に独自の `http.RoundTripper` を渡した。transport は proxy を使わず、IP リテラルなら公開アドレスかを確認し、ホスト名なら DNS 結果をすべて確認してから、その公開 IP へ直接 dial する。redirect 後の接続にも同じ transport が使われるので、同じ判定が行われる。

#### 2. loopback を使う `httptest.Server` のテストと両立しない

症状: production 用の transport は `httptest.Server` の loopback address も正しく拒否する。チケットの受け入れ条件にある engine 直接テストが、そのままでは成立しない。
原因: テスト用サーバーは loopback で動くが、production で止めたい接続も loopback への接続だった。
解決: engine は transport を差し替えられるようにし、httptest を使う挙動テストでは `http.DefaultTransport` を渡す。production 経路では strict な transport を使い、loopback の Monitor が DB に直接入っていても失敗として記録されることを別テストで確認した。

#### 3. 応答 body を全部読むとメモリを使い切れる

症状: `httpclient` は非 streaming では応答 body を `io.ReadAll` で読む。悪意ある target が大きな body を返すと、timeout 内でもメモリを大きく使う。
原因: body サイズの上限が client 側になかった。
解決: transport で response body を包み、1 MiB を超えたら読み込みエラーにした。上限ちょうどの body は成功し、1 byte でも超えると失敗することを小さなテストで確認した。

### 記事化するときの切り口候補

- 「ユーザー指定 URL をバックグラウンドで取得するときの SSRF 対策」
- 「Go の http.Transport で DNS 検証と接続先固定を両立させる」

### 掲載時の注意

- 接続先の制御はアプリの要件によって変わる。公開 URL だけを監視するサービスの設計として書き、万能な HTTP client 設計のように書かない

## feature test のカバレッジが 0% になる

Laravel Go アプリの feature test でカバレッジを取ったとき、`go test -coverprofile=cover.out ./...` では対象パッケージのカバレッジが 0% になった記録。

### 背景

- go.laravel.com v0.3.0、Pulse の uptime check engine (K98-63) を実装
- feature test は `app/tests/feature` にあり、テスト対象の `app/checks` や `app/handlers` とは別パッケージになっている

### ハマりポイントと解決(記事の核)

#### 1. テストが通っても対象パッケージは 0% のまま

症状: `go test -coverprofile=cover.out ./...` は成功するが、`go tool cover -func=cover.out` では `app/checks` や `app/handlers` が 0% になる。
原因: Go の coverage は、既定ではテストを実行したパッケージ自身だけを対象にする。feature test が別パッケージから呼び出したコードは集計されない。
解決: `go test -coverpkg=./... -coverprofile=cover.out ./...` のように `-coverpkg` を付ける。Pulse では total が 81.2%、`app/checks` の主要関数が 83.3〜100% になった。

### 記事化するときの切り口候補

- 「Laravel Go の feature test でカバレッジを取るときは `-coverpkg` が必要」

### 掲載時の注意

- カバレッジの数値は対象コミット時点の値として扱い、最新値のように書かない

## v0.3.0 → v0.4.0 のアップグレードで factory の関係名の位置が変わった

v0.4.0 で `factory.For` の引数順が `For(name, parent)` から `For(parent, name)` に変わった。アップグレードガイドには関係名を末尾へ移す表があるが、呼び出し側の修正は各所の手作業になる。

**原因:** 関係名を先頭に置く呼び出しは、引数の型が合わないためコンパイルエラーになる。ただし `For(parent)` のように関係名を省略できる場合は、同じ型の関係が 1 つだけなら省略しても動く。
**対応:** 関係が 1 つだけでも、読みやすさのため `For(Team, "team")` のように名前を末尾に付けた。factory 定義・テスト・`.agents/skills/testing-laravel-go-apps/SKILL.md` の例を同時に直した。
**メモ:** 関係名の省略は、同じ型の関係が複数あると panic する。名前付きの呼び出しを残すほうが安全。

### 良かった点

- `go vet` と `go test ./...` が型と呼び出しのずれを検出できた。ガイドの検索パターンを使えば、移行漏れは数分で洗える。

## <トピック名(例: queue ワーカーがジョブを拾わない)>

<何をやろうとしたかを1〜2行で>

### 背景

- <前提となる環境・状況(go.laravel.com のバージョン、構成など)>
- <今回やったことの要約>

### 全体の流れ

1. <手順の概要を箇条書きで>

### ハマりポイントと解決(記事の核)

#### 1. <詰まった・失敗した内容>

<症状・エラーメッセージの要旨>
原因: <分かった原因(Laravel PHP との差異、beta の未実装機能など)>
解決: <どう直したか>

### 良かった点(任意)

- <Laravel Go だからこそ上手くいった点。悪い点だけでなく良い点も残す>

### 後片付け

- <設定後に必要だった追加作業>

### 記事化するときの切り口候補

- <「Laravel Go 所感」「Laravel PHP との違い N 選」など記事にするときのテーマ・アイデア>

### 掲載時の注意

- メールアドレス、プロジェクト ID/番号、トークン・シークレット類は記事に載せない
- コマンド出力を貼る場合はプレースホルダに置き換える

## `.env` の `DATABASE_URL` がリモートだと `go test` もそこへ接続する

- 症状: `go test` の失敗に PostgreSQL の `SQLSTATE` が出た。CI とローカル開発は SQLite の想定だった。
- 原因: `laraveltest.RefreshDatabase` は `.env` の `DATABASE_URL` を使う。PostgreSQL では同じサーバー上に `<DB名>_test_N` という複製を作り、実行後も残す。元のデータベースのデータは変更しない。
- 対処: `DATABASE_URL=sqlite:storage/database.sqlite go test ./...` で実行する。
- 良かった点: SQLite は NUL を含む文字列を保存できるため、PostgreSQL の拒否は SQLite のテストでは再現しない。複製 DB で実行したことで、この差が分かった。

## 本番判定のコマンドは非対話で実行できない（`APP_ENV` を指定する）

- 症状: `go run . migrate` が「The application is in production.」で止まり、`Command cancelled.` で終了した。
- 原因: 確認プロンプトに答えられないと、本番環境ではコマンドを中止する。
- 対処: ローカルで試すときは `APP_ENV=local go run . migrate -n` のように `APP_ENV` と `-n`（`--no-interaction`）を付ける。
- 良かった点: 本番で誤ってマイグレーションが走らないよう、既定で安全側に倒れている。

## `key:generate` は `.env` を書き換える

- 症状: 開発サーバーを起動すると `crypt: no application encryption key has been specified` で 500 になった。
- 対処: `go run . key:generate -n` を実行すると `.env` に `APP_KEY` が書き込まれる。`.env` は gitignore されているが、確認後に不要なら削除する。
- 良かった点: エラーメッセージに次に打つコマンドが書いてあり、そのまま解決できた。

## 検証用ユーザーのパスワードは bcrypt の `$2a$` ハッシュを直接入れられる

- 症状: シードされたユーザーのパスワードは乱数で、ブラウザで検証するためのログイン情報がなかった。
- 対処: `golang.org/x/crypto/bcrypt` で一時的にハッシュを作り、DB の `users.password` を更新した。ハッシュ生成用の一時ディレクトリは後で削除した。
- メモ: フレームワークの `hash.Make` は `$2y$` を作るが、ログイン検証は `$2a$` でも通った。

## `EveryTenSeconds` と「完了時刻 + interval」の組み合わせで実行間隔が延びる

- 症状: 本番で interval 30 秒のモニターが、ほとんど 40 秒間隔でチェックされた（28 回中 26 回が 40 秒、2 回が 30 秒）。
- 原因: `advanceSchedule` は `next_check_at` を「チェック完了時刻 + interval」にする。30 秒後の tick の時点ではまだ期限前になり、次の tick（10 秒後）まで待つ。
- 対処: 次回を前回の `next_check_at` から interval の倍数で数え、期限の判定に 1 秒の余裕を持たせた。tick の起動時刻は秒未満で揺れるため、余裕がないと期限と tick が重なるモニターで間隔が乱れる。
- 気づき方: テストでは時刻を固定するため見えにくい。本番の `checks.checked_at` の差分を集計して分かった。

## 日次集計の upsert と `db.Table` の集計で詰まったところ（K98-69）

- 症状: 日次集計を書くにあたり、再実行で件数が二重に積み上がらないようにしたかった。また `sum(case when ok ...)` を SQL で書くと DB ごとに真偽値の扱いが違うか心配だった。
- 対処: `db.Table("checks")` の `Select` / `SelectRaw` / `GroupBy` / `Get[T]` で、モニターごとの ok 数と総数を 1 クエリで取った。集計結果は `db.Table("uptime_daily").Upsert(..., []string{"monitor_id","date"}, []string{"ok_count","total_count"})` で置き換える。値は加算ではなく再計算した値で上書きするため、同じ日を何度集計しても件数は変わらない。
- 良かった点: `Upsert` の第 2 引数（一意キー）と第 3 引数（更新列）を分けて書くだけで、`ON CONFLICT` / `ON DUPLICATE KEY` の方言差が見えない。SQLite の `sum(case when ok then 1 else 0 end)` は boolean 列でも問題なく動いた。
- 注意: ドキュメントでは `Upsert` の一意キー列には一意インデックスが必要とされている。このため `table.Unique("monitor_id", "date")` をマイグレーションに入れた。
- 気づき方: `Date` 型の列に `time.Time` を入れて読み戻せるかは、テストで実際に読み出して確かめた。
- 良かった点: モデルの `TableName()` を実装すると `UptimeDaily` を `uptime_daily` にできる。規約どおりの複数形（`uptime_dailies`）にならないので、既存テーブル名に合わせる場合は必ず書く。

## 大きいテーブルへの index 追加と migration の巻き戻し（K98-69）

`checks` テーブルの `checked_at` に単独 index を追加した記録。

### 背景

- go.laravel.com v0.4.0。`checks` の既存 index は `(monitor_id, checked_at)` だけで、`checked_at` だけで絞る日次集計と保持期間の削除には効かない
- 0006 の migration は main に入っており、本番にも適用済みとみなした。そのため既存の migration は編集せず、新しい migration `0001_01_01_000008_add_checked_at_index_to_checks_table` を追加した

### 全体の流れ

1. 0006 が適用済みかを確認し、新規 migration にすると決めた
2. `schema.Alter` で `table.Index("checked_at").Online()` を書き、`migrations.All` に `NoTransaction: true` 付きで登録した
3. SQLite の一時 DB で migrate し、EXPLAIN QUERY PLAN を変更前後で比べた

### ハマりポイントと確認した事実

#### 1. Down も rollback もない

`docs/migrations.md` に「Migrations only run forward: there's no `down` function or rollback command.」とある。`db/migrate.go` にも巻き戻し機能はない。
原因: framework v0.4.0 の設計。本番のデータ損失を避けるため、巻き戻しではなく新しい前進の migration で直す方針。
対処: Down は作れなかった。巻き戻しが必要なら新しい migration で `DROP INDEX` するか、手動で `DROP INDEX` する。

#### 2. 大きいテーブルへの index 追加は Online() と NoTransaction が要る

`docs/schema.md` の「Changing large tables」では、PostgreSQL で `CREATE INDEX` は構築中に書き込みをブロックするとある。`.Online()` で `CREATE INDEX CONCURRENTLY` になり、トランザクション内では実行できないため、`migrations.All` の登録に `NoTransaction: true` が要る。
対処: `table.Index("checked_at").Online()` と `NoTransaction: true` を付けた。SQLite では `.Online()` は無視される。

#### 3. CONCURRENTLY が失敗すると INVALID な index が残り得る

`NoTransaction` の migration は、成功したときだけ migrations テーブルに記録される（`db/migrate.go` の `run`）。途中で失敗すると INVALID な index が残る可能性があり、再実行前に手動で DROP が要る可能性がある。
注意: PostgreSQL では未検証。ここに書いたのは framework のソースと docs から読み取った内容だけ。

### 確認した EXPLAIN（SQLite のみ）

- stats ありでは、範囲クエリは追加前後とも複合 index の skip-scan を選んだ。`MIN(checked_at)` と `DELETE` は新 index を使った。
- stats なしでは、追加前は範囲クエリと `DELETE` が `SCAN` になり、追加後は新 index の `SEARCH` になった。
- つまり SQLite の結果は stats の有無で変わる。PostgreSQL での効果は未確認。

### 記事化するときの切り口候補

- 「framework が Down を持たないとき、大きいテーブルの index 変更をどう安全に進めるか」
- 「NoTransaction と Online() の組み合わせと、失敗時に残る INVALID index の扱い」

### 掲載時の注意

- 本番の接続情報、プロジェクト ID、メールアドレスは書いていない

## スケジュールタスクの失敗はどこに届くか（K98-69）

- 症状: 夜間タスクが失敗したとき、PR レポートで「通知がない」と書いた。framework のソースを読むと誤りだった。
- 確認した事実: `schedule.Run` は error を返したタスクを `reportFailure` に渡す。アプリの `Errors.Report` は `web.Kernel.Report` 経由で呼ばれ、`reportError` が Sentry に送る。
- 注意: `Kernel.Report` は `isFault` を通ったエラーだけを報告する。`StatusOf` は装飾のない error を 500 とみなすため、DB エラーは報告される。`web.Abort` で選んだ 4xx や、原因のない `*web.Error` は報告されない。
- 気づき方: レポートの指摘は「framework が通知しない」という推測だった。`go mod download go.laravel.com@v0.4.0` でソースを取り、`scope.go` と `web/error.go` を読んで確かめた。
- 良かった点: 失敗通知の仕組みを新しく作らずに済んだ。Sentry の issue アラートが有効かどうかは、コードからは分からない。
- 本番 DB の PostgreSQL 固有の挙動は、CI の PostgreSQL ジョブで確かめる。ローカルに PostgreSQL がない環境では、この検証は未了のままになる。

## Cloud Scheduler から HTTP で定期処理を呼ぶ (K98-78)

常駐の `schedule:work` をやめ、Cloud Scheduler から `Bare` ルートを叩く構成にしたときの気づき。

### 気づき

- `laravel.Routes.Bare` は prefix・session・CSRF を付けないルートを登録できる。外部からの定期呼び出しや webhook に向く。認証は自前の middleware で行う必要がある。
- ルートの既定 timeout は 30 秒。長い定期処理は `Timeout(...)` を付けないと 503 になる。timeout 時は request の context が cancel されるので、途中で止めたくない処理は cancel 前に開始を打ち切る設計にする (本件では開始を 150 秒で打ち切り、残りは次回に回した)。
- `model.Query[T]().Update(...)` は一致した行数を返す。`next_check_at` を条件付き更新して影響行数を見れば、二重実行のガードになる。結果を保存してから更新すると、二重保存が起きる。
- `httpclienttest` の fake は、`httpclient` 経由の通信を広く捕まえる。ping の URL を指定して `AssertSent` / `AssertNotSent` で確かめる方が安全。`AssertNothingSent` は他の通信でも失敗する。
- `queue` の既定は `database`。DATABASE_URL があっても `QUEUE_CONNECTION=sync` にすれば、キューに積まれた処理は dispatch 時に同期実行される。worker を持たない構成では、積んだ処理が消えずに即時実行されるかどうかを確認すること。framework が自動で queue するもの (mail の `Queue`、notification の `Queue`、queued listener) は、使っていなければ影響しない。
- `laraveltest` の `Env` で環境変数を上書きすると、認証なし・誤トークン・未設定の拒否を同じ test 内で確かめられる。

## `Online()` の索引作成が PostgreSQL で止まる（migrator の lock と並行作成が衝突）

- 症状: `schema.Alter(...).Index("checked_at").Online()` を入れた migration が、PostgreSQL で永久に待った。テストの初期化（`tests.New` の `Fresh`）でも同じ migration で止まり、テストが 10 分で panic した。
- 原因: 再現した状態では、migrator が migration の lock 用トランザクション（`pg_advisory_xact_lock`）を migration の実行中ずっと開けたままにしていた。`create index concurrently` は、開いているトランザクションが終わるまで待つ。そのため待ちが解けなかった。`NoTransaction: true` を付けても同じで、待ちは解けなかった。
- 対処: `.Online()` と `NoTransaction` を外し、通常の索引作成に戻した。その代わり、作成中は `checks` への書き込みが待つ。本番の `checks` が大きくなったら、索引を別の手順で作ることを検討する。
- 気づき方: `pg_stat_activity` で「idle in transaction」と `create index concurrently` の wait_event（virtualxid）を見て分かった。ローカルでは PostgreSQL 16 を非 root ユーザーで起動して再現した。
- 注意: `docs/schema.md` の説明どおり `NoTransaction` を付ける方法は、この migrator では止まった。本番で `migrate` を実行したときも同じになる可能性があるため、確認せずに `Online()` を使わないこと。

## 総計の `Max[*time.Time]` / `Min[*time.Time]` で CodeQL の Go 解析が落ちる（K98-69）

- 症状: PR の「Analyze (go)」が、extractor の panic `Object has no scope: func (*go.laravel.com/db.Query).Max[V any]` で失敗した。`main` は通っていた。
- 原因（推定）: 失敗したのは、ジェネリックなメソッドを呼ぶ箇所を含むファイルの抽出。github/codeql#23457 が同じ panic を報告しており、CodeQL 2.28.0 で修正されたとされる。ただし `main` にも `r.Validate[T]()` のようなジェネリックメソッドの呼び出しがあり、それは通っていた。このため、ジェネリックメソッド全般が原因とは断定できない。
- 対処: `Max[*time.Time]` / `Min[*time.Time]` を `SelectRaw("max(date)")` / `SelectRaw("min(checked_at)")` と `FirstInto(ctx, &value)` に置き換えた。`FirstInto` は集計結果の 1 行を読み、値がなければ `nil` が入る。`Max` / `Min` が内部で使う `scanOne` と同じ経路なので、SQLite の文字列日時の読み方も変わらない。
- 確認: 空テーブル、既存の集計行がある場合、チェックが 1 件もない場合を、テストで確かめた。CodeQL の成功は push 後の CI で確認が必要。

## checked_at の索引を通常の CREATE INDEX のままにした理由（K98-69）

- 判断: `checks.checked_at` の索引は `Online()` を付けず、通常の `create index` のままにした。PostgreSQL では索引の構築中、`checks` への書き込みが待つ。
- 根拠（framework v0.4.0 のソース）: `db/schema_grammar.go` は、`Online()` がないとき `create index <name> on checks (checked_at)` を出す。`Online()` のときだけ `concurrently` を付ける。
- 規模の見積もり: `checks` の記録は 2026-12-22 のチェックエンジン導入（#8）から始まる。モニターは 1 チームあたり最大 50 件（`models.MaxMonitorsPerTeam`）、最短 60 秒間隔なので、1 件のモニターは 1 日 1,440 行を書く。導入から数日なら、全チームの合計でも数十万行を超えにくい。この規模の通常の索引作成は秒単位で終わる。
- 判断の理由: `Online()` は `NoTransaction` と組み合わせる必要があるが、この migrator では `create index concurrently` が開いたままのトランザクションを待ち続けて止まった（上の記録）。止まるリスクの方が、数秒の書き込み待ちより大きい。
- 再検討の条件: `checks` が数千万行を超えたら、別の手順（空の索引を並行で作る・深夜に流す）を検討する。

## Reverb の購読認可はテストで接続を明示しないと 403 になる（K98-66）

- 症状: `POST /broadcasting/auth` のテストが、チームのメンバーでも 403 を返した。ログには「`discard` の接続は購読を認可できない。認可できるのは Reverb の接続だけ」と出ていた。
- 原因: `tests.New` は `BROADCAST_CONNECTION=discard` を設定している。framework の broadcast は、Reverb 以外の接続では private / presence の購読を必ず拒否する（docs/broadcasting.md の Configuration）。認可のコールバックは呼ばれない。
- 対処: 認可のテストだけ `laraveltest.Env` で `BROADCAST_CONNECTION=reverb` と `REVERB_APP_ID/KEY/SECRET` を渡した。ほかのテストは `discard` のままにして、ブロードキャストは `broadcasttest.New` で記録した。
- 気づき: 認可の仕組みを確かめるには、接続の種類に依存することをテストの前提に書いておく必要がある。

## ライブプロップに `LiveOn` を付けないと、イベントの `BroadcastOn` の値で誤ったチャネルを購読する（K98-66）

- 症状: `inertia.Live(value, events.MonitorChecked{})` のように書くと、`TeamID` が 0 のイベントの `BroadcastOn` から `teams.0` を購読する形になる。
- 原因: `Live` は、渡したイベントの `BroadcastOn` の結果を購読先にする。イベントの値はチームごとに違うので、ゼロ値のイベントは正しいチャネルを表さない。
- 対処: `inertia.Lazy(...).LiveOn(teamChannel(teamID), events.MonitorChecked{})` にした。`LiveOn` はイベントの名前だけを読むので、ゼロ値で足りる。
- 気づき: docs の `LiveOn` の説明（「イベントのゼロ値で足りる」）どおり。`Live` と `LiveOn` の違いは、購読先をイベントの値から決めるか、引数で決めるかの違い。
## `db.Table(...).Update` は件数とエラーの 2 つを返す（K98-64）

- 症状: テストの準備で `if err := db.Table("monitors")....Update(ctx, values)` と書くと、`assignment mismatch` でビルドが通らなかった。
- 原因: `db.Table` の `Update` は `(int64, error)` を返す。`model.Update` は `error` だけを返すので、同じ感覚で書いた。
- 対処: `if _, err := ...` と受け取った。API の戻り値は、`model.Update` と `db.Table().Update` で違う点に注意する。

## `eventtest` は、モデルの作成イベントも記録する（K98-64）

- 症状: 「イベントが 1 つも発火しない」ことを確かめるつもりで `AssertNothingDispatched()` を使ったら、チェック結果の `model.Created[models.Check]` が記録されていて失敗した。
- 原因: `eventtest.New` は、ディスパッチされたイベントすべてを記録する。モデルの保存で出る `model.Created` も含まれる（ドキュメントにも書かれている）。
- 対処: 見たいイベント型だけを `AssertNotDispatched[events.MonitorDown]()` のように指定した。

## イベントは `db.Transaction` の中で発火すると、コミットまで届かない（K98-64）

- 判断: チェック結果の保存と障害の判定を 1 つのトランザクションに入れた。`event.Dispatch` に、トランザクションの `ctx` を渡す。
- 根拠（docs/events.md）: トランザクションの中での `Dispatch` は、リスナーをコミット後まで保留する。ロールバックされたら保留したイベントは捨てられる。
- 効果: 障害が作られなかった（ロールバックされた）のに「MonitorDown が届いた」ことにはならない。通知を実装するときも、この前提で作れる。

## テストの DB と、`go test` で SQLite を使う指定（K98-64）

- 症状: `go test ./tests/feature` が `RefreshDatabase needs a database: set DATABASE_URL` で、全テストが失敗した。
- 原因: `.env` の `DATABASE_URL` は未設定か PostgreSQL を指す。テストは `RefreshDatabase` で DB が必要。
- 対処: `DATABASE_URL=sqlite:storage/database.sqlite go test ./...` と指定した。[docs/setup.md](../setup.md) の手順と同じ。
- メモ: `LockForUpdate()` は SQLite では実際にはロックせず、そのまま通った。PostgreSQL での並行性は、本番で確かめる必要がある。

## 検証用に起動した `serve` は、作業ディレクトリの `public/build` を読む（K98-64）

- 症状: 一時ディレクトリから `pulse serve` を起動したら、ログイン画面が空になり、ブラウザで input が見つからなかった。HTML には Vite の `<script>` が出ていなかった。
- 原因: Vite のマニフェストは、起動時のカレントディレクトリの `public/build/manifest.json` を読む。見つからないと、タグを何も出力しない。
- 対処: `serve` をリポジトリのルートから起動し、データベースや `APP_KEY` は環境変数で別のものを指定した。
- 補足: `APP_KEY` が空だと、`/login` が `500` を返す（`crypt: no application encryption key`）。

## `has_one` の `of_many` は、履歴の多いテーブルでは遅い（K98-64）

- 良い点: `model:"has_one,of_many=max:checked_at"` と `With` だけで、モニターごとのクエリー（N+1）を書かずに「最後のチェック」を読めた。
- 悪い点: 生成される SQL は、親の `id` を `in` に並べたうえで、`group by monitor_id` の `max(checked_at)` と `max(id)` を副問い合わせで求めて結合する。親ごとの全履歴を読むので、件数に比例して遅くなる。
- 計測（ローカルの SQLite、50 モニター・各 90 日分で 648 万行）: 一覧の `GET /monitors` は、中央値で約 5.2 秒だった。
- 対処: `db.Table(...).SelectSub` で、モニターごとに `order by checked_at desc, id desc limit 1` の相関副問い合わせを書き、`model.Query` の `WhereIn` に渡した（`checks/latest.go`）。`(monitor_id, checked_at)` の索引を 1 件ずつ引くだけになり、同じデータで約 1.7 ms になった。PostgreSQL では測っていない。

## `RefreshDatabase` の下では、行ロックの並行テストを書けない（K98-64）

- 症状: 同じモニターを 2 つの接続から同時に確認するテストを書こうとしたが、書けなかった。
- 原因: `RefreshDatabase` は、テスト全体を 1 つのトランザクションで包み、`db.Transaction` はその中のセーブポイントになる（`laraveltest/database.go` の説明）。別の接続は、コミットしていない行を見られない。
- 対処: 今回はテストを足していない。`FOR UPDATE` による直列化は、コードを読んで確かめただけになっている。

## `reverb:start` の待ち受けポートは `REVERB_PORT` では変わらない（K98-66）

- 症状: `REVERB_PORT=8081` を環境変数に入れて `go run . reverb:start` を起動したら、`ws://[::]:8080` で待ち受けた。ブラウザは 8081 に接続しに行き、購読できなかった。
- 原因: `reverb:start` の待ち受けポートは、`--port` か Reverb の設定ファイルで決まる。`REVERB_PORT` は、アプリが放送するときの接続先（`REVERB_HOST`、`REVERB_PORT` の組）にだけ使われる。
- 対処: 待ち受けは `go run . reverb:start --port 8081` と指定し、ブラウザ側は `VITE_REVERB_PORT` を同じ値にしてビルドし直した。
- 気づき: 放送の接続先と待ち受けの設定は、別の値として確かめる。起動ログの `Reverb running at ...` の行で、待ち受けのポートを確かめられる。

## トランザクション内の `Dispatch` が後から失敗しても、コミット済みのデータは残る（K98-66）

- 判断: チェック結果の保存と障害の判定を 1 つのトランザクションにし、`MonitorChecked` は、そのトランザクションの後で送る。
- 根拠（framework v0.4.0 の `event.Dispatch`）: トランザクションの中の `Dispatch` は、リスナーをコミット後まで保留する。保留したリスナーが失敗すると、`db.Transaction` は `*db.AfterCommitError` を返すが、データはコミット済み。
- 対処: `errors.As` で `*db.AfterCommitError` を見分け、コミット済みとして扱う。その場合も `MonitorChecked` は送る。ほかのエラーは、そのまま返す。
- 気づき: トランザクションの戻り値が `nil` でなくても、コミットされたかどうかは `AfterCommitError` かどうかで決まる。

## キューの `sync` は、ジョブを 1 回だけ実行し、失敗を Report しない（K98-66）

- 症状: 放送の失敗を `slog.Warn` だけで記録していたため、本番で Sentry に届かなかった。Sentry の handler は ERROR だけを送る。
- 原因（framework v0.4.0）: `sync` の `runOnce` は 1 回だけ実行し、`JobOptions` の `Tries` を使わない。`reportFailure` を呼ぶのは worker だけで、`sync` の失敗は `Dispatch` の戻り値として呼び出し元に返る。
- 対処: 呼び出し元で `laravel.Report(ctx, err)` を呼ぶ。テストは `client.AssertReported(sentinel)` で確かめる。失敗する接続は `broadcast.From(ctx).Fake(conn)` で差し込み、`Publish` が返す sentinel を使う。
- 気づき:
  - 実 Reverb の接続失敗は `*net.OpError` で、`AssertReported` の `errors.Is` では照合できない。sentinel を返す fake が要る。
  - framework の logger は、テストで `slog.SetDefault` を差し替えても捕まえられない。ログの中身を見るテストは書かず、Report の有無で確かめる。
  - worker で動かすジョブの失敗は `ReportFailure` 経由で報告される。`sync` のときは、呼び出し元の責任になる。

## 通知の送信は、リスナーからキューのジョブに渡し、Webhook の URL は実行時に読む（K98-65）

Slack の Incoming Webhook 通知を、イベントのリスナーから送った記録。

### 良かった点

- `laravel.Listen(fn)` にイベントの型を渡すだけで、リスナーを登録できる。`listeners/listeners.go` に 2 行足すだけ
- `queue.Dispatch(ctx, job)` で、ジョブの値をそのまま渡せる。`queuetest.New(client)` で、ジョブの値を型付きで検証できる (`AssertPushed[jobs.SendSlackNotification](func(job queuetest.Job[...]) bool {...})`)
- `httpclienttest.New(client).Respond(url, httpclienttest.FailedConnection())` で、接続失敗を再現できる

### 詰まった点・ハマりポイント

#### 1. パッケージ関数の `httpclient.Post` は、JSON を付けられない

`httpclient.Post(ctx, url)` は `(*Response, error)` を返し、ボディを付ける手段がない。ボディを付けるには、`httpclient.JSON(body).Post(ctx, url)` のように、先頭にパッケージ関数の `JSON` を置いて連鎖させる。ドキュメントの「Chain JSON, Form, Body, or BodyFile first」は、この書き方を指していた。`PostJSON[T]` は、レスポンスを JSON で受け取るための関数で、送信用ではない。

#### 2. ジョブの引数に Webhook の URL を入れない

ジョブのペイロードは、キューの DB に平文で残る。Slack の Webhook URL は秘密なので、`ChannelID` だけを渡し、`Handle` の中でチャネルを読み直した。チャネルが通知の直前に削除されていたら、何もせず成功にする。

#### 3. 一覧のレスポンスから秘密の値を外すには、モデルの JSON タグを `json:"-"` にする

`NotificationChannel.Target` を `json:"-"` にして、Inertia の props に URL が載らないようにした。テストでは `AssertPropMissing("channels.0.target")` で確かめた。

#### 4. URL の検証で `url.Parse` の `User` を見落とすと、`https://user@hooks.slack.com/...` が通る

`url.Parse` は、ホスト部分だけ見れば正しい値を返すので、ユーザー情報が付いた URL を弾けない。`target.User == nil` を条件に加え、テストに入れた。

## Reverb ドライバは Pusher の HTTP API にそのまま送れる（K98-66 の後続）

- 症状: 本番のライブ更新を Pusher で有効にしたい。Reverb 専用だと思っていた。
- 確認したこと（v0.4.0 のソース）: `broadcast.Reverb.Publish` は `POST {URL}/apps/{AppID}/events` に、`auth_key`、`auth_timestamp`、`auth_version`、`body_md5`、`auth_signature` を付けて送る。署名は `POST\n/apps/{id}/events\n` と、キー順に並べたクエリの HMAC-SHA256。チャネル認可の応答は `{"auth": "key:sig"}` で、Pusher のクライアントがそのまま使える。Pusher の HTTP API 仕様（`api-<cluster>.pusher.com`、100 チャネルまで、data は 10 KB まで）と一致した。
- 対処: `REVERB_HOST=api-<cluster>.pusher.com`、`REVERB_PORT=443`、`REVERB_SCHEME=https` と Pusher の app ID、key、secret を設定する。`BROADCAST_CONNECTION=reverb` のままで送り先が変わる。`tests/feature/pusher_broadcast_test.go` は、偽の Pusher サーバーに送って、パスと署名を仕様どおりに確かめる。
- 気づき:
  - サーバーの送信と、ブラウザの接続先は別。Pusher の WebSocket は `ws-<cluster>.pusher.com` で、放送 API のホストとは違う。echo-react の `pusher` プリセットは cluster から WebSocket のホストを組み立てるので、フロントは `VITE_PUSHER_APP_KEY` と `VITE_PUSHER_APP_CLUSTER` で選ぶ。Reverb 用のプリセットに Pusher のホストを入れる方法もあるが、cluster を使う公式の経路を選んだ。
  - `Reverb.Validate` は app ID を ASCII の英数字、`_`、`-` に制限する。Pusher の app ID は数字なので問題ない。
  - Pusher の app secret は、`REVERB_APP_SECRET` として Secret Manager から Cloud Run に渡す。CI は、Pusher の変数が空のときは secret を参照しないようにした。参照先の secret がないと `gcloud run deploy` が失敗するため。

## `httpclient.RedactURL()` で、秘密の URL をログやエラーから隠す（K98-65）

- 症状: Slack の Webhook URL は、パスに秘密の値を含む。送信が失敗すると、エラーや trace に URL 全体が残る。
- 対処: 送信のチェーンに `httpclient.RedactURL()` を挟む。`httpclient.RedactURL().JSON(body).Post(ctx, url)` と書く。ログとエラーには `https://hooks.slack.com` だけが出る。
- 気づき:
  - 以前は `err.Error()` の文字列を `strings.ReplaceAll` で書き換えていた。URL の形式が変わると置換が効かなくなるので、framework に任せる方が安全。
  - `RedactURL` は scheme と host だけを残す。パスやクエリが秘密の URL（Slack、Discord の Webhook など）に使える。
  - テストでは、接続失敗のエラーに Webhook URL の全体が含まれないことを確かめる。

## Reverb の publish timeout は環境変数がなく、`Options.Configure` で変える（K98-81）

- 症状: 放送先が無応答のとき、1 回の publish は既定の 10 秒まで待つ。修正前は、`checks` の `broadcastTimeout`（5 秒）で外側から打ち切られていた。それでも、100 件の巡回は並列 10 件で約 50 秒かかっていた。
- 対処: `laravel.Options` の `Configure` で `cfg.Broadcasting.Connections["reverb"].Timeout` を 2 秒にする。`Configure` は `newBroadcaster` より前に走るので、そのまま効く。
- 気づき:
  - `REVERB_*` の環境変数には timeout がない。`broadcastingFromEnv` が作る `BroadcastConnection` の `Timeout` は既定でゼロ（= 10 秒）。
  - `Configure` の中で `Connections` のマップを直接書き換えるので、`nil` の map を作る必要はない（env 由来の既定値が入っている）。
  - テストでは `laraveltest.Env` で `REVERB_*` を無応答のサーバーに向け、`time.Since` で巡回時間の上限を見る。タイムアウトを 10 秒に戻すと、5 秒の `context` の上限で落ちる。

## `BroadcastNow` は queue を通さず、失敗を `event.Dispatch` の戻り値で返す（K98-65）

- 症状: 放送を database queue に積むと、Cron の毎分の drain まで、ダッシュボードの更新が約 1 分遅れる。
- 対処: イベントに `BroadcastNow() bool` を付けて `true` を返す。`Publish` を直接呼ぶので、`QUEUE_CONNECTION` に関係なく queue を通らない。
- 気づき:
  - queue 経由の放送は、失敗を job の中で扱う。`BroadcastNow` は `event.Dispatch` が `Publish` のエラーを戻り値で返すので、呼び出し側が扱う必要がある。
  - Reverb の HTTP timeout は既定で 10 秒。`ctx` に deadline がないと、Pusher が遅いときは 10 秒まで止まる。呼び出し側で `context.WithTimeout` を渡すと、deadline も効く。
  - テストは `broadcasttest` の `Broadcast.Queued` で、queue を通ったかを確かめられる。`broadcast.From(ctx).Fake(conn)` に `Publish` が `ctx.Done()` を待つ接続を入れると、遅い Pusher を再現できる。

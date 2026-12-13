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

## schedule:run を sleep 60 ループで回すと分を取りこぼす

本番コンテナで scheduler を `while true; do ./app schedule:run; sleep 60; done` で回していたところ、分境界からのドリフトで一部の分にタスクが実行されない可能性に気づいた。

### 背景

- Cloud Run 単一コンテナで serve / queue:work / schedule:run ループ / Reverb を同居させている
- heartbeat 監視のために `EveryMinute()` のタスクを追加した

### ハマりポイントと解決(記事の核)

#### 1. 固定 sleep では実行分が抜ける

`schedule:run` は「現在の分に due のタスク」だけを実行する。ループは実行時間分ずつ後ろにドリフトするので、例えば 12:00:59 → 12:02:02 のように実行されると 12:01 分のタスクは一生実行されない。
原因: Laravel PHP の cron は分境界で正確に起動される前提であり、`schedule:run` は取りこぼしの catch-up をしない(ドキュメント明記)
解決: ループの sleep を `sleep $(( (60 - $(date +%s) % 60) % 60 + 1 ))` に変え、毎回分境界の直後に起動するようにした

### 良かった点(任意)

- Sentry 連携は logging.md / errors.md / tracing.md にコピペできる完成度の例があり、OTLP トレースは環境変数だけで有効化できた。beta でもこの領域は整っている
- `EveryMinute()` のタスク登録や `s.Job(...)` のスケジュール dispatch は PHP 版とほぼ同じ感覚で書ける

### 記事化するときの切り口候補

- 「Laravel Go を本番運用して分かった scheduler の落とし穴」
- 「Laravel Go の observability まわりは意外とちゃんとしている」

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

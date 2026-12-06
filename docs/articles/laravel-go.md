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

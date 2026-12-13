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

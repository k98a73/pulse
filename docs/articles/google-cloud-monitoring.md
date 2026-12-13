# Google Cloud Monitoring

Cloud Monitoring 関連の作業記録。技術記事化のための素材メモ。

## アラートポリシーを API で作るとき distribution メトリクスに ALIGN_MEAN は使えない

Cloud Run のメモリ利用率アラートを Monitoring API で作成したときの記録。

### 背景

- Cloud Run サービスの外形監視とアラートを無料枠で構築した
- uptime check・5xx・メモリ利用率の 3 ポリシーを REST API で作成

### ハマりポイントと解決(記事の核)

#### 1. memory/utilizations に ALIGN_MEAN を指定すると 400

`run.googleapis.com/container/memory/utilizations` のアラートで `perSeriesAligner: ALIGN_MEAN` を指定すると `The aligner cannot be applied to metrics with kind DELTA and value type DISTRIBUTION` で弾かれる。
原因: このメトリクスは値型が DISTRIBUTION(分布)で、mean ではなく percentile 系のアライナしか使えない
解決: `ALIGN_PERCENTILE_50`(中央値)を使い、「5 分間メモリ利用率の中央値が 85% 超」で検知するようにした

#### 2. uptime check のアラート条件は直感と違う

`check_passed` はブールのゲージで、失敗検知は「false の数を数える」という逆向きの条件になる。`ALIGN_NEXT_OLDER` + `crossSeriesReducer: REDUCE_COUNT_FALSE` で失敗リージョン数を数え、`COMPARISON_GT 1`(2 リージョン以上失敗)を duration 付きで見る形が安定する。Google 公式サンプルは alignmentPeriod 1200s で鈍いので、60s チェックなら 60s アラインに合わせた方が検知が速い。

### 記事化するときの切り口候補

- 「Cloud Run の無料監視を API だけで構築する」
- 「Cloud Monitoring のアラート条件はメトリクスの値型を見ないと書けない」

### 掲載時の注意

- メールアドレス、プロジェクト ID/番号、トークン・シークレット類は記事に載せない
- コマンド出力を貼る場合はプレースホルダに置き換える

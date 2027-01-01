# Google Cloud Scheduler

Cloud Scheduler 関連の作業記録。技術記事化のための素材メモ。

## 作成時 PAUSED のジョブを resume し忘れ、定期処理が一度も動かなかった

Cloud Scheduler から Cloud Run の `/cron/*` を叩く構成を本番に出したとき、ジョブが paused のまま残り、定期処理が一度も呼ばれなかった記録。

### 背景

- ジョブは、マージ前に paused で作成する手順にしていた（旧 revision が監視を続けるため、ジョブ作成とデプロイの間は止めておく設計）
- マージ後、ジョブを resume してから手動で 1 回実行する手順（`docs/agents/operations.md` の「Setup and deploy order」手順 4）があった
- 2 ジョブ（毎分のチェック実行、日次の集計）の resume を、デプロイ直後に実施しなかった

### 全体の流れ

1. マージ・デプロイ後、アプリの画面と `/up` は正常に応答した
2. モニターの画面は "No checks yet." のままだった
3. アプリのエラーもログも出ず、気付きにくい状態だった
4. `gcloud scheduler jobs describe` で各ジョブの `state` を確認すると `PAUSED`、`lastAttemptTime` が未設定だった
5. Cloud Run のログで `/cron/` への POST 件数を数えると 0 件だった
6. 2 つのジョブを resume した（手動実行はしていない）
7. スケジュール実行の `/cron/check-runs` が毎分 `204` を返すようになり、画面にチェック結果が出た

### ハマりポイントと解決(記事の核)

#### 1. 「アプリは正常」なのに定期処理だけ止まっていた

症状: 画面も `/up` も正常で、モニターが "No checks yet." のまま。アプリ側のエラーもログにも残らない。
原因: 呼び出し元の Cloud Scheduler ジョブが PAUSED のままで、リクエスト自体が送られていなかった。アプリ側からは「呼ばれていない」ことが見えないため、障害として現れない。
解決: 切り分けは次の 2 点で行った。
- `gcloud scheduler jobs describe` の `state`（PAUSED か ENABLED か）と `lastAttemptTime`（未設定なら一度も発火していない）
- Cloud Run のログで `/cron/` への POST 件数（0 件ならアプリ側ではなく呼び出し側の問題）

#### 2. 手順書の resume 手順を実施し忘れた

症状: 作成時の paused 状態のまま、デプロイ後の resume を飛ばした。
原因: 手順 4（resume・手動実行・結果確認）は、デプロイ直後に人が実行する必要がある。CI は resume しないため、デプロイが成功しても定期処理は動かない。
解決: 2 つのジョブを resume した。その後、スケジュール実行で `/cron/check-runs` が毎分 `204` を返し、結果が画面に出ることを確認した。手順の文書側は `docs/agents/operations.md` の手順 4 に既に記載がある。

### 後片付け

- resume 後、`gcloud scheduler jobs describe` で `state` が `ENABLED` になっていることを確認する
- resume 後は、次の毎分の実行がログに 204 として残るかを確認する

### 記事化するときの切り口候補

- 「デプロイが成功しても、外部からの定期呼び出しが止まっていれば誰も気付かない」
- 「paused で作るジョブは、有効化の手順を CI に入れるか、チェックリストで必ず確認する」
- 「アプリのログが無いことを、呼び出し側の状態で切り分ける」

### 掲載時の注意

- プロジェクト ID、アカウント名、ジョブの URI やトークンは記事に載せない
- コマンド出力を貼る場合はプレースホルダに置き換える

## scale-to-zero 化で、キューの heartbeat を投入する処理だけが消えた

### 症状

Healthchecks のキュー用チェックが Down になった。一方で、`/cron/queue-work` は毎分 `204` を返していた。

### 原因

- heartbeat のジョブ（`jobs.PingQueueHeartbeat`）を毎分投入していたのは、コンテナ内の `schedule:work` だった
- Cloud Scheduler への移行で `schedule:work` と `queue:work` を外した。移行時点ではキューを使わない構成にしたため、手順に「キュー用チェックを手で pause する」と書いた
- その後 `/cron/queue-work` でキューの実行を戻したが、heartbeat の投入は戻さなかった
- 本番の `HEALTHCHECKS_QUEUE_PING_URL` は設定されたままだったので、ping を待つチェックだけが残った

### 切り分け

- Cloud Run のログで `jobs.PingQueueHeartbeat` の最終実行時刻を調べ、revision の作成時刻と突き合わせた（移行の revision が作られる数秒前が最後だった）

### 学び

- 常駐プロセスを HTTP 呼び出しに置き換えるときは、`commands/schedule.go` の全タスクに移行先があるかを 1 件ずつ確認する

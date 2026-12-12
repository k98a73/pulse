# Playwright MCP

Playwright MCP 関連の作業記録。技術記事化のための素材メモ。

## Devin Desktop でスクリーンショットが別リポジトリに出力された

エージェントから Playwright MCP を使ってブラウザ検証・スクリーンショットを取るときの記録。

### 背景

- Devin Desktop のエージェントセッションで、ブラウザ操作に playwright MCP サーバーを利用
- MCP サーバーのワークスペースルートは「別プロジェクト(この例では kyushin)」に固定されており、エージェントの cwd とは一致しない

### ハマりポイントと解決

#### 1. スナップショット・スクリーンショットが別リポジトリに生成される

`browser_snapshot` の YAML や `browser_take_screenshot` のファイルが、対象リポジトリではなく MCP サーバーのワークスペースルート配下に出力された。`browser_take_screenshot` の `filename` に絶対パスを渡しても `File access denied: ... is outside allowed roots` で拒否される。
原因: MCP サーバーは自身のワークスペースルート(起動時に固定)以外への書き込みをサンドボックスで拒否するため。
解決: 出力はいったん MCP 側ルートに任せ、生成後に `mv` で目的リポジトリへ移動し、元の場所に残った自動生成ファイル(page-*.yml, console-*.log)は削除する。

### 記事化するときの切り口候補

- エージェント×MCP ツールで「ファイルがどこに書かれるか」の落とし穴

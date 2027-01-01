# Factory Board

Herdr のワークスペースで、Codex または Claude Code に作業を依頼する TUI プラグインです。手動タスクの設計・実装、定期実行の履歴、GitHub で自分に届いた PR レビュー依頼を、4つのタブから開けます。

![タスクタブの表示例。複数プロジェクトのサンプルカードが未着手から完了、失敗・中止までの7列に並び、上部にエージェントの入力待ち件数が表示されている。](docs/images/task-board.png)

[セットアップと起動](docs/getting-started.md) の手順でボードを開き、タスクタブで `n` を押すと最初のカードを作成できます。タスク一覧で `V`（Shift+V）を押すと、[ボードとリストを切り替えられます](docs/board.md#ボードとリストを切り替える)。タブの移動は `Tab`、逆方向は `Shift+Tab` です。

| タブ | できること |
| --- | --- |
| [タスク](docs/board.md) | カードごとに作業先と担当を選び、直接実行するか、設計案を確認してから実装を依頼します。カードの詳細では担当とチャットできます。 |
| [エージェント](docs/board.md#タブの移動とエージェントの確認) | セッション内のエージェントと入力待ちの作業を確認し、`Enter` で担当ペインを開きます。 |
| [レビュー](docs/board.md#pr-の差分にコメントする) | 自分にレビュー依頼が来た GitHub PR の差分を読み、行にコメントを投稿したり、既存スレッドに返信したりできます。 |
| [自動化](docs/automation.md) | 毎日決まった時刻や指定した間隔で作業を実行し、`h` で予定と実行履歴を切り替えます。 |

## Spaces で進捗を確認する

ボードを開くと、Herdr のワークスペース名が `🏭 factoryboard` に変わります。サイドバーの Spaces に進捗を表示すると、別のペインで作業中も、設計承認待ち・実装レビュー待ち・進行中・失敗の件数を確認できます。[Spaces の設定手順](docs/getting-started.md#spaces-にボードの進捗を表示する)

![左側の Spaces で factoryboard の名前の先頭に工場アイコンが付き、その下に「設計承認待ち1件 · 進行中2件」が表示されている。](docs/images/factoryboard-spaces.png)

## 開発・リリース

- [開発環境とコードの構成](docs/development.md)
- [v0.1.0 リリースノート](docs/releases/v0.1.0.md)
- [GitHub Releases](https://github.com/Wataru-Toriumi/herdr-factory-board/releases)

## ライセンス

[MIT License](LICENSE)

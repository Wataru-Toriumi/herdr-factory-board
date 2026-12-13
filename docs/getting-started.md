# ローカルで起動する

## 必要な環境

macOS または Linux で Herdr 0.7.0 以降を使います。ビルドには Go 1.21 以降が必要です。macOS では音声入力ヘルパーを Swift でビルドするため、Xcode Command Line Tools（`xcode-select --install`）も用意してください。Go と Swift のコンパイラを使うのはビルド時だけです。

Herdr のペインで、使いたいエージェントの CLI を起動できるようにします。

- **Codex（初期設定）** を使う場合は、対象の Git リポジトリで `codex exec` を実行できるように認証し、作業に必要な書き込みを許可します。
- **Claude Code** を使う場合は、同じ環境で `claude` の認証を済ませ、編集やテストに必要な操作を許可します。ワーカーは非対話モードで起動します。設計時は読み取り・検索ツールだけを使い、直接実行時と実装時は Claude Code に設定した権限を使います。[Claude Code の非対話実行](https://code.claude.com/docs/en/headless)

GitHub のレビュータブを使う場合は、ボードを起動する環境に GitHub CLI（`gh`）も用意します。`gh auth status` でレビュー依頼を受けるアカウントを確認し、初回は `gh auth login` でログインしてください。

## ボードを開く

Herdr のセッション内で、このリポジトリのルートから順に実行します。

```sh
sh scripts/build.sh
herdr plugin link "$PWD"
herdr plugin pane open --plugin wataru-toriumi.factory-board --entrypoint board
```

ボードを開くと、そのペインが属するワークスペースの表示名が `🏭 factoryboard` に変わります。名前はボードを閉じた後も残ります。タスクタブで `n` を押すと最初のカードを作成できます。[ボードの操作](board.md)

## キーバインドでボードを開く

Herdr の設定ファイル（通常は `~/.config/herdr/config.toml`）に次の割り当てを追加します。

```toml
[[keys.command]]
key = "prefix+shift+b"
type = "plugin_action"
command = "wataru-toriumi.factory-board.open-board"
description = "Factory Board を開く"
```

設定を保存し、Herdr のセッション内で `herdr server reload-config` を実行します。既定のプレフィックスなら、**Ctrl+B を押して離し、次に Shift+B** を押すと、現在のペインにボードが開きます。

## Spaces にボードの進捗を表示する

Factory Board を開いている間、ワークスペースごとの「設計承認待ち」「実装レビュー待ち」「進行中」「失敗」の件数を `$factory_board` に送ります。進行中には設計・実装・直接実行・定期実行の起動中と実行中のカードを含みます。集計対象はそのワークスペースの全プロジェクトです。

「失敗」は、手動タスクでは失敗中のカードを1件ずつ数えます。再試行を開始するかキャンセルすると件数から外れます。定期実行では、予定ごとに最後に作成したカードが失敗中の場合だけ1件と数えます。連続で失敗しても同じ予定は1件です。次のカードが作成された時点で前回の失敗は集計から外れ、次回が成功しても過去の失敗は表示されません。

`workspace report-metadata` に対応する Herdr で、`~/.config/herdr/config.toml` の Spaces の `rows` に `["$factory_board"]` を1行追加します。既定の行に追加する場合は次の構成になります。

```toml
[ui.sidebar.spaces]
rows = [
  ["state_icon", "workspace"],
  ["branch", "git_status"],
  ["$factory_board"],
]
```

設定を保存して `herdr server reload-config` を実行し、デスクトップのサイドバーを展開してください。たとえば `設計承認待ち1件 · 進行中2件` と表示されます。対象がすべて0件になると行が消えます。同じワークスペースのボードをすべて閉じた場合は、最後の送信から1分で表示が消えます。[Herdr のサイドバー設定](https://herdr.dev/tui/docs/configuration/#sidebar-row-layouts)

## 旧版から更新する

実行中の作業が終わったら、旧版のボードと稼働中の **Factory Board Scheduler** タブを閉じ、新版で開き直してください。旧版で保存すると会話履歴が失われ、新しく登録したフォルダの一覧も失われる場合があります。

毎日の時刻指定だけに対応した旧版から更新する場合は、新しいボードで間隔指定の予定を登録すると、新版のスケジューラーが起動します。[定期実行](automation.md)

### 保存形式の移行と復元

`SchemaVersion` がない、または 0 の `board.json` を初めて更新するとき、保存ロック内で元ファイルの内容を同じディレクトリの `board.json.v0.bak` に保存します。権限は所有者だけが読み書きできる `0600` です。読み込みだけの場合、新規作成時、移行後の通常更新では作成しません。未知の新しい形式は更新を拒否します。

バックアップは旧形式につき1世代です。保存に失敗したら元ファイルは変更しません。空き容量、書き込み権限、ハードリンクのサポートを確認して再試行してください。中断後は内容が一致する通常ファイルで権限が `0600` なら再利用します。同名の異なるバックアップは別の安全な場所に保管してから再試行してください。

**復元すると移行後の変更が失われます。** 作業ツリーや退避履歴は自動バックアップに含まれません。復元前に次の手順で対象を確認してください。

1. 対象ワークスペースの **Factory Board Scheduler** を停止し、ワーカー、チャットの応答、履歴の退避が終わったことを確認して、すべてのボードを閉じます。
2. 対象プラグインの環境変数が使えるシェルで、次のコマンドで保存先を確認します。`HERDR_PLUGIN_STATE_DIR` の直下にある、ソケットパスとワークスペース ID から決まるディレクトリです。変数が不明なら作業を中断し、対象を特定してください。

   ```sh
   : "${HERDR_PLUGIN_STATE_DIR:?}" "${HERDR_SOCKET_PATH:?}" "${HERDR_WORKSPACE_ID:?}"
   key=$(printf '%s\000%s' "$HERDR_SOCKET_PATH" "$HERDR_WORKSPACE_ID" | shasum -a 256 | cut -c1-32)
   cd "$HERDR_PLUGIN_STATE_DIR/$key" && pwd && ls -l board.json board.json.v0.bak
   ```

3. 両ファイルのカード番号・作業先・予定を見比べ、復元する世代を確認します。現在のディレクトリ一式を外部の非公開の場所にコピーします。履歴の退避を使っている場合は `archive.json`、`archive.json.bak`、すべての `archive-*.json` も対象です。自動バックアップは履歴を巻き戻しません。移行後に退避した場合はカード番号の衝突を防ぐため、同時点の履歴一式を用意し、異なる時点のファイルを混ぜないでください。
4. 確認したディレクトリで、コピーが成功した場合だけ本体を置き換えます。バックアップは残ります。

   ```sh
   (set -eu
     umask 077
     tmp=$(mktemp .board-restore.XXXXXXXX)
     cat board.json.v0.bak > "$tmp"
     cmp board.json.v0.bak "$tmp"
     mv "$tmp" board.json
   )
   ```

5. ボードを1枚だけ開き、カード・会話・予定・プロジェクト設定と履歴を確認します。次の更新で再移行します。未処理の予定を確認後、必要なら `scheduler` で定期実行を再開します。

## プラグインの登録を解除する

`herdr plugin unlink wataru-toriumi.factory-board` を実行します。[Herdr 公式プラグインガイド](https://herdr.dev/tui/docs/plugins/)

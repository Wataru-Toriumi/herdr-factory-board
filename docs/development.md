# 開発

シェルで mise を有効にし、初回はリポジトリのルートで次のコマンドを実行します。開発用の Go のバージョンは [mise.toml](../mise.toml) で確認できます。

```sh
mise trust
mise install
mise run build
```

プラグインのビルドと各ペインの起動コマンドはマニフェストで定義しています。[herdr-plugin.toml](../herdr-plugin.toml)

## テストと lint

コードを変更したら、リポジトリのルートで順に実行し、ペインを開き直してください。

| コマンド | 用途 |
| --- | --- |
| `mise run test` | race 検出付きで全テストを実行する |
| `mise run lint` | golangci-lint で静的解析を実行する |
| `mise run build` | プラグインを再ビルドする |

CI は PR の作成・更新時と `main` への push 時に、Linux と macOS でテストを、Linux で lint を実行します。[CI の設定](../.github/workflows/ci.yml)

## ボードの性能を比較する

`mise run bench > benchmarks.txt` で保存処理と TUI 更新を計測します。
[コマンドの定義](../mise.toml) は `go test -run '^$' -bench . -benchmem -cpu=2 -p 1 -benchtime=200ms -count=6 ./src/infrastructure/store ./src/tui/app` です。
パッケージを直列に実行し、各条件を GOMAXPROCS=2 で6回ずつ計測します。データ生成・初期表示・退避処理は計測に含めません。

| 対象 | 比較する条件 |
| --- | --- |
| `ApplyRefresh` | 500件と10,000件。100件に1件が手動カード。変更なしと、最後の手動カードの依頼文だけを毎回変更する場合。ファイル読み込みと端末描画は除外 |
| `ReadHistory` | 2つの予定に交互に割り当てた500件と35,040件。退避前と各予定の直近100件だけを残した退避後 |
| `EditHistory` | 退避前のカード1件の依頼文を同じ長さの別の文に変更。ロック取得、読み込み、ファイル同期、置き換えを含む |
| `ArchivedCardResult` / `ArchivedRuns` | 同じ履歴を退避した後、カード #3 の結果1件と予定 #1 の退避履歴全件をそれぞれ取得 |

`short` の実行結果は「正常」です。各計測には500件のまま結果を1件16 KiBにした `long` もあり、件数と結果の長さの影響を別々に比較できます。

[Benchmarks](../.github/workflows/benchmarks.yml) は `main` への push 時と手動実行時に Ubuntu で計測し、結果とコミット・Go バージョンを成果物として90日間保存します。比較する2回の実行 ID を選び、別々のディレクトリにダウンロードします。

```sh
gh run list --workflow benchmarks.yml
gh run download "$BEFORE_RUN_ID" --name board-benchmarks --dir before
gh run download "$AFTER_RUN_ID" --name board-benchmarks --dir after
go run golang.org/x/perf/cmd/benchstat@latest before/benchmarks.txt after/benchmarks.txt
```

同じケースの処理時間（ns/op）、割り当て量（B/op）、割り当て回数（allocs/op）を比較します。CI では CPU やディスク負荷が異なるため、差が気になる場合は同じマシン・Go バージョン・計測コードで両方の変更を再計測してください。

## レイヤーと依存方向

起動時には [main.go](../src/main.go) がワークスペースの保存先を開き、引数に応じて TUI、ワーカー、スケジューラーを起動します。モジュール内の直接 import は、次の表の同じ層または下位の層に限ります。パッケージごとの制約もあります。

| 層 | 担当する処理 | パッケージ |
| --- | --- | --- |
| `src/tui` | ボードの表示、タブ切り替え、キー入力、作業先の選択 | [tui](../src/tui) と各画面のパッケージ |
| `src/application` | コマンドの実行、予定の登録と起動、カードの実行・キャンセル・復旧 | [command](../src/application/command)、[scheduler](../src/application/scheduler)、[worker](../src/application/worker) |
| `src/infrastructure` | Codex・Claude Code の起動と出力解析、ワークスペースごとの `board.json` の読み書きとロック、Herdr CLI によるペイン操作、GitHub CLI による PR・差分・スレッドの取得とコメントの投稿 | [agent](../src/infrastructure/agent)、[github](../src/infrastructure/github)、[store](../src/infrastructure/store)、[herdr](../src/infrastructure/herdr) |
| `src/domain` | カードの状態と設計・レビューの条件、定期実行の時刻判定と次回時刻の計算 | [board](../src/domain/board)、[schedule](../src/domain/schedule) |

たとえば `every 15m` の入力は、TUI から `command` を経て `scheduler` に届きます。`scheduler` は `schedule` で間隔を設定し、`store` で保存します。画面更新時は TUI が `store` からボードを、`herdr` からペイン一覧を直接読み取ります。

### 外部コマンドの終了とキャンセル

Herdr、GitHub CLI、Git は [共通の実行処理](../src/infrastructure/internal/cli/cli.go) を使います。親のキャンセルまたは期限到達で CLI を停止し、親のキャンセルは `context.Canceled`、期限切れと終了後の出力待ち超過は `context.DeadlineExceeded` として扱います。子プロセスがパイプを保持したときに出力を待つ上限は実行期限と別に設定します。

| CLI | 実行期限 / パイプ待ち | 終了時の扱い |
| --- | --- | --- |
| Herdr | 2秒 / 100ミリ秒 | 一覧は標準出力の JSON を解析します。名前変更・ペイン操作の異常終了は終了コードと両出力を通知します。起動の期限切れは受理済みの可能性があるため自動で再送しません。 |
| GitHub CLI | 30秒 / 1秒 | 未導入時はインストール、終了コード4では `gh auth login` を案内し、他の失敗では標準エラーを1行にまとめます。 |
| Git | 30秒 / 1秒 | 非ゼロ終了時は標準エラーを表示し、期限切れでは `git worktree list` での確認を案内します。 |
| Codex・Claude Code | 固定期限なし / 1秒 | 標準エラーは担当ペインへ送ります。キャンセル・割り込み・終了コード130は中止、他の異常終了は失敗として途中の回答も残します。 |

エージェントは [専用の起動処理](../src/infrastructure/agent/agent.go) で待機シェルにロックを継承します。キャンセル時はプロセスグループ全体を停止します。Codex の最終回答はファイルから、Claude Code は実行中から標準出力の JSON ストリームを読み取ります。

### TUI の構成

[run.go](../src/tui/run.go) が端末を開き、[app](../src/tui/app) が画面を組み立てます。タブ切り替え、画面間のフォーカス移動、保存、ペイン操作と、それらをまたぐ結合テストは `app` にあります。端末の貼り付け入力は [terminal](../src/tui/terminal)、共通の一覧部品と選択行の保持は `widgets` が担当します。

| `src/tui/features` 配下のパッケージ | 担当する表示と操作 |
| --- | --- |
| [taskboard](../src/tui/features/taskboard) | レーンとカードの描画、画面幅に応じた列数、選択の追従、カードのキー操作、新規タスクフォーム |
| [agentlist](../src/tui/features/agentlist) | エージェント一覧、入力待ちの並び順と件数、担当ペインを開く操作 |
| [review](../src/tui/features/review) | GitHub のレビュー依頼一覧、PR の差分とスレッドの表示、コメントの投稿・返信、ブラウザで開く操作 |
| [detail](../src/tui/features/detail) | カードと元の予定の詳細、更新時の再描画、状態に応じたショートカットと操作案内 |
| [automation](../src/tui/features/automation) | 予定一覧、プロジェクトの絞り込み、稼働状態の表示、登録・編集フォームと時刻入力 |
| [projectpicker](../src/tui/features/projectpicker) | 作業先一覧、フォルダ移動、新しい作業先の選択 |

各機能の画面部品とその単体テストは `features` 配下に置きます。たとえばレビュータブでは、一覧から差分やスレッドに進む操作、コメントの入力状態と投稿のテストを `features/review` にまとめています。GitHub CLI の呼び出しは `infrastructure/github` にあります。

### 依存ルールの確認

依存テストは、層を逆向きに参照する import と、層の外に追加した `src` 配下のパッケージを検出します。検査対象は現在のビルド環境で使われる本体コードです。[依存テスト](../src/dependencies_test.go)

| 対象 | 許可する直接 import |
| --- | --- |
| `board` | モジュール内では `schedule` のみ |
| `schedule`、`infrastructure/internal/cli` | 標準ライブラリのみ |
| `herdr` | 標準ライブラリと `infrastructure/internal/cli` |
| `taskboard`、`automation` | モジュール内では `domain` 配下と `widgets` |
| `agentlist` | モジュール内では `domain` 配下、`widgets`、ペイン・ワークスペースの型を持つ `infrastructure/herdr` |
| `review` | モジュール内では `infrastructure/github` と `widgets` |
| `detail` | モジュール内では `domain` 配下のみ |
| `projectpicker` | モジュール内では `widgets` のみ |
| `widgets`、`terminal` | モジュール内の他パッケージへの依存なし |

画面ライブラリの `tview` と `tcell/v2` を直接 import できるのは、起動入口の `tui`、`app`、上の「TUI の構成」にある画面パッケージ、`widgets`、`terminal` です。全テストは `go test ./...`、依存関係だけなら `go test -count=1 -run '^TestPackageDependencies$' ./src` で確認できます。

## リリースノートを公開する

利用者向けの変更点は [v0.1.0 のリリースノート](releases/v0.1.0.md) にまとめています。GitHub Releases はバージョンタグの push で公開します。

1. リリースするバージョンを `herdr-plugin.toml` に設定し、`main` に取り込みます。
2. 公開前に本文を確認したい場合は、GitHub CLI でプレビューします。初回の `v0.1.0` なら次のコマンドで生成できます。プレビューではタグや Release は作成されません。

   ```sh
   gh api --method POST 'repos/{owner}/{repo}/releases/generate-notes' \
     -f tag_name=v0.1.0 -f target_commitish=main --jq .body
   ```

3. ローカルの `main` を更新し、公開予定のタグと `herdr-plugin.toml` を照合します。例の `v0.3.0` は実際に公開するバージョンに置き換えてください。この手順ではタグや Release は作成しません。

   ```sh
   git switch main
   git pull --ff-only
   tag=v0.3.0
   go run ./scripts/check-release "$tag"
   ```

4. 一致を確認したら、同じシェルで対象のコミットにタグを付けて push します。

   ```sh
   git tag -a "$tag" -m "$tag"
   git push origin "refs/tags/$tag"
   ```

一致・不一致・値の欠落などのテストは `go test ./scripts/check-release` で実行できます。

タグを push すると、ワークフローはそのコミットの `herdr-plugin.toml` を読み、タグ `vX.Y.Z` と `version = "X.Y.Z"` を照合します。値が異なる場合や読み取れない場合は、公開を中止します。Release ワークフローの `version` ジョブでタグ名と診断を確認してください。

照合後にビルド、テスト、lint がすべて成功すると GitHub Release が公開されます。リリースノートには前回のリリース以降にマージした PR が載ります。[リリースの設定](../.github/workflows/release.yml)

## ボードの保存形式を更新する

`board.json` の `SchemaVersion` は現在 `1` です。バージョンのない旧形式は読み込み時に変換し、次にボードの更新が成功したときに保存します。旧形式の「定期 #番号」から予定番号を補い、保存済みの番号を優先します。

未対応の形式を検出すると書き込みを停止します。ファイルの番号を手で変更せず、ボード、スケジューラー、ワーカーを同じ対応版に更新してから開き直してください。

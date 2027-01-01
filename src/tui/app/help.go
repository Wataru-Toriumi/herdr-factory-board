package app

import (
	"fmt"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/features/review"
)

func (u *boardUI) help() {
	var text strings.Builder
	fmt.Fprintln(&text, "タスクを選んで v で詳細を表示。Enter で開始・担当ペインへ移動・結果表示。")
	fmt.Fprintln(&text, "タスク一覧で V（Shift+V）を押すとボードとリストを切り替えます。リストでは上下で選択、左右で工程を移動します。")
	fmt.Fprintln(&text, "タスク一覧で / を押すと、作業内容やカード番号で検索できます。")
	fmt.Fprintln(&text, "タスク一覧の w で全プロジェクトの設計承認待ち・実装レビュー待ちを確認します。Esc で元の一覧に戻ります。")
	fmt.Fprintln(&text, "手動タスクの詳細では e で未着手の本文を編集、y でカードを複製します。")
	fmt.Fprintln(&text, "カードの詳細で x を押すと、そのタスクをキャンセルします。定期実行の次回以降の予定は継続します。")
	fmt.Fprintln(&text, "失敗したカードの詳細で r を押すと、同じ担当・作業先で再試行します。")
	fmt.Fprintln(&text, "未着手の手動タスクの詳細で b を押すと、専用の Git Worktree とブランチを作成できます。タスク一覧の W で全プロジェクトの Worktree を確認・削除・復元できます。")
	fmt.Fprintln(&text, "手動タスクの詳細で c を押すと担当に相談できます。Ctrl+S で送信。設計・実装のレビューでは f で会話を作業に反映します。")
	fmt.Fprintln(&text, "手動タスクの詳細で d から設計。設計案を確認し、a で承認・実装、r でコメントして再設計。実装後はレビュー中のカードで結果を確認し、a で完了。")
	fmt.Fprintln(&text, review.Help)
	fmt.Fprintln(&text, "実装レビュー中は r で修正を依頼。承認後は u でレビュー中に戻せます。キャンセル済みの手動タスクは u で未着手に戻せます。")
	fmt.Fprintln(&text, "一覧の p で表示を絞り込みます。n で新規タスクのフォームを開きます。Ctrl+P で作業先を選択、本文は Enter で改行。「保存後の動作」で設計開始・直接実行を選んで確定。Ctrl+S は未着手で保存。未着手の手動タスクは詳細の p で作業先を変更できます。")
	fmt.Fprintln(&text, "一覧の Ctrl+G でワークスペース、タスク一覧の G で作業先の既定の担当を設定します。フォームの Ctrl+G でその1件の担当を切り替えます。未着手の手動カードや予定では、詳細画面の g で担当を変更できます。")
	fmt.Fprintln(&text, "コマンドはそのまま入力し、Enter で確定。Esc でキャンセル。")
	fmt.Fprintln(&text, "dir 絶対パス / add 作業内容 / daily HH:MM 作業内容 / every 15m 作業内容")
	fmt.Fprintln(&text, "start 番号 / open 番号 / result 番号 / recover 番号")
	fmt.Fprintln(&text, "archive で予定ごとに直近100件を残して退避。history 予定番号 で退避済みの一覧、result カード番号 で結果を表示。")
	fmt.Fprintln(&text, "scheduler / remove 定期番号")
	fmt.Fprintln(&text, "自動化タブは h で予定と実行履歴を切り替えます。履歴は Enter で担当ペイン・結果を開き、v で詳細を確認できます。")
	fmt.Fprintln(&text, "予定では n で毎日、i で間隔指定の登録フォームを開きます。t で時刻・間隔の変更、Enter で詳細、x で解除。")
	fmt.Fprintln(&text, "定期実行の起動待ちカードは対象の曜日・時間帯に限り start で起動できます。")
	fmt.Fprintln(&text, "予定の詳細で r →「今すぐ実行」を選ぶと、一時停止中や時間外でも実行できます。起動待ち・起動中・実行中のカードがある間は使えません。")
	fmt.Fprintln(&text, "予定の詳細で e を押すと設定を編集できます。実行内容は Enter で改行、Ctrl+S で保存します。変更は次に作成されるカードから反映されます。")
	fmt.Fprintln(&text, "予定の詳細で s を押すと、その予定を一時停止・再開します。休止中の回はスキップします。")
	fmt.Fprintln(&text, "\nワークスペース")
	for _, w := range u.spaces {
		label := w.Label
		if label == "" {
			label = w.ID
		}
		fmt.Fprintf(&text, "%s  %s\n", label, w.AgentStatus)
	}
	u.openDetail("操作方法", text.String(), 0, nil)
}

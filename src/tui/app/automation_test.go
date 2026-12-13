package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/command"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/terminal"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestPauseAndResumeOneScheduleFromDetail(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	now := time.Now()
	if err := s.Edit(func(b *board.State) error {
		for _, prompt := range []string{"休止する予定", "継続する予定"} {
			b.AddSchedule(schedule.Rule{Dir: s.Dir, Prompt: prompt, Interval: &schedule.Interval{Minutes: 15, NextRun: now}})
		}
		b.NewCard("既存の履歴", s.Dir, "定期 #1").ScheduleID = 1
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.refresh()
	u.key(tcell.NewEventKey(tcell.KeyBacktab, 0, 0))
	u.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	toggle := func() { u.key(tcell.NewEventKey(tcell.KeyRune, 's', 0)) }
	toggle()
	row, _ := u.schedules.GetItemText(0)
	if !strings.Contains(row, "一時停止中") || !strings.Contains(u.detail.GetText(false), "一時停止中") {
		t.Fatal("一覧と詳細に休止状態が表示されませんでした")
	}
	if err := s.Edit(func(b *board.State) error { b.RecordDueSchedules(now, nil); return nil }); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if !b.Schedules[0].Paused || len(b.Cards) != 2 || b.Cards[0].Prompt != "既存の履歴" || b.Cards[1].ScheduleID != 2 {
		t.Fatalf("休止中の予定と履歴 = %+v", b)
	}
	toggle()
	b, err = s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if b.Schedules[0].Paused || b.Schedules[0].Interval.NextRun.Before(now.Add(15*time.Minute)) || len(b.Cards) != 2 || strings.Contains(u.detail.GetText(false), "一時停止中") {
		t.Fatalf("再開後の予定と履歴 = %+v", b)
	}
}

func TestEditSchedulePromptFromDetail(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	nextRun := time.Now().UTC().Truncate(time.Second)
	if err := s.Edit(func(b *board.State) error {
		id := b.AddSchedule(schedule.Rule{Dir: s.Dir, Prompt: "前の内容", Interval: &schedule.Interval{Minutes: 15, NextRun: nextRun}})
		c := b.NewCard("前の内容", s.Dir, "定期 #1")
		c.ScheduleID, c.Status = id, board.Done
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "")
	u.refresh()
	press := func(key tcell.Key) { u.key(tcell.NewEventKey(key, 0, 0)) }
	edit := func() { u.key(tcell.NewEventKey(tcell.KeyRune, 'e', 0)) }
	press(tcell.KeyBacktab)
	press(tcell.KeyEnter)
	if !strings.Contains(u.hint.GetText(false), "e 予定を編集") {
		t.Fatal("予定の詳細に編集操作が表示されていません")
	}
	edit()
	if u.activePage() != "schedule-form" || schedulePromptField(u).GetText() != "前の内容" {
		t.Fatal("現在の実行内容を編集できません")
	}
	schedulePromptField(u).SetText("　 ", true)
	press(tcell.KeyCtrlS)
	if u.activePage() != "schedule-form" || !strings.Contains(u.notice.GetText(false), "実行内容を入力") {
		t.Fatal("空欄を保存できてしまいました")
	}
	schedulePromptField(u).SetText("取り消す内容", true)
	press(tcell.KeyEscape)
	edit()
	if schedulePromptField(u).GetText() != "前の内容" {
		t.Fatal("取り消した内容が残っています")
	}

	if err := s.Edit(func(b *board.State) error { b.Schedules[0].Prompt = "別ペインの内容"; return nil }); err != nil {
		t.Fatal(err)
	}
	schedulePromptField(u).SetText("競合する変更", true)
	press(tcell.KeyCtrlS)
	if u.activePage() != "schedule-conflict" || !strings.Contains(u.notice.GetText(false), "別のペイン") {
		t.Fatal("競合した編集を比較できません")
	}
	u.app.GetFocus().InputHandler()(tcell.NewEventKey(tcell.KeyRune, 'd', 0), nil)
	if u.activePage() != "schedule-form" || schedulePromptField(u).GetText() != "別ペインの内容" {
		t.Fatal("下書きの破棄後に最新の内容に戻りませんでした")
	}
	schedulePromptField(u).SetText("  新しい内容\n\n  追加の手順  ", true)
	press(tcell.KeyCtrlS)
	if u.activePage() != "detail" || u.app.GetFocus() != u.detail || !strings.Contains(u.detail.GetText(false), "新しい内容\n\n  追加の手順") {
		t.Fatal("保存後の詳細に変更が反映されませんでした")
	}
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	r := b.Schedules[0]
	if r.Prompt != "新しい内容\n\n  追加の手順" || r.Interval.Minutes != 15 || !r.Interval.NextRun.Equal(nextRun) || b.Cards[0].Prompt != "前の内容" {
		t.Fatalf("保存後の予定と履歴 = %+v, %+v", r, b.Cards)
	}
	b.RecordDueSchedules(nextRun, nil)
	if len(b.Cards) != 2 || b.Cards[1].Prompt != r.Prompt {
		t.Fatalf("次の実行カード = %+v", b.Cards)
	}
}

func TestScheduleFormPreservesPastedLines(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	u := newBoardUI(s, "true")
	u.workDir = s.Dir
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := terminal.SetScreen(u.app, screen); err != nil {
		t.Fatal(err)
	}
	key := func(k tcell.Key) { screen.PostEventWait(tcell.NewEventKey(k, 0, 0)) }
	typeText := func(text string) {
		for _, r := range text {
			screen.PostEventWait(tcell.NewEventKey(tcell.KeyRune, r, 0))
		}
	}
	go func() {
		key(tcell.KeyBacktab)
		typeText("i15m")
		key(tcell.KeyTab)
		typeText("確認する")
		key(tcell.KeyEnter)
		screen.PostEventWait(tcell.NewEventPaste(true))
		typeText("報告する")
		key(tcell.KeyEnter)
		key(tcell.KeyCtrlJ)
		key(tcell.KeyCtrlJ)
		typeText("  補足")
		screen.PostEventWait(tcell.NewEventPaste(false))
		// 曜日・開始・終了の各欄を空欄のまま保存ボタンへ移動する。
		for i := 0; i < 4; i++ {
			key(tcell.KeyTab)
		}
		key(tcell.KeyEnter)
		key(tcell.KeyCtrlC)
	}()
	if err := u.app.Run(); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Schedules) != 1 || b.Schedules[0].Prompt != "確認する\n報告する\n\n  補足" {
		t.Fatalf("フォームから保存した予定 = %+v", b.Schedules)
	}
}

func scheduleTimeField(u *boardUI) *tview.InputField {
	return u.scheduleForm.GetFormItem(0).(*tview.InputField)
}

func schedulePromptField(u *boardUI) *tview.TextArea {
	return u.scheduleForm.GetFormItemByLabel("実行内容").(*tview.TextArea)
}

func TestAutomationTabManagesDailySchedule(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	t.Setenv("HOME", s.Dir)
	u := newBoardUI(s, "true")
	press := func(key tcell.Key) { u.key(tcell.NewEventKey(key, 0, 0)) }
	typeKey := func(ch rune) { u.key(tcell.NewEventKey(tcell.KeyRune, ch, 0)) }

	press(tcell.KeyBacktab)
	typeKey('n')
	page, picker := u.pages.GetFrontPage()
	if page != "directory" {
		t.Fatal("初回の登録で作業先を選択できません")
	}
	picker.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, 0), func(p tview.Primitive) { u.app.SetFocus(p) })
	if u.activePage() != "schedule-form" || scheduleTimeField(u).GetLabel() != "毎日の時刻" {
		t.Fatal("作業先の選択後に定期実行を入力できません")
	}
	scheduleTimeField(u).SetText("09:00")
	schedulePromptField(u).SetText("テスト", true)
	press(tcell.KeyCtrlS)
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	r, ok := u.schedules.Selected()
	if !ok || r.Prompt != "テスト" || r.Dir != s.Dir || r.Time != "09:00" || len(b.Cards) != 0 {
		t.Fatalf("登録後のボード: %+v", b)
	}

	press(tcell.KeyEnter)
	if u.activePage() != "detail" {
		t.Fatal("予定の詳細を開けません")
	}
	press(tcell.KeyEscape)
	typeKey('x')
	press(tcell.KeyEscape)
	if u.activePage() != "automation" || u.schedules.GetItemCount() != 1 {
		t.Fatal("解除を取り消した後の一覧が不正です")
	}
	typeKey('x')
	press(tcell.KeyEnter)
	b, err = s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if u.schedules.GetItemCount() != 0 || len(b.Schedules) != 0 {
		t.Fatal("確定した予定を解除できません")
	}
	for _, page := range []string{"tasks", "agents", "reviews", "automation"} {
		press(tcell.KeyTab)
		if u.activePage() != page {
			t.Fatalf("タブ切替後のページ = %q, 期待値 = %q", u.activePage(), page)
		}
	}
}

func TestScheduleSelectionAfterAnotherPaneRemovesRule(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.Schedules = []schedule.Rule{{ID: 1}, {ID: 2}, {ID: 3}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.refresh()
	u.key(tcell.NewEventKey(tcell.KeyBacktab, 0, 0))
	u.schedules.SetCurrentItem(1)
	if _, err := command.Parse("remove 1").Run(s, "true", s.Dir); err != nil {
		t.Fatal(err)
	}
	u.refresh()
	if count := u.schedules.GetItemCount(); count != 2 {
		t.Fatalf("更新後の予定数 = %d", count)
	}
	u.key(tcell.NewEventKey(tcell.KeyRune, 'x', 0))
	if got := u.input.GetText(); got != "remove 2" {
		t.Fatalf("更新後の解除コマンド = %q", got)
	}
}

func TestAutomationTabIntervalShortcut(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.RegisterProject(s.Dir); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.refresh()
	u.key(tcell.NewEventKey(tcell.KeyBacktab, 0, 0))
	u.key(tcell.NewEventKey(tcell.KeyRune, 'i', 0))
	if u.activePage() != "schedule-form" || scheduleTimeField(u).GetLabel() != "実行間隔" {
		t.Fatal("間隔指定の入力を開始できません")
	}
	scheduleTimeField(u).SetText("5m")
	schedulePromptField(u).SetText("変更を確認する", true)
	u.key(tcell.NewEventKey(tcell.KeyCtrlS, 0, 0))
	if u.schedules.GetItemCount() != 1 {
		t.Fatal("登録した予定が表示されません")
	}
	text, _ := u.schedules.GetItemText(0)
	if text != "5分おき  変更を確認する" {
		t.Fatalf("一覧の予定: %s", text)
	}
}

func TestEditIntervalFromAutomationTab(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	original := time.Now().Add(time.Minute)
	if err := s.Edit(func(b *board.State) error {
		b.NextID = 3
		b.Cards = []board.Card{{ID: 3, Prompt: "履歴", Status: board.Done}}
		b.Schedules = []schedule.Rule{
			{ID: 1, Time: "09:00"},
			{ID: 2, Prompt: "差分の確認", Dir: s.Dir, Interval: &schedule.Interval{Minutes: 1, NextRun: original}},
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.refresh()
	press := func(key tcell.Key) { u.key(tcell.NewEventKey(key, 0, 0)) }
	edit := func() { u.key(tcell.NewEventKey(tcell.KeyRune, 't', 0)) }
	press(tcell.KeyBacktab)
	u.schedules.SetCurrentItem(1)
	edit()
	if u.input.GetText() != "1m" {
		t.Fatal("現在の間隔が入力欄にありません")
	}
	u.input.SetText("30m")
	press(tcell.KeyEscape)
	edit()
	if u.input.GetText() != "1m" {
		t.Fatal("キャンセルした変更が保存されました")
	}
	u.input.SetText("0m")
	press(tcell.KeyEnter)
	if u.activePage() != "input" || u.notice.GetText(false) == "" {
		t.Fatal("入力エラーを修正できません")
	}
	// 編集中に先頭の予定が消えても、保存対象は同じ番号の予定。
	if _, err := command.Parse("remove 1").Run(s, "true", s.Dir); err != nil {
		t.Fatal(err)
	}
	u.refresh()
	before := time.Now()
	u.input.SetText("15m")
	press(tcell.KeyEnter)
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Schedules) != 1 || len(b.Cards) != 1 || b.Cards[0].ID != 3 || b.NextID != 3 {
		t.Fatalf("更新後の履歴: %+v", b)
	}
	r := b.Schedules[0]
	if u.activePage() != "automation" || r.ID != 2 || r.Prompt != "差分の確認" || r.Dir != s.Dir || r.Interval.Minutes != 15 {
		t.Fatalf("更新後の予定: %+v", r)
	}
	if r.Interval.NextRun.Before(before.Add(15*time.Minute)) || r.Interval.NextRun.After(time.Now().Add(15*time.Minute)) || r.Due(original) {
		t.Fatalf("次回の実行時刻: %v", r.Interval.NextRun)
	}
	edit()
	press(tcell.KeyEnter)
	same, ok := u.schedules.Selected()
	if !ok || !same.Interval.NextRun.Equal(r.Interval.NextRun) {
		t.Fatal("同じ間隔で確定すると実行時刻がずれました")
	}
}

func TestTimingFromTaskDetail(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.NextID = 5
		b.Schedules = []schedule.Rule{{ID: 1, Time: "08:00"}, {ID: 2, Interval: &schedule.Interval{Minutes: 1}}}
		b.Cards = []board.Card{
			{ID: 3, Status: board.Done, Source: "定期 #2 2026-11-23 10:00", Result: "実行結果"},
			{ID: 4, Status: board.Running, ScheduleID: 2},
			{ID: 5, Status: board.Todo},
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.refresh()
	press := func(k tcell.Key) { u.key(tcell.NewEventKey(k, 0, 0)) }
	key := func(r rune) { u.key(tcell.NewEventKey(tcell.KeyRune, r, 0)) }
	// 一覧の選択とは異なるカードを、番号指定で開く。
	u.execute("result 3")
	key('t')
	if u.activePage() != "input" || u.input.GetText() != "1m" {
		t.Fatal("古いカードの履歴から元の予定を選べません")
	}
	u.input.SetText("15m")
	press(tcell.KeyEnter)
	if text := u.detail.GetText(false); u.activePage() != "detail" || !strings.Contains(text, "15分おき") || !strings.Contains(text, "実行結果") {
		t.Fatalf("保存後のタスク詳細: %s", text)
	}
	press(tcell.KeyEscape)
	press(tcell.KeyBacktab)
	key('h')
	key('v')
	key('t')
	u.input.SetText("30m")
	press(tcell.KeyEscape)
	if text := u.detail.GetText(false); u.activePage() != "detail" || !strings.Contains(text, "#4") || !strings.Contains(text, "15分おき") {
		t.Fatalf("取り消し後のタスク詳細: %s", text)
	}
	if _, err := command.Parse("remove 2").Run(s, "true", s.Dir); err != nil {
		t.Fatal(err)
	}
	u.refresh()
	key('t')
	if u.activePage() != "detail" || !strings.Contains(u.detail.GetText(false), "解除済み") {
		t.Fatal("解除済みの予定が編集対象になりました")
	}
	if hint := u.hint.GetText(false); !strings.Contains(hint, "x キャンセル") || strings.Contains(hint, "t 定期実行の設定変更") {
		t.Fatalf("予定解除後の実行中カードの操作案内: %s", hint)
	}
	key('x')
	if u.detail.Card().Status != board.Canceled || strings.Contains(u.hint.GetText(false), "x キャンセル") {
		t.Fatal("予定解除後のカードにキャンセルが反映されませんでした")
	}
	u.execute("result 5")
	key('t')
	if u.activePage() != "detail" || strings.Contains(u.hint.GetText(false), "設定変更") {
		t.Fatal("手動タスクに定期実行の編集操作が表示されました")
	}

	press(tcell.KeyEscape)
	key('h')
	press(tcell.KeyEnter)
	key('t')
	if u.input.GetText() != "08:00" {
		t.Fatal("自動化タブの詳細から時刻を編集できません")
	}
	u.input.SetText(" 10:30 ")
	press(tcell.KeyEnter)
	daily, ok := u.schedules.ByID(1)
	if !ok || daily.Time != "10:30" || daily.Interval != nil || u.activePage() != "detail" {
		t.Fatalf("時刻変更後の毎日の予定: %+v", daily)
	}
}

func TestTimingConflictReloadsCurrentSetting(t *testing.T) {
	for _, tc := range []struct {
		name                string
		rule                schedule.Rule
		newValue, nextValue string
	}{
		{"毎日", schedule.Rule{Time: "09:00"}, "10:30", "11:00"},
		{"間隔", schedule.Rule{Interval: &schedule.Interval{Minutes: 15}}, "30m", "45m"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := store.Store{Dir: t.TempDir()}
			if err := s.Edit(func(b *board.State) error { b.AddSchedule(tc.rule); return nil }); err != nil {
				t.Fatal(err)
			}
			left, right := newBoardUI(s, "true"), newBoardUI(s, "true")
			for _, u := range []*boardUI{left, right} {
				u.refresh()
				u.key(tcell.NewEventKey(tcell.KeyBacktab, 0, 0))
				u.key(tcell.NewEventKey(tcell.KeyRune, 't', 0))
			}
			enter := tcell.NewEventKey(tcell.KeyEnter, 0, 0)
			right.input.SetText(tc.newValue)
			right.key(enter)
			left.key(enter)
			b, err := s.Read()
			if err != nil || b.Schedules[0].TimingValue() != tc.newValue {
				t.Fatalf("競合後の保存内容: %+v, %v", b, err)
			}
			if left.activePage() != "input" || left.input.GetText() != tc.newValue || !strings.Contains(left.notice.GetText(false), "別のペイン") {
				t.Fatalf("競合後の入力欄 = %q, 通知 = %q", left.input.GetText(), left.notice.GetText(false))
			}
			// 実行履歴だけが更新されても、最新の設定を見てやり直した編集は保存できる。
			if err := s.Edit(func(b *board.State) error {
				r := &b.Schedules[0]
				if r.Interval != nil {
					r.Interval.NextRun = r.Interval.NextRun.Add(time.Hour)
				} else {
					r.LastDate = time.Now().Format("2006-01-02")
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			left.input.SetText(tc.nextValue)
			left.key(enter)
			b, err = s.Read()
			if err != nil || b.Schedules[0].TimingValue() != tc.nextValue || left.activePage() != "automation" {
				t.Fatalf("競合解消後の保存: %+v, %v", b, err)
			}
		})
	}
}

func TestScheduleFormCreatesAndEditsWindow(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	u := newBoardUI(s, "true")
	u.workDir = s.Dir
	u.refresh()
	key := func(k tcell.Key, r rune) { u.key(tcell.NewEventKey(k, r, 0)) }
	field := func(label string) *tview.InputField {
		return u.scheduleForm.GetFormItemByLabel(label).(*tview.InputField)
	}
	key(tcell.KeyBacktab, 0)
	key(tcell.KeyRune, 'i')
	scheduleTimeField(u).SetText("15m")
	schedulePromptField(u).SetText("確認する", true)
	field("実行曜日").SetText("平日")
	field("開始時刻").SetText("09:00")
	key(tcell.KeyCtrlS, 0)
	if u.activePage() != "schedule-form" || !strings.Contains(u.notice.GetText(false), "終了") {
		t.Fatal("未入力の終了時刻が保存されました")
	}
	field("終了時刻").SetText("18:00")
	key(tcell.KeyCtrlS, 0)
	key(tcell.KeyEnter, 0)
	if !strings.Contains(u.detail.GetText(false), "平日 09:00〜18:00") {
		t.Fatal(u.detail.GetText(false))
	}
	key(tcell.KeyRune, 'e')
	if field("実行曜日").GetText() != "月火水木金" || field("終了時刻").GetText() != "18:00" {
		t.Fatal("保存した条件を読み込めません")
	}
	field("実行曜日").SetText("月水金")
	field("開始時刻").SetText("")
	field("終了時刻").SetText("")
	key(tcell.KeyCtrlS, 0)
	b, err := s.Read()
	if err != nil || len(b.Schedules) != 1 || b.Schedules[0].Window != (schedule.Window{Days: "月水金"}) {
		t.Fatalf("変更後の条件 = %+v, %v", b, err)
	}
}

func TestNextOccurrenceInScheduleListAndDetail(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	// 次の金曜日の時間帯終了後から、月曜の最初の回を求める。
	now := time.Now()
	friday := time.Date(now.Year(), now.Month(), now.Day()+7+int(time.Friday-now.Weekday()), 20, 7, 0, 0, time.Local)
	if err := s.Edit(func(b *board.State) error {
		for _, minutes := range []int64{15, 7 * 24 * 60} {
			b.AddSchedule(schedule.Rule{
				Dir: s.Dir, Prompt: "動作確認",
				Window:   schedule.Window{Days: "月火水木金", From: "09:00", Until: "18:00"},
				Interval: &schedule.Interval{Minutes: minutes, NextRun: friday},
			})
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.refresh()
	press := func(k tcell.Key) { u.key(tcell.NewEventKey(k, 0, 0)) }
	press(tcell.KeyBacktab)
	for i, want := range []string{"次回 " + friday.AddDate(0, 0, 3).Format("2006-01-02") + " 09:07", "実行機会なし"} {
		u.schedules.SetCurrentItem(i)
		_, label := u.schedules.GetItemText(i)
		press(tcell.KeyEnter)
		detail := u.detail.GetText(false)
		if !strings.Contains(label, want) || !strings.Contains(detail, want) {
			t.Fatalf("一覧 = %q, 詳細 = %q, 期待値 = %q", label, detail, want)
		}
		press(tcell.KeyEscape)
	}
}

func TestScheduleFormRejectsUnreachableWeekday(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	u := newBoardUI(s, "true")
	u.workDir = s.Dir
	press := func(k tcell.Key) { u.key(tcell.NewEventKey(k, 0, 0)) }
	key := func(ch rune) { u.key(tcell.NewEventKey(tcell.KeyRune, ch, 0)) }
	press(tcell.KeyBacktab)
	key('i')
	scheduleTimeField(u).SetText("168h")
	schedulePromptField(u).SetText("元の依頼", true)
	setDays := func(days string) {
		u.scheduleForm.GetFormItemByLabel("実行曜日").(*tview.InputField).SetText(days)
	}
	unreachable := string([]rune("日月火水木金土")[(time.Now().Weekday()+3)%7])
	reject := func() {
		t.Helper()
		setDays(unreachable)
		press(tcell.KeyCtrlS)
		if u.activePage() != "schedule-form" || !strings.Contains(u.notice.GetText(false), "実行曜日") {
			t.Fatalf("入力エラー後の画面 = %s, 案内 = %q", u.activePage(), u.notice.GetText(false))
		}
	}
	reject()
	if b, err := s.Read(); err != nil || len(b.Schedules) != 0 {
		t.Fatalf("登録失敗後の予定 = %+v, %v", b.Schedules, err)
	}
	setDays("")
	press(tcell.KeyCtrlS)
	press(tcell.KeyEnter)
	key('e')
	schedulePromptField(u).SetText("編集中の依頼", true)
	reject()
	b, err := s.Read()
	if err != nil || len(b.Schedules) != 1 || b.Schedules[0].Days != "" || b.Schedules[0].Prompt != "元の依頼" {
		t.Fatalf("編集失敗後の予定 = %+v, %v", b.Schedules, err)
	}
}

func TestRunScheduleNowFromDetail(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	next := time.Now().UTC().Truncate(time.Second).Add(time.Hour)
	if err := s.Edit(func(b *board.State) error {
		b.AddSchedule(schedule.Rule{Dir: s.Dir, Prompt: "試す", Agent: board.Claude, Paused: true, Interval: &schedule.Interval{Minutes: 15, NextRun: next}})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.refresh()
	u.key(tcell.NewEventKey(tcell.KeyBacktab, 0, 0))
	u.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	run := func(confirm bool) {
		t.Helper()
		u.key(tcell.NewEventKey(tcell.KeyRune, 'r', 0))
		name, dialog := u.pages.GetFrontPage()
		if name != "run-now" {
			t.Fatalf("確認画面: %s", name)
		}
		press := func(k tcell.Key) {
			event := u.key(tcell.NewEventKey(k, 0, 0))
			dialog.InputHandler()(event, func(p tview.Primitive) { u.app.SetFocus(p) })
		}
		if confirm {
			press(tcell.KeyRight)
		}
		press(tcell.KeyEnter)
	}
	run(false)
	if len(u.board.state.Cards) != 0 {
		t.Fatal("取り消した予定が実行されました")
	}
	run(true)
	run(true)
	b, err := s.Read()
	if err != nil || len(b.Cards) != 1 {
		t.Fatalf("手動実行: %+v, %v", b, err)
	}
	c := b.Cards[0]
	if c.ScheduleID != 1 || !strings.Contains(c.Source, "手動実行") || c.Prompt != "試す" || c.Dir != s.Dir || c.Agent != board.Claude || c.Status != board.Starting {
		t.Fatalf("履歴: %+v", c)
	}
	if !b.Schedules[0].Paused || !b.Schedules[0].Interval.NextRun.Equal(next) {
		t.Fatal("予定が変更されました")
	}
}

func TestScheduleDraftSurvivesRepeatedConflicts(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.AddSchedule(schedule.Rule{Prompt: "元", Dir: s.Dir, Agent: board.Codex, Time: "09:00"})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.refresh()
	u.key(tcell.NewEventKey(tcell.KeyBacktab, 0, 0))
	u.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	u.key(tcell.NewEventKey(tcell.KeyRune, 'e', 0))
	const draft = "下書き\n\n  手順"
	schedulePromptField(u).SetText(draft, true)
	scheduleTimeField(u).SetText("10:30")
	u.key(tcell.NewEventKey(tcell.KeyCtrlG, 0, 0))
	field := func(label string) *tview.InputField {
		return u.scheduleForm.GetFormItemByLabel(label).(*tview.InputField)
	}
	field("実行曜日").SetText("平日")
	field("開始時刻").SetText("09:00")
	field("終了時刻").SetText("18:00")
	save := func() { u.key(tcell.NewEventKey(tcell.KeyCtrlS, 0, 0)) }
	conflict := func(prompt string) {
		t.Helper()
		if err := s.Edit(func(b *board.State) error { b.Schedules[0].Prompt = prompt; return nil }); err != nil {
			t.Fatal(err)
		}
		save()
		view, ok := u.app.GetFocus().(*tview.TextView)
		if !ok || u.activePage() != "schedule-conflict" || !strings.Contains(view.GetText(false), draft) || !strings.Contains(view.GetText(false), prompt) {
			t.Fatal("保存内容と下書きを比較できません")
		}
	}
	conflict("別の内容")
	u.app.GetFocus().InputHandler()(tcell.NewEventKey(tcell.KeyEscape, 0, 0), nil)
	if schedulePromptField(u).GetText() != draft {
		t.Fatal("取消で下書きが消えました")
	}
	save()
	reapply := func() {
		u.app.GetFocus().InputHandler()(tcell.NewEventKey(tcell.KeyRune, 'r', 0), nil)
		if u.activePage() != "schedule-form" || schedulePromptField(u).GetText() != draft || scheduleTimeField(u).GetText() != "10:30" || field("実行曜日").GetText() != "平日" || field("開始時刻").GetText() != "09:00" || field("終了時刻").GetText() != "18:00" {
			t.Fatal("再適用後の下書きが異なります")
		}
	}
	reapply()
	conflict("さらに更新")
	reapply()
	b, err := s.Read()
	if err != nil || b.Schedules[0].Prompt != "さらに更新" {
		t.Fatal("再適用だけで保存されました")
	}
	save()
	b, err = s.Read()
	if err != nil || b.Schedules[0].Prompt != draft || b.Schedules[0].Agent != board.Claude || b.Schedules[0].Time != "10:30" {
		t.Fatalf("再保存後の設定 = %+v, %v", b.Schedules, err)
	}
}

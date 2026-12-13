package app

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/herdr"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/features/taskboard"
	"github.com/gdamore/tcell/v2"
)

func TestRefreshSkipsUnchangedLists(t *testing.T) {
	u := newBoardUI(store.Store{Dir: t.TempDir()}, "true")
	now := time.Now().Truncate(time.Minute)
	b := boardSnapshot{readAt: now, state: board.State{
		Cards: []board.Card{
			{ID: 1, Dir: "/api", Status: board.Todo},
			{ID: 2, Dir: "/web", Status: board.Todo},
			{ID: 3, Dir: "/api", Status: board.Done, ScheduleID: 4},
		},
		Schedules: []schedule.Rule{{ID: 4, Dir: "/api", Time: "08:00"}},
	}}
	apply := func() bool { return u.applyRefresh(b, sessionSnapshot{}) }
	if !apply() {
		t.Fatal("初回表示が省略されました")
	}
	u.tasks.List(taskboard.Todo).SetCurrentItem(1)
	focus := u.app.GetFocus()
	b.state.Cards = slices.Clone(b.state.Cards)
	b.state.Schedules = slices.Clone(b.state.Schedules)
	b.readAt = now.Add(2 * time.Second)
	if apply() {
		t.Fatal("変化のない一覧が再描画されます")
	}
	if c, ok := u.tasks.SelectedCard(); !ok || c.ID != 2 || u.app.GetFocus() != focus {
		t.Fatal("選択が移動しました")
	}
	b.state.Cards = slices.Clone(b.state.Cards)
	b.state.Cards[2].Result = "更新後"
	apply()
	if u.history.List(taskboard.Done).GetItemCount() != 0 {
		t.Fatal("非表示の履歴が組み立てられました")
	}
	u.key(tcell.NewEventKey(tcell.KeyBacktab, 0, 0))
	b.active = true
	if !apply() || !strings.Contains(u.schedules.GetTitle(), "稼働中") {
		t.Fatal("スケジューラーの状態が更新されません")
	}
	b.readAt = now.Add(time.Minute)
	if !apply() {
		t.Fatal("分が変わっても次回予定が再評価されません")
	}
	u.key(tcell.NewEventKey(tcell.KeyRune, 'h', 0))
	if rows := u.history.List(taskboard.Done).Rows(); len(rows) != 1 || rows[0].Card.Result != "更新後" {
		t.Fatalf("履歴: %+v", rows)
	}
	u.workDir = "/web"
	if !apply() || u.history.List(taskboard.Done).GetItemCount() != 0 {
		t.Fatal("作業先による絞り込みが反映されません")
	}
	b.state.Cards = slices.Clone(b.state.Cards)
	b.state.Cards[1].Status = board.Running
	apply()
	u.key(tcell.NewEventKey(tcell.KeyTab, 0, 0))
	if c, ok := u.tasks.SelectedCard(); !ok || c.ID != 2 || c.Status != board.Running || u.tasks.Lane() != taskboard.Work {
		t.Fatalf("復帰後の選択: %+v", c)
	}
}

func TestRefreshUpdatesStatusWithoutLosingInput(t *testing.T) {
	u := newBoardUI(store.Store{Dir: t.TempDir()}, "true")
	b := boardSnapshot{readAt: time.Now()}
	u.applyRefresh(b, sessionSnapshot{})
	u.newTaskForm()
	u.taskForm.Prompt.SetText("下書き", true)
	focus := u.app.GetFocus()
	session := sessionSnapshot{panes: []herdr.Pane{{ID: "p1", Agent: "codex", Status: "blocked"}}}
	if !u.applyRefresh(b, session) || !strings.Contains(u.header.GetText(false), "入力待ち 1件") {
		t.Fatal("エージェントの状態が更新されません")
	}
	if u.applyRefresh(b, session) {
		t.Fatal("同じペイン情報で再描画されました")
	}
	if u.app.GetFocus() != focus || u.taskForm.Prompt.GetText() != "下書き" {
		t.Fatal("入力状態が変わりました")
	}
}

func TestRefreshElapsedTimeWithoutBoardChange(t *testing.T) {
	u := newBoardUI(store.Store{Dir: t.TempDir()}, "true")
	c := board.Card{ID: 1, Status: board.Running, StartedAt: time.Now().Add(-time.Minute)}
	b := boardSnapshot{readAt: time.Now(), state: board.State{Cards: []board.Card{c}}}
	u.applyRefresh(b, sessionSnapshot{})
	u.openDetail("詳細", "更新前", 0, &c)
	if !u.applyRefresh(b, sessionSnapshot{}) || !strings.Contains(u.detail.GetText(false), "経過時間") {
		t.Fatal("経過時間が更新されません")
	}
}

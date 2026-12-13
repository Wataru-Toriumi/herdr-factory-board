package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/features/taskboard"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/terminal"
	"github.com/gdamore/tcell/v2"
)

func TestBoardResizeRoundTrip(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.NewCard("資料作成", "/案件", "")
		b.NewCard("検索改善", "/案件", "")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "")
	u.voiceHelper = ""
	u.refresh()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := terminal.SetScreen(u.app, screen); err != nil {
		t.Fatal(err)
	}

	// 送ったキーの処理後に描画されたフレームを待つ。リサイズの再描画とは区別する。
	drawn := make(chan struct{}, 1)
	keyPending := false
	u.app.SetInputCapture(func(key *tcell.EventKey) *tcell.EventKey {
		keyPending = true
		return u.key(key)
	})
	u.app.SetAfterDrawFunc(func(tcell.Screen) {
		if keyPending {
			keyPending = false
			drawn <- struct{}{}
		}
	})
	done := make(chan error, 1)
	go func() { done <- u.app.Run() }()
	defer func() {
		u.app.Stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	send := func(key tcell.Key, r rune) {
		t.Helper()
		if err := screen.PostEvent(tcell.NewEventKey(key, r, 0)); err != nil {
			t.Fatal(err)
		}
		select {
		case <-drawn:
			// AfterDraw の後の Screen.Show まで完了させる。
			u.app.QueueUpdate(func() {})
		case <-time.After(3 * time.Second):
			t.Fatalf("キー入力後の描画待ち: %v %q", key, r)
		}
	}
	press := func(key tcell.Key) { send(key, 0) }
	typeText := func(text string) {
		for _, r := range text {
			send(tcell.KeyRune, r)
		}
	}
	resize := func(width, height int) {
		u.app.QueueUpdateDraw(func() { screen.SetSize(width, height) })
	}
	checkScreen := func(page string, labels ...string) {
		t.Helper()
		text := simulationText(screen)
		if u.activePage() != page {
			t.Fatalf("画面 = %s, 期待値 = %s: %s", u.activePage(), page, text)
		}
		for _, label := range labels {
			if !strings.Contains(text, label) {
				t.Fatalf("%q がありません: %s", label, text)
			}
		}
	}
	checkSelection := func(lane, columns int) {
		t.Helper()
		c, ok := u.tasks.SelectedCard()
		if !ok || c.ID != 2 || u.tasks.Lane() != lane || u.tasks.GetItemCount() != columns || !u.tasks.List(lane).HasFocus() {
			t.Fatalf("選択 #%d、列 %d、表示列数 %d、フォーカス %T", c.ID, u.tasks.Lane(), u.tasks.GetItemCount(), u.app.GetFocus())
		}
	}
	update := func(status string) {
		t.Helper()
		if err := s.EditCard(2, func(c *board.Card) error { c.Status = status; return nil }); err != nil {
			t.Fatal(err)
		}
		snapshot := readBoard(s)
		u.app.QueueUpdateDraw(func() { u.applyRefresh(snapshot, sessionSnapshot{}) })
	}

	resize(160, 32)
	press(tcell.KeyDown)
	checkSelection(taskboard.Todo, taskboard.LaneCount)
	checkScreen("tasks", "未着手", "設計中", "検索改善", "v 詳細", "Tab 切替")
	resize(52, 22)
	checkSelection(taskboard.Todo, 1)
	checkScreen("tasks", "検索改善", "v 詳細")
	typeText("v")
	resize(160, 32)
	update(board.Running)
	checkScreen("detail", "カードの詳細", "検索改善", "Esc 戻る")
	if !u.detail.HasFocus() || u.detail.Card().ID != 2 {
		t.Fatal("更新中に詳細の選択が変わりました")
	}
	press(tcell.KeyEscape)
	checkSelection(taskboard.Work, taskboard.LaneCount)
	press(tcell.KeyTab)
	checkScreen("agents", "エージェント", "Enter ペインへ")
	press(tcell.KeyBacktab)
	checkSelection(taskboard.Work, taskboard.LaneCount)

	typeText("n日本語")
	press(tcell.KeyEnter)
	typeText("二行目")
	resize(52, 22)
	update(board.Done)
	checkScreen("task-form", "新規タスク", "日本語", "二行目", "Enter 改行")
	resize(160, 32)
	typeText("続き")
	if !u.taskForm.Prompt.HasFocus() || u.taskForm.Prompt.GetText() != "日本語\n二行目続き" {
		t.Fatalf("入力欄の復帰: %q", u.taskForm.Prompt.GetText())
	}
	press(tcell.KeyEscape)
	checkSelection(taskboard.Done, taskboard.LaneCount)
	press(tcell.KeyCtrlG)
	press(tcell.KeyRight)
	resize(52, 22)
	checkScreen("default-agent", "担当を選択", "Esc 取消")
	press(tcell.KeyEscape)
	checkSelection(taskboard.Done, 1)
	checkScreen("tasks", "完了", "検索改善", "v 詳細")
}

func simulationText(screen tcell.SimulationScreen) string {
	width, height := screen.Size()
	var text strings.Builder
	for y := 0; y < height; y++ {
		text.WriteByte('\n')
		for x := 0; x < width; {
			r, combining, _, cells := screen.GetContent(x, y)
			text.WriteRune(r)
			text.WriteString(string(combining))
			// 全角文字の後半セルには描画前の罫線などが残る。
			x += max(1, cells)
		}
	}
	return text.String()
}

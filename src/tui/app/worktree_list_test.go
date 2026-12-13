package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestWorktreeListAcrossProjects(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.NewCard("専用なし", s.Dir, "")
		c := b.NewCard("完了したタスク", s.Dir+"/removed", "")
		c.Status = board.Done
		c.Worktree = &board.Worktree{Branch: "feature", Root: s.Dir + "/worktree"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.workDir = s.Dir
	u.app.SetScreen(tcell.NewSimulationScreen("UTF-8"))
	done := make(chan error, 1)
	go func() { done <- u.app.Run() }()
	defer func() {
		u.app.Stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	u.app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, 'W', 0))
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		var ready bool
		u.app.QueueUpdate(func() {
			list, ok := u.pages.GetPage("worktrees").(*tview.List)
			if !ok || list.GetItemCount() != 1 {
				return
			}
			first, second := list.GetItemText(0)
			ready = strings.Contains(first, "完了したタスク") && strings.Contains(second, "feature")
		})
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("別プロジェクトの完了カードを確認できません")
		}
	}
	for _, step := range []struct {
		key  tcell.Key
		page string
	}{{tcell.KeyEnter, "worktree-confirm"}, {tcell.KeyEscape, "worktrees"}, {tcell.KeyEscape, "tasks"}} {
		u.app.QueueEvent(tcell.NewEventKey(step.key, 0, 0))
		for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			var page string
			u.app.QueueUpdate(func() { page = u.activePage() })
			if page == step.page {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("画面 = %s, 期待値 = %s", page, step.page)
			}
		}
	}
}

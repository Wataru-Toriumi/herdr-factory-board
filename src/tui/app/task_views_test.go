package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/gdamore/tcell/v2"
)

func TestTaskViewRoundTrip(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.NewCard("対象外", "/web", "")
		b.NewCard("検索結果の並び順を修正", "/api", "")
		b.NewCard("検索結果の件数を修正\n一覧と揃える", "/api", "")
		b.Cards[2].Agent = board.Claude
		b.Cards[2].Worktree = &board.Worktree{Dir: "/worktree/api"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.workDir = "/api"
	u.refresh()
	screen := tcell.NewSimulationScreen("UTF-8")
	u.app.SetScreen(screen)
	defer screen.Fini()
	screen.SetSize(119, 24)
	check := func(list bool, id int, labels ...string) {
		t.Helper()
		u.app.ForceDraw()
		text := simulationText(screen)
		c, ok := u.tasks.SelectedCard()
		if !ok || c.ID != id || u.tasks.ListView() != list || u.workDir != "/api" || !u.tasks.HasFocus() || strings.Contains(text, "対象外") {
			t.Fatalf("ビューまたは選択が不一致: %s", text)
		}
		for _, want := range labels {
			if !strings.Contains(text, want) {
				t.Fatalf("%s がありません: %s", want, text)
			}
		}
	}
	key := func(k tcell.Key, r rune) {
		if event := u.key(tcell.NewEventKey(k, r, 0)); event != nil {
			u.app.GetFocus().InputHandler()(event, nil)
		}
	}
	toggle := func() { key(tcell.KeyRune, 'V') }
	check(false, 2, "検索結果の並び順を修正", "Enter 直接実行", "V 表示切替")
	key(tcell.KeyDown, 0)
	check(false, 3, "検索結果の件数を修正…", "Claude Code", "/worktree/api")
	toggle()
	check(true, 3, "依頼内容", "一覧と揃える", "Claude Code", "/worktree/api")
	if !newBoardUI(s, "true").tasks.ListView() || newBoardUI(store.Store{Dir: t.TempDir()}, "true").tasks.ListView() {
		t.Fatal("表示設定がワークスペースごとに復元されません")
	}
	key(tcell.KeyUp, 0)
	key(tcell.KeyRune, 'v')
	if u.activePage() != "detail" || u.detail.Card().ID != 2 {
		t.Fatal("リストで選んだ詳細が開きません")
	}
	key(tcell.KeyEscape, 0)
	key(tcell.KeyTab, 0)
	key(tcell.KeyBacktab, 0)
	check(true, 2, "検索結果の並び順を修正", "Enter 直接実行")
	if err := s.EditCard(2, func(c *board.Card) error {
		c.Status, c.Phase, c.Design = board.AwaitingDesignReview, board.DesignPhase, "保存した設計案"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u.refresh()
	for _, width := range []int{80, 119, 160, 52, 80} {
		screen.SetSize(width, 24)
		check(true, 2, "保存した設計案", "要承認", "Enter / v 詳細")
	}
	toggle()
	check(false, 2, "設計完了", "要承認", "Enter / v 詳細")
	if newBoardUI(s, "true").tasks.ListView() {
		t.Fatal("ボード表示に戻りません")
	}
	key(tcell.KeyRight, 0)
	u.notice.SetText("通知は保持")
	u.app.ForceDraw()
	if text := simulationText(screen); strings.Contains(text, "Enter ") || !strings.Contains(text, "通知は保持") {
		t.Fatal(text)
	}
	toggle()
	check(true, 3, "通知は保持")
	u.workDir = "/empty"
	u.refresh()
	u.app.ForceDraw()
	if text := simulationText(screen); strings.Contains(text, "Enter ") || strings.Contains(text, "検索結果") || !strings.Contains(text, "タスクがありません") {
		t.Fatal(text)
	}
}

func TestTaskViewPreviewAndNavigation(t *testing.T) {
	u := newBoardUI(store.Store{Dir: t.TempDir()}, "true")
	screen := tcell.NewSimulationScreen("UTF-8")
	u.app.SetScreen(screen)
	defer screen.Fini()
	screen.SetSize(80, 20)
	b := boardSnapshot{readAt: time.Now(), state: board.State{Cards: []board.Card{
		{ID: 1, Status: board.Failed, Result: "権限エラー", Prompt: strings.Repeat("確認", 200)},
		{ID: 2, Status: board.Running, StartedAt: time.Now().Add(-time.Minute), Prompt: "処理中"},
		{ID: 3, Status: board.AwaitingResultReview, Result: "修正を確認済み", Prompt: "レビュー対象"},
	}}}
	if err := u.store.Edit(func(state *board.State) error { *state = b.state; return nil }); err != nil {
		t.Fatal(err)
	}
	u.applyRefresh(b, sessionSnapshot{})
	u.key(tcell.NewEventKey(tcell.KeyRune, 'V', 0))
	check := func(id int, labels ...string) {
		t.Helper()
		u.app.ForceDraw()
		text := simulationText(screen)
		c, ok := u.tasks.SelectedCard()
		if !ok || c.ID != id || strings.Count(text, "▌") != 1 {
			t.Fatal(text)
		}
		for _, label := range labels {
			if !strings.Contains(text, label) {
				t.Fatalf("%s がありません: %s", label, text)
			}
		}
	}
	check(2, "経過時間", "Enter 担当ペインへ")
	if !u.applyRefresh(b, sessionSnapshot{}) {
		t.Fatal("表示中の経過時間が更新されません")
	}
	u.key(tcell.NewEventKey(tcell.KeyDown, 0, 0))
	check(3, "実装結果", "修正を確認済み", "Enter / v 詳細")
	if u.applyRefresh(b, sessionSnapshot{}) {
		t.Fatal("非表示の経過時間で再描画されます")
	}
	u.key(tcell.NewEventKey(tcell.KeyRight, 0, 0))
	check(1, "権限エラー", "…")
	u.key(tcell.NewEventKey(tcell.KeyUp, 0, 0))
	check(3, "修正を確認済み")
	u.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	if u.activePage() != "detail" || u.detail.Card().ID != 3 {
		t.Fatal("実装結果の詳細が開きません")
	}
}

func TestTaskViewPreferenceSaveFailure(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	u := newBoardUI(s, "true")
	if err := os.Mkdir(filepath.Join(s.Dir, "task-view"), 0700); err != nil {
		t.Fatal(err)
	}
	u.key(tcell.NewEventKey(tcell.KeyRune, 'V', 0))
	if !u.tasks.ListView() || !strings.Contains(u.notice.GetText(false), "保存できません") {
		t.Fatal("保存失敗後も表示を切り替え、失敗を案内してください")
	}
}

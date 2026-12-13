package app

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/gdamore/tcell/v2"
)

func pendingReviewUI(t *testing.T, cards ...board.Card) *boardUI {
	t.Helper()
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.NewCard("元のタスク", "/current", "")
		b.Cards = append(b.Cards, cards...)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.workDir = "/current"
	u.refresh()
	return u
}

func checkOriginalTasks(t *testing.T, u *boardUI) {
	t.Helper()
	c, ok := u.tasks.SelectedCard()
	if u.activePage() != "tasks" || u.workDir != "/current" || !ok || c.ID != 1 || !u.tasks.HasFocus() {
		t.Fatalf("元の一覧に戻っていません: %s %s %+v", u.activePage(), u.workDir, c)
	}
}

func TestPendingReviewsExcludeRunHistory(t *testing.T) {
	u := pendingReviewUI(t,
		board.Card{ID: 2, Source: "定期 #1", Status: board.AwaitingDesignReview, Phase: board.DesignPhase, Design: "案"},
		board.Card{ID: 3, ScheduleID: 1, Status: board.AwaitingResultReview, Phase: board.ImplementationPhase},
		board.Card{ID: 4, Status: board.Done, Phase: board.ImplementationPhase},
	)
	u.key(tcell.NewEventKey(tcell.KeyRune, 'w', 0))
	checkOriginalTasks(t, u)
	if !strings.Contains(u.notice.GetText(false), "承認待ちのタスクはありません") {
		t.Fatal(u.notice.GetText(false))
	}
}

func TestPendingReviewOpensSingleCardAndApproves(t *testing.T) {
	u := pendingReviewUI(t, board.Card{ID: 2, Dir: "/api", Status: board.AwaitingResultReview, Phase: board.ImplementationPhase, Result: "修正済み"})
	u.key(tcell.NewEventKey(tcell.KeyRune, 'w', 0))
	if c := u.detail.Card(); u.activePage() != "detail" || c == nil || c.ID != 2 || !strings.Contains(u.context.GetText(false), "/api") {
		t.Fatalf("別プロジェクトの詳細: %+v %s", c, u.context.GetText(false))
	}
	u.key(tcell.NewEventKey(tcell.KeyRune, 'a', 0))
	if c := u.detail.Card(); c.Status != board.Done {
		t.Fatalf("実装を承認できません: %+v", c)
	}
	u.key(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
	checkOriginalTasks(t, u)
}

func TestPendingReviewsSelectAndRequestChanges(t *testing.T) {
	u := pendingReviewUI(t,
		board.Card{ID: 2, Dir: "/a/web", Prompt: "検索を追加", Status: board.AwaitingResultReview, Phase: board.ImplementationPhase},
		board.Card{ID: 3, Dir: "/b/web", Prompt: "通知を追加", Status: board.AwaitingDesignReview, Phase: board.DesignPhase, Design: "案"},
	)
	open := func() { u.key(tcell.NewEventKey(tcell.KeyRune, 'w', 0)) }
	open()
	list := u.pendingReviews
	if u.activePage() != "pending-reviews" || !list.HasFocus() || list.GetItemCount() != 2 {
		t.Fatalf("承認待ち: %s %d件", u.activePage(), list.GetItemCount())
	}
	for i, want := range [][]string{{"検索を追加", "#2", "/a/web", "実装"}, {"通知を追加", "#3", "/b/web", "設計"}} {
		title, subtitle := list.GetItemText(i)
		for _, s := range want {
			if !strings.Contains(title+subtitle, s) {
				t.Errorf("%q がありません: %s %s", s, title, subtitle)
			}
		}
	}
	u.key(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
	checkOriginalTasks(t, u)
	open()
	list.InputHandler()(u.key(tcell.NewEventKey(tcell.KeyDown, 0, 0)), nil)
	u.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	if c := u.detail.Card(); c == nil || c.ID != 3 {
		t.Fatalf("選択した設計案: %+v", c)
	}
	u.key(tcell.NewEventKey(tcell.KeyRune, 'r', 0))
	u.refresh()
	if !strings.Contains(u.context.GetText(false), "/b/web") {
		t.Fatal(u.context.GetText(false))
	}
	u.input.SetText("通知先を明記")
	u.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	if c := u.detail.Card(); c.Status != board.Starting || c.Feedback != "通知先を明記" {
		t.Fatalf("再設計を依頼できません: %+v %s", c, u.notice.GetText(false))
	}
	u.key(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
	checkOriginalTasks(t, u)
}

func TestPendingReviewsShrinkDuringSelection(t *testing.T) {
	u := pendingReviewUI(t,
		board.Card{ID: 2, Dir: "/a", Status: board.AwaitingResultReview, Phase: board.ImplementationPhase},
		board.Card{ID: 3, Dir: "/b", Status: board.AwaitingResultReview, Phase: board.ImplementationPhase},
	)
	u.key(tcell.NewEventKey(tcell.KeyRune, 'w', 0))
	approve := func(id int) {
		t.Helper()
		if err := u.store.Edit(func(b *board.State) error {
			card, err := b.FindCard(id)
			if err != nil {
				return err
			}
			card.ApproveResult()
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	approve(2)
	u.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	if u.activePage() != "pending-reviews" || u.pendingReviews.GetItemCount() != 1 || !strings.Contains(u.notice.GetText(false), "選び直して") {
		t.Fatalf("選択中のカードが承認されました: %s %s", u.activePage(), u.notice.GetText(false))
	}

	approve(3)
	u.refresh()
	checkOriginalTasks(t, u)
	if !strings.Contains(u.notice.GetText(false), "承認待ちのタスクはありません") {
		t.Fatal(u.notice.GetText(false))
	}
}

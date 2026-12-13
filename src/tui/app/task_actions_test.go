package app

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/gdamore/tcell/v2"
)

func TestSearchManualTasks(t *testing.T) {
	u := pendingReviewUI(t,
		board.Card{ID: 2, Dir: "/current", Prompt: "見出し\n本文から検索", Status: board.Done},
		board.Card{ID: 3, Dir: "/other", Prompt: "検索", Status: board.Todo},
		board.Card{ID: 4, Dir: "/current", Prompt: "検索", Source: "定期 #1", Status: board.Done})
	open := func() { u.key(tcell.NewEventKey(tcell.KeyRune, '/', 0)) }
	open()
	s := u.search
	for _, r := range "nwpq" {
		key := u.key(tcell.NewEventKey(tcell.KeyRune, r, 0))
		if key == nil {
			t.Fatalf("検索中に %c が消費されました", r)
		}
		s.Input.InputHandler()(key, nil)
	}
	if s.Input.GetText() != "nwpq" || !strings.Contains(s.Results.GetTitle(), "ありません") {
		t.Fatal(s.Results.GetTitle())
	}
	for _, query := range []string{"検索", "見出し", "#2", "2"} {
		s.Input.SetText(query)
		row, ok := s.Results.Selected()
		if !ok || row.Card.ID != 2 || s.Results.GetItemCount() != 1 {
			t.Fatalf("%s の結果: %+v", query, s.Results.Rows())
		}
	}
	u.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	if u.detail.Card().ID != 2 {
		t.Fatal("検索したカードを開けません")
	}
	u.key(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
	checkOriginalTasks(t, u)
	open()
	u.key(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
	checkOriginalTasks(t, u)
}

func TestTaskEditAndDuplicate(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		c := b.NewCard("元の依頼", s.Dir, "")
		c.Agent = board.Claude
		c.Chat = []board.ChatTurn{{Question: "質問", Reply: "回答"}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.refresh()
	press := func(r rune) { u.key(tcell.NewEventKey(tcell.KeyRune, r, 0)) }
	save := func() { u.key(tcell.NewEventKey(tcell.KeyCtrlS, 0, 0)) }
	cancel := func() { u.key(tcell.NewEventKey(tcell.KeyEscape, 0, 0)) }
	press('v')
	press('e')
	u.taskForm.Prompt.SetText("取り消す", true)
	cancel()
	press('e')
	if u.taskForm.Prompt.GetText() != "元の依頼" {
		t.Fatal("取り消しに失敗しました")
	}
	const draft = "変更後\n手順"
	u.taskForm.Prompt.SetText(draft, true)
	save()
	if u.detail.Card().Prompt != draft {
		t.Fatal("本文が更新されませんでした")
	}
	press('e')
	if err := s.EditCard(1, func(c *board.Card) error {
		c.Status, c.Result, c.Design = board.Done, "結果", "設計"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u.taskForm.Prompt.SetText("古いフォーム", true)
	save()
	if u.activePage() != "task-form" || !strings.Contains(u.notice.GetText(false), "更新されました") {
		t.Fatal("競合を検出できません")
	}
	cancel()
	press('y')
	save()
	b, err := s.Read()
	if err != nil || len(b.Cards) != 2 || b.Cards[0].Prompt != draft || b.Cards[0].Result != "結果" {
		t.Fatalf("複製後: %+v %v", b, err)
	}
	want := board.Card{ID: 2, Dir: s.Dir, Agent: board.Claude, Prompt: draft, Status: board.Todo}
	if !b.Cards[1].Equal(want) {
		t.Fatalf("複製したカード: %+v", b.Cards[1])
	}
}

func TestRetryFromCardDetail(t *testing.T) {
	for _, c := range []board.Card{
		{ID: 2, Status: board.Failed, Agent: board.Claude, Phase: board.ImplementationPhase, Design: "承認済み"},
		{ID: 2, Status: board.Failed, Source: "定期 #1", ScheduleID: 1},
	} {
		u := pendingReviewUI(t, c)
		u.openCardDetail(c)
		retry := func() { u.key(tcell.NewEventKey(tcell.KeyRune, 'r', 0)) }
		u.herdr = "false"
		retry()
		if u.detail.Card().Result == "" || u.detail.Card().Status != board.Failed {
			t.Fatal("起動失敗の理由がありません")
		}
		u.herdr = "true"
		retry()
		retry()
		got := u.detail.Card()
		if got.Status != board.Starting || got.Attempt != 2 || got.Phase != c.Phase || got.Design != c.Design || got.Agent != c.Agent {
			t.Fatalf("再試行後: %+v", got)
		}
	}
}

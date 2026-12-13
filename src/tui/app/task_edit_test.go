package app

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/gdamore/tcell/v2"
)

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

package app

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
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

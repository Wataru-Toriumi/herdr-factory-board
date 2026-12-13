package app

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/gdamore/tcell/v2"
)

func TestStartSelectedTask(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*board.Card)
	}{
		{"変更なし", nil},
		{"作業先", func(c *board.Card) { c.Dir = "/web" }},
		{"本文", func(c *board.Card) { c.Prompt = "別の依頼" }},
		{"担当", func(c *board.Card) { c.Agent = board.Claude }},
		{"失敗に変化", func(c *board.Card) { c.Status, c.Result = board.Failed, "起動失敗" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := store.Store{Dir: t.TempDir()}
			if err := s.Edit(func(b *board.State) error {
				b.NewCard("確認", "/api", "")
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			u := newBoardUI(s, "true")
			u.workDir = "/api"
			u.refresh()
			seen, ok := u.tasks.SelectedCard()
			if !ok {
				t.Fatal("未着手カードを選択できません")
			}
			want := seen
			if tc.change != nil {
				// 別のペインで保存してから、一覧の定期更新が入る前に Enter を押す。
				tc.change(&want)
				if err := s.EditCard(seen.ID, func(c *board.Card) error {
					tc.change(c)
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			} else {
				want.QueueAttempt()
			}
			u.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
			got, err := s.CardResult(seen.ID)
			if err != nil || !got.Equal(want) {
				t.Fatalf("Enter 後のカード = %+v, 期待値 = %+v, %v", got, want, err)
			}
			if tc.change == nil {
				if u.activePage() != "tasks" || u.notice.GetText(false) != "" {
					t.Fatal("直接実行後は一覧に戻ります")
				}
				return
			}
			if c := u.detail.Card(); u.activePage() != "detail" || c == nil || !c.Equal(want) || !strings.Contains(u.notice.GetText(false), "確認") {
				t.Fatalf("最新の詳細と再確認の案内がありません: %+v, %s", c, u.notice.GetText(false))
			}
		})
	}
}

package app

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

func TestArchiveCommands(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		for i := 0; i < 101; i++ {
			c := b.NewCard("確認", "/api", "定期 #7")
			c.Status, c.Result = board.Failed, "履歴の結果"
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	u := newBoardUI(s, "true")
	u.execute("archive")
	u.execute("history 7")
	if !strings.Contains(u.detail.GetText(false), "#1  Failed") {
		t.Fatal(u.detail.GetText(false))
	}
	u.execute("result 1")
	if !strings.Contains(u.detail.GetText(false), "履歴の結果") || u.detail.Card() != nil {
		t.Fatal("退避済みカードは読み取り専用です")
	}
}

package detail

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestWorktreeDetail(t *testing.T) {
	c := board.Card{Status: board.Todo, Dir: "/repo"}
	if !strings.Contains(Shortcuts(&c, false).Hint(), "b Worktree") {
		t.Fatal("作成キーがありません")
	}
	c.Worktree = &board.Worktree{Base: "abcd1234", Branch: "topic", Dir: "/branch"}
	text := CardText(c)
	for _, want := range []string{"/repo", "/branch", "abcd1234", "topic"} {
		if !strings.Contains(text, want) {
			t.Fatal(text)
		}
	}
	hint := Shortcuts(&c, false).Hint()
	if strings.Contains(hint, "b Worktree") || strings.Contains(hint, "p 作業先") {
		t.Fatal(hint)
	}
}

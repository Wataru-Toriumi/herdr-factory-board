package automation

import (
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestReapplyKeepsOtherPaneChanges(t *testing.T) {
	original := Settings{Timing: "15m", Prompt: "元", Agent: board.Codex, From: "09:00", Until: "17:00"}
	draft := original
	draft.Prompt, draft.From = "一行目\n二行目", "10:00"
	latest := Settings{Timing: "30m", Prompt: "別の内容", Agent: board.Claude, Days: "平日", From: "08:00", Until: "18:00"}
	want := latest
	want.Prompt, want.From = draft.Prompt, draft.From
	if got := draft.Reapply(original, latest); got != want {
		t.Fatalf("再適用後 = %+v, 期待値 = %+v", got, want)
	}
}

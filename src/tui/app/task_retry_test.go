package app

import (
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/gdamore/tcell/v2"
)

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

package app

import (
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

// 読み込みと端末への描画を除き、別々に読み込んだ状態を画面へ反映する処理を比較する。
func BenchmarkApplyRefresh(b *testing.B) {
	for _, tc := range []struct {
		name   string
		update bool
	}{{"unchanged", false}, {"oneChanged", true}} {
		b.Run(tc.name, func(b *testing.B) {
			u := newBoardUI(store.Store{Dir: b.TempDir()}, "true")
			var states [2]board.State
			for i := range states {
				cards := make([]board.Card, 10000)
				for j := range cards {
					cards[j] = board.Card{ID: j + 1, Prompt: "実行内容", Dir: "/project", Status: board.Done, ScheduleID: 1}
					if j%100 == 0 {
						cards[j].ScheduleID = 0
						cards[j].Status = board.Todo
					}
				}
				states[i].Cards = cards
			}
			if tc.update {
				states[1].Cards[9900].Prompt = "変更後"
			}
			now := time.Now()
			u.applyRefresh(boardSnapshot{readAt: now, state: states[1]}, sessionSnapshot{})
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				u.applyRefresh(boardSnapshot{readAt: now, state: states[i%2]}, sessionSnapshot{})
			}
		})
	}
}

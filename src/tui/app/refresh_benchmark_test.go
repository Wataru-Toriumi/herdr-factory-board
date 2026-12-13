package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

// 読み込みと端末への描画を除き、別々に読み込んだ状態を画面へ反映する処理を比較する。
func BenchmarkApplyRefresh(b *testing.B) {
	const manualCardInterval = 100
	for _, tc := range []struct {
		name   string
		count  int
		result string
	}{
		{"500-short", 500, "正常"},
		{"10000-short", 10000, "正常"},
		{"500-long", 500, strings.Repeat("0123456789abcdef", 1024)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var states [2]boardSnapshot
			for i := range states {
				cards := make([]board.Card, tc.count)
				for j := range cards {
					cards[j] = board.Card{ID: j + 1, Prompt: "実行内容", Dir: "/project", Status: board.Todo}
					if j%manualCardInterval != 0 {
						cards[j].ScheduleID = 1
						cards[j].Status = board.Done
						cards[j].Result = strings.Clone(tc.result)
					}
				}
				states[i] = boardSnapshot{readAt: time.Unix(1700000000, 0), state: board.State{Cards: cards}}
			}
			refresh := func(b *testing.B) {
				u := newBoardUI(store.Store{Dir: b.TempDir()}, "true")
				u.applyRefresh(states[1], sessionSnapshot{})
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					u.applyRefresh(states[i%2], sessionSnapshot{})
				}
			}
			b.Run("unchanged", refresh)
			lastManual := tc.count - manualCardInterval
			states[1].state.Cards[lastManual].Prompt = "変更後"
			b.Run("oneChanged", refresh)
		})
	}
}

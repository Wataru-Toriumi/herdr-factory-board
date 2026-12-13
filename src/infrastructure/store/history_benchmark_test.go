package store

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
)

// 予定を2件登録してから交互に実行するため、最初の結果はカード #3。
const (
	benchmarkScheduleID = 1
	firstRunCardID      = 3
)

func benchmarkHistories(b *testing.B, measure func(*testing.B, Store)) {
	for _, tc := range []struct {
		name   string
		runs   int
		result string
	}{
		{"500-short", 500, "正常"},
		{"35040-short", 35040, "正常"},
		{"500-long", 500, strings.Repeat("0123456789abcdef", 1024)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := Store{Dir: b.TempDir()}
			if err := s.Edit(func(state *board.State) error {
				state.AddSchedule(schedule.Rule{Time: "09:00", Dir: "/api"})
				state.AddSchedule(schedule.Rule{Time: "12:00", Dir: "/api"})
				for i := 0; i < tc.runs; i++ {
					c := state.NewCard("確認", "/api", "")
					c.ScheduleID, c.Status, c.Result = benchmarkScheduleID+i%2, board.Done, tc.result
				}
				return nil
			}); err != nil {
				b.Fatal(err)
			}
			measure(b, s)
		})
	}
}

func archiveHistory(b *testing.B, s Store) {
	b.Helper()
	if n, err := s.ArchiveRuns(); err != nil || n == 0 {
		b.Fatalf("退避数 %d: %v", n, err)
	}
}

func BenchmarkReadHistory(b *testing.B) {
	benchmarkHistories(b, func(b *testing.B, s Store) {
		read := func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := s.Read(); err != nil {
					b.Fatal(err)
				}
			}
		}
		b.Run("before", read)
		archiveHistory(b, s)
		b.Run("after", read)
	})
}

func BenchmarkEditHistory(b *testing.B) {
	benchmarkHistories(b, func(b *testing.B, s Store) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := s.EditCard(firstRunCardID, func(c *board.Card) error {
				c.Prompt = [2]string{"点検", "確認"}[i%2]
				return nil
			}); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkArchivedCardResult(b *testing.B) {
	benchmarkHistories(b, func(b *testing.B, s Store) {
		archiveHistory(b, s)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := s.CardResult(firstRunCardID); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkArchivedRuns(b *testing.B) {
	benchmarkHistories(b, func(b *testing.B, s Store) {
		archiveHistory(b, s)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := s.ArchivedRuns(benchmarkScheduleID); err != nil {
				b.Fatal(err)
			}
		}
	})
}

package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
)

func historyStore(t testing.TB, runs int) Store {
	t.Helper()
	s := Store{Dir: t.TempDir()}
	err := s.Edit(func(b *board.State) error {
		b.AddSchedule(schedule.Rule{Time: "09:00", Dir: "/api"})
		for i := 0; i < runs; i++ {
			c := b.NewCard("確認", "/api", "定期 #1")
			c.Status, c.Result = board.Done, "正常"
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestArchiveRunsAfterInterruption(t *testing.T) {
	s := historyStore(t, retainedRuns+3)
	if err := s.Edit(func(b *board.State) error {
		b.Cards[0].Status = board.Failed
		b.Cards[1].Status = board.Canceled
		b.NewCard("手動", "/web", "").Status = board.Done
		b.NewCard("別の予定", "/web", "定期 #3").Status = board.Done
		for _, status := range []string{board.Todo, board.Starting, board.Running} {
			c := b.NewCard("処理待ち", "/api", "")
			c.ScheduleID, c.Status = 1, status
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// 退避先への保存直後に中断し、ボードに同じ番号のカードが残った状態。
	if err := s.saveArchive(map[int]board.Card{2: {ID: 2, ScheduleID: 1, Result: "古い結果"}}); err != nil {
		t.Fatal(err)
	}
	if runs, err := s.ArchivedRuns(1); err != nil || len(runs) != 0 {
		t.Fatalf("重複: %v %v", runs, err)
	}
	for _, want := range []int{3, 0} {
		if n, err := s.ArchiveRuns(); err != nil || n != want {
			t.Fatalf("退避数 %d: %v", n, err)
		}
		b, err := s.Read()
		if err != nil || len(b.Schedules) != 1 || len(b.Cards) != retainedRuns+5 || b.Cards[0].ID != 5 || b.NextID != retainedRuns+9 {
			t.Fatalf("ボード: %v %v", len(b.Cards), err)
		}
		runs, err := s.ArchivedRuns(1)
		if err != nil || len(runs) != 3 || runs[0].ID != 4 || runs[2].ID != 2 {
			t.Fatalf("履歴: %v %v", runs, err)
		}
		c, err := s.CardResult(2)
		if err != nil || c.Result != "正常" || c.SourceScheduleID() != 1 {
			t.Fatalf("結果: %v %v", c, err)
		}
	}
}

func TestBrokenArchivePreservesBoard(t *testing.T) {
	s := historyStore(t, retainedRuns+1)
	if err := os.WriteFile(filepath.Join(s.Dir, "archive.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ArchiveRuns(); err == nil {
		t.Fatal("破損した退避先を上書きしました")
	}
	b, err := s.Read()
	if err != nil || len(b.Cards) != retainedRuns+1 {
		t.Fatal("退避に失敗したカードが失われました")
	}
}

func BenchmarkReadHistory(b *testing.B) {
	for _, name := range []string{"before", "after"} {
		b.Run(name, func(b *testing.B) {
			s := historyStore(b, 35040)
			if name == "after" {
				if _, err := s.ArchiveRuns(); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := s.Read(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkArchivedCardResult(b *testing.B) {
	s := historyStore(b, 35040)
	if _, err := s.ArchiveRuns(); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := s.CardResult(2); err != nil {
			b.Fatal(err)
		}
	}
}

func TestMigrateArchiveAndReadOneBlock(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	path := filepath.Join(s.Dir, "archive.json")
	if err := writeArchiveFile(path, map[int]board.Card{
		256: {ID: 256, ScheduleID: 1, Result: "旧形式"},
		257: {ID: 257, ScheduleID: 1, Result: "次の範囲"},
	}); err != nil {
		t.Fatal(err)
	}
	if c, err := s.CardResult(256); err != nil || c.Result != "旧形式" {
		t.Fatalf("移行前: %+v %v", c, err)
	}
	if n, err := s.ArchiveRuns(); err != nil || n != 0 {
		t.Fatalf("移行: %d %v", n, err)
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatal(err)
	}
	if runs, err := s.ArchivedRuns(1); err != nil || len(runs) != 2 || runs[0].ID != 257 {
		t.Fatalf("移行後: %+v %v", runs, err)
	}
	if err := os.WriteFile(s.archivePath(257), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if c, err := s.CardResult(256); err != nil || c.Result != "旧形式" {
		t.Fatalf("別の範囲まで読み込みました: %+v %v", c, err)
	}
	if _, err := s.CardResult(257); err == nil {
		t.Fatal("破損した範囲を読み込めました")
	}
}

func TestArchivePreservesConcurrentRetry(t *testing.T) {
	s := historyStore(t, retainedRuns+2)
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	saved := archiveCandidates(b)
	if err := s.saveArchive(saved); err != nil {
		t.Fatal(err)
	}
	if err := s.EditCard(2, func(c *board.Card) error { c.QueueAttempt(); return nil }); err != nil {
		t.Fatal(err)
	}
	if count, err := s.removeArchived(saved); err != nil || count != 1 {
		t.Fatalf("退避数 = %d, %v", count, err)
	}
	if c, err := s.CardResult(2); err != nil || c.Status != board.Starting {
		t.Fatalf("再試行後: %+v %v", c, err)
	}
	if runs, err := s.ArchivedRuns(1); err != nil || len(runs) != 1 || runs[0].ID != 3 {
		t.Fatalf("退避済み履歴: %+v %v", runs, err)
	}
}

// 保存ロックを別の更新が保持していても、分割ファイルの書き込みまでは進められる。
func TestArchiveWritesBeforeTakingBoardLock(t *testing.T) {
	s := historyStore(t, retainedRuns+1)
	lock, err := s.Lock("board.lock", false)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := s.ArchiveRuns()
		done <- err
	}()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(s.archivePath(2)); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Error("ボードの保存ロックを待たずに退避先を作成できませんでした")
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	lock.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

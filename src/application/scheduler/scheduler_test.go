package scheduler

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/worker"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

func TestChangesToRemovedScheduleLeaveOtherSchedulesAlone(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	remaining := schedule.Rule{ID: 8, Time: "10:00"}
	if err := s.Edit(func(b *board.State) error {
		b.Schedules = []schedule.Rule{{ID: 5, Time: "09:00"}, remaining}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := Remove(s, 5); err != nil {
		t.Fatal(err)
	}
	const want = "定期実行 #5 がありません"
	if err := UpdateTiming(s, 5, "12:00"); err == nil || err.Error() != want {
		t.Fatalf("解除済みの予定の変更: %v", err)
	}
	if err := ChangeAgent(s, 5, "", board.Claude); err == nil || err.Error() != want {
		t.Fatalf("解除済みの予定の担当変更: %v", err)
	}
	if err := Remove(s, 5); err == nil || err.Error() != want {
		t.Fatalf("解除済みの予定の再削除: %v", err)
	}
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Schedules) != 1 || b.Schedules[0] != remaining {
		t.Fatalf("別の予定が変更されました: %+v", b.Schedules)
	}
}

func TestChangeAgentRejectsStaleSelection(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.Schedules = []schedule.Rule{{ID: 5, Time: "09:00"}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := ChangeAgent(s, 5, "", board.Claude); err != nil {
		t.Fatal(err)
	}
	if err := ChangeAgent(s, 5, "", board.Codex); err == nil || err.Error() != "予定の担当が更新されました。最新の状態を確認してください" {
		t.Fatalf("古い担当での変更: %v", err)
	}
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if got := b.Schedules[0].Agent; got != board.Claude {
		t.Fatalf("保存された担当 = %q", got)
	}
}

func TestRunDueSkipsStartingScheduleAndStartsIndependentSchedule(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	now := time.Date(2026, 11, 23, 9, 0, 0, 0, time.Local)
	err := s.Edit(func(b *board.State) error {
		b.Schedules = []schedule.Rule{
			{ID: 1, Dir: s.Dir, Time: "09:00"},
			{ID: 2, Dir: s.Dir, Time: "10:00"},
			{ID: 3, Dir: s.Dir, Interval: &schedule.Interval{Minutes: 15, NextRun: now}},
		}
		b.NextID = 3
		b.NewCard("保存済み", s.Dir, "定期 #1 2026-11-22 09:00").ScheduleID = 1
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := RunDue(s, "true", now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Cards) != 1 || b.Cards[0].Status != board.Starting {
		t.Fatalf("予定時刻前の未起動カードの再開: %+v", b.Cards)
	}
	for i := 0; i < 2; i++ {
		if err := RunDue(s, "true", now); err != nil {
			t.Fatal(err)
		}
	}
	b, err = s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Cards) != 2 || b.Cards[0].ScheduleID != 1 || b.Cards[1].ScheduleID != 3 || b.Schedules[0].LastDate != "2026-11-23" {
		t.Fatalf("同時刻の予定から作成したカード: %+v", b.Cards)
	}
	for _, c := range b.Cards {
		if c.Status != board.Starting || c.Attempt != 1 {
			t.Fatalf("カードの起動状態: %+v", c)
		}
	}
}

func TestDailyOccurrenceAndRetry(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	err := s.Edit(func(b *board.State) error {
		b.NextID = 1
		b.Schedules = []schedule.Rule{{ID: 1, Time: "09:00", Prompt: "Inspect project", Dir: s.Dir}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	before := time.Date(2026, 11, 23, 8, 59, 0, 0, time.Local)
	if err := RunDue(s, "true", before); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil || len(b.Cards) != 0 {
		t.Fatalf("early run: %+v, %v", b, err)
	}
	now := before.Add(time.Minute)
	if err := RunDue(s, "false", now); err == nil {
		t.Fatal("expected a launch failure")
	}
	if err := RunDue(s, "true", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	b, err = s.Read()
	if err != nil || len(b.Cards) != 1 || b.Cards[0].Status != board.Failed {
		t.Fatalf("duplicate or missing failure: %+v, %v", b, err)
	}

	id := b.Cards[0].ID
	if err := worker.Start(s, "true", id); err != nil {
		t.Fatal(err)
	}
	if err := worker.Start(s, "true", id); err == nil {
		t.Fatal("duplicate start accepted")
	}
	t.Setenv("FACTORY_CARD", "2")
	t.Setenv("FACTORY_ATTEMPT", "1")
	if err := worker.Run(s); err == nil {
		t.Fatal("stale worker accepted")
	}

	bin := t.TempDir()
	err = os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\ncat > \"$3\"\n"), 0700)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("FACTORY_ATTEMPT", "2")
	if err := worker.Run(s); err != nil {
		t.Fatal(err)
	}
	if err := RunDue(s, "true", now.AddDate(0, 0, 3)); err != nil {
		t.Fatal(err)
	}
	b, err = s.Read()
	if err != nil || len(b.Cards) != 2 || b.Cards[0].Status != board.Done || b.Cards[0].Result != "Inspect project" || b.Cards[1].ID == id {
		t.Fatalf("retry or catch-up failed: %+v, %v", b, err)
	}
}

func TestChangeSettingsSavesFieldsTogether(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	seen := schedule.Rule{ID: 7, Time: "09:00", Prompt: "前の内容", Dir: s.Dir}
	if err := s.Edit(func(b *board.State) error {
		b.Schedules = []schedule.Rule{seen}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := ChangeSettings(s, seen, "25:00", "新しい内容", board.Claude); err == nil {
		t.Fatal("不正な時刻が受理されました")
	}
	b, err := s.Read()
	if err != nil || len(b.Schedules) != 1 || b.Schedules[0] != seen {
		t.Fatalf("入力エラー後の予定 = %+v, %v", b.Schedules, err)
	}

	if _, err := ChangeSettings(s, seen, "10:30", "調べる\n報告する", board.Claude); err != nil {
		t.Fatal(err)
	}
	current, err := ChangeSettings(s, seen, "12:00", "別の編集", board.Codex)
	if err == nil || current == nil || current.Time != "10:30" || current.Prompt != "調べる\n報告する" || current.Agent != board.Claude {
		t.Fatalf("競合時の最新設定 = %+v, %v", current, err)
	}
}

func pendingAtWindowClose(t *testing.T) (store.Store, time.Time, board.Card) {
	t.Helper()
	s := store.Store{Dir: t.TempDir()}
	thu := time.Date(2026, 12, 3, 17, 59, 0, 0, time.Local)
	if err := s.Edit(func(b *board.State) error {
		b.AddSchedule(schedule.Rule{Time: "17:59", Dir: s.Dir, Window: schedule.Window{Days: "月火水木金", From: "09:00", Until: "18:00"}})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	clock := thu
	if err := runDue(s, "true", func() time.Time { now := clock; clock = thu.Add(time.Minute); return now }); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil || len(b.Cards) != 1 || b.Cards[0].Status != board.Todo {
		t.Fatalf("終了時刻の履歴 = %+v, %v", b.Cards, err)
	}
	return s, thu.Add(time.Minute), b.Cards[0]
}

func TestPendingCardWaitsWhenWindowClosesBeforeLaunch(t *testing.T) {
	s, closed, _ := pendingAtWindowClose(t)
	if err := RunDue(s, "true", closed.Add(15*time.Hour)); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil || len(b.Cards) != 1 || b.Cards[0].Status != board.Starting {
		t.Fatalf("翌日の起動 = %+v, %v", b.Cards, err)
	}
}

func TestRemoveAtWindowCloseCancelsPendingCard(t *testing.T) {
	s, closed, want := pendingAtWindowClose(t)
	if err := Remove(s, want.ScheduleID); err != nil {
		t.Fatal(err)
	}
	want.Status = board.Canceled
	check := func() {
		t.Helper()
		b, err := s.Read()
		if err != nil || len(b.Schedules) != 0 || len(b.Cards) != 1 || !b.Cards[0].Equal(want) {
			t.Fatalf("解除後のボード = %+v, %v", b, err)
		}
	}
	check()
	for _, now := range []time.Time{closed, closed.Add(15 * time.Hour)} {
		if err := RunDue(s, "false", now); err != nil {
			t.Fatal(err)
		}
		check()
	}
}

func TestRemoveOnlyCancelsPendingCardsOfSelectedSchedule(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.AddSchedule(schedule.Rule{Dir: s.Dir, Time: "09:00"})
		b.AddSchedule(schedule.Rule{Dir: s.Dir, Time: "09:00"})
		b.NewCard("待機中", s.Dir, "定期 #1").ScheduleID = 1
		b.NewCard("旧形式", s.Dir, "定期 #1 2026-12-03 09:00")
		for _, status := range []string{board.Starting, board.Running, board.Done, board.Failed, board.Canceled} {
			c := b.NewCard("履歴", s.Dir, "定期 #1")
			c.ScheduleID, c.Status = 1, status
		}
		b.NewCard("別の予定", s.Dir, "定期 #2").ScheduleID = 2
		b.NewCard("手動", s.Dir, "")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	want, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	want.Cards[0].Status, want.Cards[1].Status = board.Canceled, board.Canceled
	if err := Remove(s, 1); err != nil {
		t.Fatal(err)
	}
	got, err := s.Read()
	if err != nil || len(got.Cards) != len(want.Cards) || len(got.Schedules) != 1 || got.Schedules[0] != want.Schedules[1] {
		t.Fatalf("解除後のボード = %+v, %v", got, err)
	}
	for i, card := range got.Cards {
		if !card.Equal(want.Cards[i]) {
			t.Errorf("解除後のカード = %+v, 期待値 = %+v", card, want.Cards[i])
		}
	}
}

func TestRunDueCancelsSavedPendingCardsWithoutSchedule(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.NextID = 2
		b.AddSchedule(schedule.Rule{Dir: s.Dir, Time: "12:00"})
		b.NewCard("解除済み", s.Dir, "定期 #1").ScheduleID = 1
		b.NewCard("旧形式", s.Dir, "定期 #2 2026-12-03 17:59")
		b.NewCard("予定番号のみ", s.Dir, "").ScheduleID = 2
		b.NewCard("別の予定", s.Dir, "").ScheduleID = 3
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	for i := 0; i < 2; i++ {
		if err := RunDue(s, "false", now); err != nil {
			t.Fatal(err)
		}
		b, err := s.Read()
		if err != nil || len(b.Cards) != 4 || b.Cards[3].Status != board.Todo {
			t.Fatalf("保存済みの履歴 = %+v, %v", b.Cards, err)
		}
		for _, c := range b.Cards[:3] {
			if c.Status != board.Canceled || c.Attempt != 0 {
				t.Errorf("解除済みの予定のカード = %+v", c)
			}
		}
	}
}

func TestRunDueSkipsBusyIntervalWithoutShiftingNextRun(t *testing.T) {
	for _, status := range []string{board.Running, board.Todo} {
		t.Run(status, func(t *testing.T) {
			s := store.Store{Dir: t.TempDir()}
			first := time.Date(2026, 11, 23, 10, 15, 0, 0, time.Local)
			if err := s.Edit(func(b *board.State) error {
				b.AddSchedule(schedule.Rule{Dir: s.Dir, Interval: &schedule.Interval{Minutes: 15, NextRun: first}})
				b.RecordDueSchedules(first, nil)
				if status == board.Running {
					c := &b.Cards[0]
					attempt := c.QueueAttempt()
					c.MarkAttemptRunning(attempt, "pane")
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			run := func(after time.Duration) board.State {
				t.Helper()
				if err := RunDue(s, "true", first.Add(after)); err != nil {
					t.Fatal(err)
				}
				b, err := s.Read()
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			b := run(16 * time.Minute)
			want := board.Running
			if status == board.Todo {
				want = board.Starting
			}
			if len(b.Cards) != 1 || b.Cards[0].Status != want || b.Cards[0].Attempt != 1 {
				t.Fatalf("10:31 のカード = %+v", b.Cards)
			}
			if next := b.Schedules[0].Interval.NextRun; !next.Equal(first.Add(30 * time.Minute)) {
				t.Fatalf("見送り後の次回予定 = %v", next)
			}
			if err := s.EditCard(b.Cards[0].ID, func(c *board.Card) error {
				c.Status = board.Done
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if b := run(17 * time.Minute); len(b.Cards) != 1 {
				t.Fatalf("見送った回を再実行しました: %+v", b.Cards)
			}
			if b := run(30 * time.Minute); len(b.Cards) != 2 || b.Cards[1].Status != board.Starting || b.Cards[1].Source != "定期 #1 2026-11-23 10:45" {
				t.Fatalf("10:45 のカード = %+v", b.Cards)
			}
		})
	}
}

func TestPendingAndRetriedCardsCannotOverlapExistingWorker(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.AddSchedule(schedule.Rule{Dir: s.Dir, Time: "12:00"})
		// 旧形式のカードと予定番号を保存したカードが混在する。
		b.NewCard("前回", s.Dir, "定期 #1 2026-11-22 12:00").Status = board.Running
		b.NewCard("起動待ち", s.Dir, "定期 #1").ScheduleID = 1
		c := b.NewCard("再試行", s.Dir, "定期 #1")
		c.ScheduleID, c.Status = 1, board.Failed
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := RunDue(s, "true", time.Date(2026, 11, 23, 9, 0, 0, 0, time.Local)); err != nil {
		t.Fatal(err)
	}
	if err := worker.Start(s, "true", 4); err == nil {
		t.Error("同じ予定の再試行を受け付けました")
	}
	b, err := s.Read()
	if err != nil || b.Cards[1].Status != board.Todo || b.Cards[2].Status != board.Failed {
		t.Fatalf("起動を見送ったカード = %+v, %v", b.Cards, err)
	}
}

func TestWorkerTimeoutDoesNotStopOtherSchedules(t *testing.T) {
	t.Parallel()
	s := store.Store{Dir: t.TempDir()}
	bin := filepath.Join(s.Dir, "herdr")
	script := `#!/bin/sh
case "$*" in
    *FACTORY_CARD=3*) exec sleep 5 ;;
    *FACTORY_CARD=4*) exit 0 ;;
    *) exit 1 ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.Edit(func(b *board.State) error {
		b.AddSchedule(schedule.Rule{Dir: s.Dir, Time: "09:00"})
		b.AddSchedule(schedule.Rule{Dir: s.Dir, Time: "09:00"})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	err := RunDue(s, bin, now)
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "recover 3") || !strings.Contains(err.Error(), "start 3") {
		t.Fatalf("起動の復旧手順 = %v", err)
	}
	if err := RunDue(s, "false", now.Add(time.Minute)); err != nil {
		t.Fatalf("起動要求が再送されました: %v", err)
	}
	b, err := s.Read()
	if err != nil || len(b.Cards) != 2 {
		t.Fatalf("履歴 = %+v, %v", b.Cards, err)
	}
	for _, c := range b.Cards {
		if c.Status != board.Starting || c.Attempt != 1 {
			t.Fatalf("起動予約 = %+v", c)
		}
	}
	// タイムアウト後に届いた最初の要求だけが作業を開始できる。
	if err := s.EditCard(3, func(c *board.Card) error {
		if !c.MarkAttemptRunning(1, "pane") || c.MarkAttemptRunning(1, "duplicate") {
			return errors.New("遅れて届いた起動要求の扱いが不正です")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSchedulerTimeoutKeepsRegistration(t *testing.T) {
	t.Parallel()
	s := store.Store{Dir: t.TempDir()}
	bin := filepath.Join(s.Dir, "herdr")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexec sleep 5\n"), 0700); err != nil {
		t.Fatal(err)
	}
	id, err := RegisterRule(s, bin, schedule.Rule{Dir: s.Dir, Prompt: "調査"}, schedule.Daily, "09:00")
	if id != 1 || !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "保存済み") || !strings.Contains(err.Error(), "scheduler") {
		t.Fatalf("登録済みの予定と復旧手順 = #%d, %v", id, err)
	}
	lock, err := tryAcquireSchedulerLock(s)
	if err != nil || lock == nil {
		t.Fatalf("スケジューラーのロック = %v, %v", lock, err)
	}
	defer lock.Close()
	if err := EnsureRunning(s, "false"); err != nil {
		t.Fatalf("起動済みのスケジューラーに再度起動を要求しました: %v", err)
	}
	b, err := s.Read()
	if err != nil || len(b.Schedules) != 1 || b.Schedules[0].ID != id {
		t.Fatalf("保存済みの予定 = %+v, %v", b.Schedules, err)
	}
}

func TestRunNowGuardsAndDailySchedule(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	r := schedule.Rule{Time: "09:00", LastDate: "2026-12-10", Prompt: "確認", Dir: s.Dir}
	if err := s.Edit(func(b *board.State) error {
		r.ID = b.AddSchedule(r)
		b.NewCard("待機", s.Dir, "定期 #1")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := RunNow(s, "true", r); err == nil {
		t.Fatal("起動待ちと重複しました")
	}
	if err := s.EditCard(2, func(c *board.Card) error { c.Cancel(); return nil }); err != nil {
		t.Fatal(err)
	}
	stale := r
	stale.Prompt = "変更前"
	if _, err := RunNow(s, "true", stale); err == nil {
		t.Fatal("変更前の設定で起動しました")
	}
	id, err := RunNow(s, "false", r)
	if err == nil || id != 3 {
		t.Fatalf("起動失敗: %d, %v", id, err)
	}
	b, err := s.Read()
	if err != nil || b.Schedules[0] != r || b.Cards[1].Status != board.Failed {
		t.Fatalf("起動失敗後: %+v, %v", b, err)
	}
}

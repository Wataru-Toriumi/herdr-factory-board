package scheduler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/worker"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

func TestCanceledScheduleWaitsForAgent(t *testing.T) {
	if dir := os.Getenv("FACTORY_TEST_SCHEDULE_DIR"); dir != "" {
		if err := worker.Run(store.Store{Dir: dir}); err != nil {
			t.Fatal(err)
		}
		return
	}
	s := store.Store{Dir: t.TempDir()}
	now := time.Date(2026, 12, 13, 9, 0, 0, 0, time.Local)
	r := schedule.Rule{Time: "09:00", Prompt: "確認", Dir: s.Dir}
	var failed board.Card
	if err := s.Edit(func(b *board.State) error {
		r.ID = b.AddSchedule(r)
		b.AddSchedule(schedule.Rule{Time: "09:00", Prompt: "別の予定", Dir: s.Dir})
		c := b.NewCard("再試行", s.Dir, "定期 #1")
		c.Status = board.Failed
		failed = *c
		b.NewCard(r.Prompt, s.Dir, "定期 #1").QueueAttempt()
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	finish := leaveScheduleAgentRunning(t, s, 4)
	if err := worker.Recover(s, 4); err == nil {
		t.Fatal("CLI の実行中に復旧できました")
	}
	c, err := s.CardResult(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := worker.Cancel(s, *c); err != nil {
		t.Fatal(err)
	}
	if _, err := RunNow(s, "true", r); err == nil || !strings.Contains(err.Error(), "終了") {
		t.Fatalf("停止中の手動実行 = %v", err)
	}
	if err := worker.Retry(s, "true", failed); err == nil || !strings.Contains(err.Error(), "終了") {
		t.Fatalf("停止中の再試行 = %v", err)
	}
	if err := RunDue(s, "true", now); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil || len(b.Cards) != 3 || b.Cards[2].ScheduleID != 2 || b.Cards[2].Status != board.Starting || b.Schedules[0].Due(now) {
		t.Fatalf("同じ予定を見送り、別の予定だけ起動する: %+v, %v", b, err)
	}
	if err := os.WriteFile(finish, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		_, err := RunNow(s, "true", r)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("CLI 終了後の手動実行: %v", err)
		}
	}
}

// 実行中のワーカーだけを止め、テストから終了を指示できる CLI を残す。
func leaveScheduleAgentRunning(t *testing.T, s store.Store, id int) string {
	t.Helper()
	script := `#!/bin/sh
touch started
i=0
while [ "$i" -lt 200 ]; do
	i=$((i + 1))
	test -f finish && exit 0
	sleep 0.05
done
exit 1
`
	if err := os.WriteFile(filepath.Join(s.Dir, "codex"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", s.Dir+":"+os.Getenv("PATH"))
	t.Setenv("FACTORY_TEST_SCHEDULE_DIR", s.Dir)
	t.Setenv("FACTORY_CARD", strconv.Itoa(id))
	t.Setenv("FACTORY_ATTEMPT", "1")
	cmd := exec.Command(os.Args[0], "-test.run=^TestCanceledScheduleWaitsForAgent$")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	finish := filepath.Join(s.Dir, "finish")
	t.Cleanup(func() {
		_ = os.WriteFile(finish, nil, 0600)
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(s.Dir, "started")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("CLI が起動しませんでした")
		}
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	return finish
}

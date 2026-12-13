package worker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

func TestRetryRunsWithEnvironmentPassedToHerdr(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	if err := s.Edit(func(b *board.State) error {
		b.Cards = []board.Card{{ID: 17, Attempt: 3, Status: board.Failed, Dir: s.Dir}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	bin := t.TempDir()
	t.Setenv("LAUNCH_ENV", filepath.Join(bin, "env"))
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	herdr := filepath.Join(bin, "herdr")
	script := `#!/bin/sh
while [ "$#" -gt 0 ]; do
	if [ "$1" = "--env" ]; then
		shift
		echo "$1" >> "$LAUNCH_ENV"
	fi
	shift
done
`
	if err := os.WriteFile(herdr, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\necho 完了 > \"$3\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := Start(s, herdr, 17); err != nil {
		t.Fatal(err)
	}
	env, err := os.ReadFile(os.Getenv("LAUNCH_ENV"))
	if err != nil || string(env) != "FACTORY_CARD=17\nFACTORY_ATTEMPT=4\n" {
		t.Fatalf("Herdr に渡した環境変数 = %q, %v", env, err)
	}
	for _, assignment := range strings.Fields(string(env)) {
		key, value, _ := strings.Cut(assignment, "=")
		t.Setenv(key, value)
	}
	if err := Run(s); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	c, err := b.FindCard(17)
	if err != nil || c.Attempt != 4 || c.Status != board.Done || c.Result != "完了" {
		t.Fatalf("再試行後のカード = %+v, %v", c, err)
	}
}

func TestRunRejectsInvalidLaunchEnvironment(t *testing.T) {
	for _, tc := range []struct{ card, attempt, want string }{
		{"", "bad", "ボードから実行してください"},
		{"17", "bad", `strconv.Atoi: parsing "bad": invalid syntax`},
	} {
		t.Setenv("FACTORY_CARD", tc.card)
		t.Setenv("FACTORY_ATTEMPT", tc.attempt)
		if err := Run(store.Store{Dir: t.TempDir()}); err == nil || err.Error() != tc.want {
			t.Fatalf("カード %q、実行番号 %q のエラー = %v", tc.card, tc.attempt, err)
		}
	}
}

func TestLaunchTimeoutPreservesRunningAttempt(t *testing.T) {
	t.Parallel()
	s := store.Store{Dir: t.TempDir()}
	bin := filepath.Join(s.Dir, "herdr")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\ntouch \"$0.ready\"\nexec sleep 5\n"), 0700); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() {
		_, err := CreateTask(s, bin, s.Dir, "作業", board.Codex, board.StartDirectly)
		finished <- err
	}()
	// CLI が応答を返す前に、起動したワーカーが実行番号を確認する。
	for {
		if _, err := os.Stat(bin + ".ready"); err == nil {
			break
		}
		select {
		case err := <-finished:
			t.Fatalf("起動要求が届きませんでした: %v", err)
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := s.EditCard(1, func(c *board.Card) error {
		if !c.MarkAttemptRunning(1, "worker-pane") {
			return errors.New("実行番号が無効です")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	err := <-finished
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "実行中") || strings.Contains(err.Error(), "start 1") {
		t.Fatalf("受理後の応答遅延 = %v", err)
	}
	if err := Start(s, "true", 1); err == nil {
		t.Fatal("同じ作業を再度起動できました")
	}
	b, err := s.Read()
	if err != nil || len(b.Cards) != 1 || !b.Cards[0].IsRunningAttempt(1) || b.Cards[0].Pane != "worker-pane" {
		t.Fatalf("タイムアウト後の作業 = %+v, %v", b.Cards, err)
	}
}

func TestRecoverAfterLaunchTimeoutInvalidatesLateRequest(t *testing.T) {
	t.Parallel()
	s := store.Store{Dir: t.TempDir()}
	bin := filepath.Join(s.Dir, "herdr")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexec sleep 5\n"), 0700); err != nil {
		t.Fatal(err)
	}
	id, err := CreateTask(s, bin, s.Dir, "作業", board.Codex, board.StartDirectly)
	if id != 1 || !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "recover 1") {
		t.Fatalf("起動タイムアウト時のカード = #%d, %v", id, err)
	}
	if err := Start(s, "true", id); err == nil {
		t.Fatal("起動確認前の再試行が受理されました")
	}
	if err := Recover(s, id); err != nil {
		t.Fatal(err)
	}
	if err := Start(s, "true", id); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil || len(b.Cards) != 1 || b.Cards[0].MarkAttemptRunning(1, "late") || !b.Cards[0].MarkAttemptRunning(2, "retry") {
		t.Fatalf("復旧後の実行番号の照合 = %+v, %v", b.Cards, err)
	}
}

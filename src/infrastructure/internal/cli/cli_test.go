package cli

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestCommandOutput(t *testing.T) {
	ctx := context.Background()
	cmd := Command{Name: "/bin/sh", Timeout: time.Second, WaitDelay: 100 * time.Millisecond}
	cmd.Stdin = strings.NewReader("依頼内容")
	out, err := cmd.Output(ctx, "-c", "cat; echo error >&2; exit 7")
	var exit *exec.ExitError
	if string(out) != "依頼内容" || !errors.As(err, &exit) || exit.ExitCode() != 7 || string(exit.Stderr) != "error\n" {
		t.Fatalf("出力 %q, 異常終了 %+v", out, err)
	}
	cmd.Combined = true
	out, err = cmd.Output(ctx, "-c", "echo out; echo err >&2")
	if err != nil || string(out) != "out\nerr\n" {
		t.Fatalf("結合した出力 %q, %v", out, err)
	}
	t.Setenv("PATH", t.TempDir())
	cmd.Name = "unavailable"
	if _, err := cmd.Output(ctx); !errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("未導入: %v", err)
	}
}

func TestCommandStopsWaiting(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		timeout      time.Duration
		want         error
	}{
		{"期限切れ", "exec sleep 5", 100 * time.Millisecond, context.DeadlineExceeded},
		{"キャンセル", "exec sleep 5", 5 * time.Second, context.Canceled},
		{"子が出力を保持", "sleep 5 & echo partial", 5 * time.Second, context.DeadlineExceeded},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.want == context.Canceled {
				defer time.AfterFunc(100*time.Millisecond, cancel).Stop()
			}
			cmd := Command{Name: "/bin/sh", Timeout: tc.timeout, WaitDelay: 100 * time.Millisecond}
			start := time.Now()
			out, err := cmd.Output(ctx, "-c", tc.script)
			if !errors.Is(err, tc.want) || len(out) != 0 || time.Since(start) > 3*time.Second {
				t.Fatalf("出力 %q, エラー %v, 待ち時間 %v", out, err, time.Since(start))
			}
		})
	}
}

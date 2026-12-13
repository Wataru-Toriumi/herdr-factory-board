package herdr

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestCLI(t *testing.T, body string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "herdr")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestListResponses(t *testing.T) {
	bin := newTestCLI(t, "printf '%s' \"$LIST_OUTPUT\"\nexit \"$LIST_EXIT\"")
	t.Setenv("LIST_EXIT", "0")
	t.Setenv("LIST_OUTPUT", `{"result":{"panes":[],"workspaces":[]}}`)
	panes, err := ListPanes(bin)
	if err != nil || panes == nil || len(panes) != 0 {
		t.Fatalf("空のペイン一覧: %v, %v", panes, err)
	}
	spaces, err := ListWorkspaces(bin)
	if err != nil || spaces == nil || len(spaces) != 0 {
		t.Fatalf("空のワークスペース一覧: %v, %v", spaces, err)
	}

	t.Setenv("LIST_OUTPUT", `{"result":{}}`)
	if _, err := ListPanes(bin); err == nil || err.Error() != "Herdr の応答にペイン一覧がありません" {
		t.Fatalf("ペイン一覧の欠落: %v", err)
	}
	if _, err := ListWorkspaces(bin); err == nil || err.Error() != "Herdr の応答にワークスペース一覧がありません" {
		t.Fatalf("ワークスペース一覧の欠落: %v", err)
	}

	t.Setenv("LIST_OUTPUT", "{")
	var syntaxErr *json.SyntaxError
	if _, err := ListPanes(bin); !errors.As(err, &syntaxErr) {
		t.Fatalf("不正な JSON: %v", err)
	}
	t.Setenv("LIST_EXIT", "7")
	var exitErr *exec.ExitError
	if _, err := ListPanes(bin); !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 {
		t.Fatalf("CLI の異常終了: %v", err)
	}
}

func TestPaneCommands(t *testing.T) {
	// 並列実行中の書き換えを避け、応答ごとに別の実行ファイルを用意する。
	timeout := newTestCLI(t, "sleep 5; exit 0")
	success := newTestCLI(t, "sleep 0.05; exit 0")
	failure := newTestCLI(t, "echo 'Herdr error' >&2; exit 7")

	for _, tc := range []struct {
		name string
		run  func(string) error
	}{
		{"ワーカー", func(bin string) error { return OpenPlugin(bin, "worker", "FACTORY_CARD=1") }},
		{"スケジューラー", func(bin string) error { return OpenPlugin(bin, "scheduler") }},
		{"ペイン", func(bin string) error { return FocusPane(bin, "p1") }},
		{"エージェント", func(bin string) error { return FocusAgent(bin, "p2") }},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// シェルの終了後も子プロセスが出力パイプを保持する。
			start := time.Now()
			err := tc.run(timeout)
			if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), tc.name) || !strings.Contains(err.Error(), "タイムアウト") {
				t.Fatalf("タイムアウトの通知 = %v", err)
			}
			if elapsed := time.Since(start); elapsed >= 4*time.Second {
				t.Fatalf("CLI の応答待ちが長すぎます: %v", elapsed)
			}
			if err := tc.run(success); err != nil {
				t.Fatalf("再試行: %v", err)
			}
			var exit *exec.ExitError
			if err := tc.run(failure); !errors.As(err, &exit) || exit.ExitCode() != 7 || !strings.Contains(err.Error(), "Herdr error") {
				t.Fatalf("CLI の異常終了 = %v", err)
			}
		})
	}
}

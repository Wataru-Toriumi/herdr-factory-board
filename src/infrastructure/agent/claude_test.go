package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestClaudeCommand(t *testing.T) {
	bin := t.TempDir()
	script := `#!/bin/sh
set -eu
test "$1" = -p && test "$2" = --output-format && test "$3" = stream-json && test "$4" = --verbose || exit 2
shift 4
if test "$PHASE" = design; then
	test "$*" = '--tools Read,Glob,Grep --disallowedTools mcp__*' || exit 3
else
	test "$#" = 0 || exit 4
fi
cat > prompt
echo '{"type":"system","subtype":"init"}'
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read"},{"type":"text","text":"調査中"}]}}'
case "$MODE" in
	interrupt) exit 130 ;;
	error) echo '{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["認証エラー"]}' ;;
	truncated) exit 0 ;;
	*) echo '{"type":"result","subtype":"success","is_error":false,"result":"完了報告"}' ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	for _, tc := range []struct{ phase, mode, status, result, prompt string }{
		{"", "success", board.Done, "完了報告", "元のタスク"},
		{board.DesignPhase, "success", board.Done, "完了報告", "設計案を作成"},
		{board.ImplementationPhase, "success", board.Done, "完了報告", "承認済みの案"},
		{"", "error", board.Failed, "認証エラー", "元のタスク"},
		{"", "interrupt", board.Canceled, "調査中", "元のタスク"},
		{"", "truncated", board.Failed, "終了結果を取得できません", "元のタスク"},
	} {
		t.Run(tc.phase+"/"+tc.mode, func(t *testing.T) {
			req := Request{Agent: board.Claude, Dir: t.TempDir(), ReadOnly: tc.phase == board.DesignPhase, Prompt: tc.prompt}
			t.Setenv("PHASE", tc.phase)
			t.Setenv("MODE", tc.mode)
			lock, err := os.CreateTemp(t.TempDir(), "lock")
			if err != nil {
				t.Fatal(err)
			}
			defer lock.Close()
			status, result := Run(context.Background(), req, lock, "")
			if status != tc.status || !strings.Contains(result, tc.result) {
				t.Fatalf("状態 = %q, 結果 = %q", status, result)
			}
			prompt, err := os.ReadFile(filepath.Join(req.Dir, "prompt"))
			if err != nil || !strings.Contains(string(prompt), tc.prompt) {
				t.Fatalf("プロンプト = %q, %v", prompt, err)
			}
		})
	}
}

func TestClaudeChildHoldingStdout(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
sleep 5 2>/dev/null &
echo '{"type":"result","subtype":"success","result":"最終回答"}'
`
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	lock, err := os.CreateTemp(dir, "lock")
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	start := time.Now()
	status, result := Run(context.Background(), Request{Agent: board.Claude, Dir: dir}, lock, dir)
	if time.Since(start) > 4*time.Second || status != board.Failed || !strings.Contains(result, "最終回答") {
		t.Fatalf("子の出力待ち: %v, %q, %q", time.Since(start), status, result)
	}
}

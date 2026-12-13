package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestCodexCommand(t *testing.T) {
	bin := t.TempDir()
	script := `#!/bin/sh
set -eu
test "$1" = exec
test "$2" = --output-last-message
out=$3
shift 3
test "$*" = "$EXPECTED"
cat > "$out"
`
	if err := os.WriteFile(filepath.Join(bin, "codex"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	lock, err := os.CreateTemp(t.TempDir(), "lock")
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	for _, tc := range []struct {
		readOnly bool
		args     string
	}{{false, "-"}, {true, "--sandbox read-only -"}} {
		t.Setenv("EXPECTED", tc.args)
		dir := t.TempDir()
		status, result := Run(context.Background(), Request{Agent: board.Codex, Dir: dir, Prompt: "依頼", ReadOnly: tc.readOnly}, lock, dir)
		if status != board.Done || result != "依頼" {
			t.Fatalf("結果: %s %s", status, result)
		}
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatalf("結果ファイルが残っています: %v %v", files, err)
		}
	}
}

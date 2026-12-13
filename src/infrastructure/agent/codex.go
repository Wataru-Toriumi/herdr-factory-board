package agent

import (
	"context"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"os"
)

func runCodex(ctx context.Context, req Request, lock *os.File, stateDir string) (string, string) {
	file, err := os.CreateTemp(stateDir, ".result-*")
	if err != nil {
		return board.Failed, err.Error()
	}
	resultPath := file.Name()
	defer os.Remove(resultPath)
	if err := file.Close(); err != nil {
		return board.Failed, err.Error()
	}
	args := []string{"exec", "--output-last-message", resultPath}
	if req.ReadOnly {
		args = append(args, "--sandbox", "read-only")
	}
	cmd := agentCommand(ctx, req, lock, "codex", append(args, "-")...)
	cmd.Stdout = os.Stdout
	runErr := cmd.Run()
	msg, _ := os.ReadFile(resultPath)
	return req.outcome(ctx, string(msg), runErr)
}

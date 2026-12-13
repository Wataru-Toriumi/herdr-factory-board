package agent

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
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
	runErr := runCodexCLI(ctx, req, lock, resultPath)
	msg, readErr := os.ReadFile(resultPath)
	switch {
	case errors.Is(readErr, os.ErrNotExist):
		readErr = errors.New("Codex の結果ファイルが見つかりません")
	case readErr != nil:
		readErr = fmt.Errorf("Codex の結果ファイルを読み取れません: %w", readErr)
	}
	return req.outcome(ctx, string(msg), errors.Join(runErr, readErr))
}

func runCodexCLI(ctx context.Context, req Request, lock *os.File, resultPath string) error {
	args := []string{"exec", "--output-last-message", resultPath}
	if req.ReadOnly {
		args = append(args, "--sandbox", "read-only")
	}
	cmd := agentCommand(ctx, req, lock, "codex", append(args, "-")...)
	cmd.Stdout = os.Stdout
	return cmd.Run()
}

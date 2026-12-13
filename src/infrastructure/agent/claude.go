package agent

import (
	"context"
	"errors"
	"io"
	"os"
)

func runClaude(ctx context.Context, req Request, lock *os.File) (string, string) {
	args := []string{"-p", "--output-format", "stream-json", "--verbose"}
	if req.ReadOnly {
		args = append(args, "--tools", "Read,Glob,Grep", "--disallowedTools", "mcp__*")
	}
	cmd := agentCommand(ctx, req, lock, "claude", args...)
	// StdoutPipe を先に読み切ると、子プロセスが出力を保持したままのとき
	// Wait に進めない。exec にコピーを任せ、WaitDelay を有効にする。
	reader, writer := io.Pipe()
	defer reader.Close()
	cmd.Stdout = writer
	if err := cmd.Start(); err != nil {
		writer.Close()
		return req.outcome(ctx, "", err)
	}
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
		writer.Close()
	}()
	result, streamErr := readClaudeStream(reader, os.Stdout)
	if streamErr != nil {
		_, _ = io.Copy(io.Discard, reader)
	}
	return req.outcome(ctx, result, errors.Join(<-done, streamErr))
}

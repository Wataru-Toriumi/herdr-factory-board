// Package cli は短時間で応答する外部コマンドの期限と入出力を管理する。
package cli

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"time"
)

type Command struct {
	Name, Dir          string
	Stdin              io.Reader
	Timeout, WaitDelay time.Duration
	Combined           bool
}

// Output は通常は標準出力だけを返し、異常終了時の標準エラーを ExitError に残す。
// Combined は標準出力と標準エラーをまとめて表示する操作に使う。
func (c Command) Output(parent context.Context, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(parent, c.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.Name, args...)
	cmd.Dir, cmd.Stdin, cmd.WaitDelay = c.Dir, c.Stdin, c.WaitDelay
	var out []byte
	var err error
	if c.Combined {
		out, err = cmd.CombinedOutput()
	} else {
		out, err = cmd.Output()
	}
	// 投稿などが正常終了した直後のキャンセルで、成功を失敗に変えない。
	if err == nil {
		return out, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	// CLI 終了後に子プロセスがパイプを保持した場合、出力は完全とは限らない。
	if errors.Is(err, exec.ErrWaitDelay) {
		return nil, context.DeadlineExceeded
	}
	return out, err
}

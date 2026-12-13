// Package agent は Codex と Claude Code の実行と結果の取得を担当する。
package agent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

type Request struct {
	Agent, Dir, Prompt string
	ReadOnly           bool
	EmptyResultError   string
}

// Run は待機用シェルにロックを引き継ぎ、終了状態と最後の回答を返す。
func Run(ctx context.Context, req Request, lock *os.File, stateDir string) (string, string) {
	switch req.Agent {
	case "", board.Codex:
		return runCodex(ctx, req, lock, stateDir)
	case board.Claude:
		return runClaude(ctx, req, lock)
	default:
		return board.Failed, fmt.Sprintf("未対応の担当エージェントです: %s", req.Agent)
	}
}

func agentCommand(ctx context.Context, req Request, lock *os.File, bin string, args ...string) *exec.Cmd {
	// 待機するシェルにも同じロックを保持させ、ワーカーが強制終了しても
	// エージェントの終了までは復旧を許可しない。CLI やその子にはロックを渡さない。
	path, lookupErr := exec.LookPath(bin)
	cmd := exec.CommandContext(ctx, "/bin/sh", append([]string{"-c", `"$@" 3>&-; exit $?`, "factory-board", path}, args...)...)
	if lookupErr != nil {
		cmd.Err = lookupErr
	}
	cmd.ExtraFiles = []*os.File{lock}
	// エージェントが起動したコマンドも一緒に止められるよう、専用のプロセスグループで実行する。
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	// 実行時間は制限せず、終了後に残った入出力だけ待ち時間を制限する。
	cmd.WaitDelay = time.Second
	cmd.Dir = req.Dir
	cmd.Stdin = strings.NewReader(req.Prompt)
	cmd.Stderr = os.Stderr
	return cmd
}

func (req Request) outcome(ctx context.Context, result string, runErr error) (string, string) {
	result = strings.TrimSpace(result)
	if ctx.Err() != nil || interrupted(runErr) {
		return board.Canceled, result
	}
	if runErr != nil {
		return board.Failed, strings.TrimSpace(result + "\n" + runErr.Error())
	}
	if result == "" {
		if req.EmptyResultError != "" {
			return board.Failed, req.EmptyResultError
		}
		return board.Done, "終了コード 0（最終メッセージなし）"
	}
	return board.Done, result
}

func interrupted(err error) bool {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return false
	}
	return exit.ExitCode() == 130 || exit.Sys().(syscall.WaitStatus).Signal() == syscall.SIGINT
}

// Package herdr は Herdr CLI を通じてペインとワークスペースを操作する。
package herdr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

type Workspace struct {
	ID          string `json:"workspace_id"`
	Label       string `json:"label"`
	Focused     bool   `json:"focused"`
	AgentStatus string `json:"agent_status"`
}

func list(ctx context.Context, bin, resource string, response any) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, resource, "list").Output()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(out, response)
}

func ListWorkspaces(bin string) ([]Workspace, error) {
	return ListWorkspacesContext(context.Background(), bin)
}

func RenameWorkspace(ctx context.Context, bin, workspace, label string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "workspace", "rename", workspace, label).CombinedOutput()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func ListWorkspacesContext(ctx context.Context, bin string) ([]Workspace, error) {
	var response struct {
		Result struct {
			Workspaces []Workspace `json:"workspaces"`
		} `json:"result"`
	}
	if err := list(ctx, bin, "workspace", &response); err != nil {
		return nil, err
	}
	workspaces := response.Result.Workspaces
	if workspaces == nil {
		return nil, fmt.Errorf("Herdr の応答にワークスペース一覧がありません")
	}
	return workspaces, nil
}

// 1行の通知には操作名と復旧手順を表示し、呼び出し側では期限切れを判別できるようにする。
type paneTimeout string

func (e paneTimeout) Error() string { return string(e) }
func (e paneTimeout) Unwrap() error { return context.DeadlineExceeded }

func runPaneCommand(bin, timeoutMessage string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	// CLI 終了後も子プロセスが出力パイプを保持する場合に備える。
	cmd.WaitDelay = 100 * time.Millisecond
	out, err := cmd.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, exec.ErrWaitDelay) {
		return paneTimeout(timeoutMessage)
	}
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func OpenPlugin(bin, entry string, env ...string) error {
	args := []string{"plugin", "pane", "open", "--plugin", os.Getenv("HERDR_PLUGIN_ID"), "--entrypoint", entry, "--placement", "tab", "--workspace", os.Getenv("HERDR_WORKSPACE_ID"), "--no-focus"}
	for _, v := range env {
		args = append(args, "--env", v)
	}
	name := entry
	switch entry {
	case "worker":
		name = "ワーカー"
	case "scheduler":
		name = "スケジューラー"
	}
	return runPaneCommand(bin, name+"起動タイムアウト", args...)
}

type Pane struct {
	ID        string `json:"pane_id"`
	Workspace string `json:"workspace_id"`
	Agent     string `json:"agent"`
	Status    string `json:"agent_status"`
	Title     string `json:"terminal_title_stripped"`
	Label     string `json:"label"`
}

func ListPanes(bin string) ([]Pane, error) {
	return ListPanesContext(context.Background(), bin)
}

func ListPanesContext(ctx context.Context, bin string) ([]Pane, error) {
	var response struct {
		Result struct {
			Panes []Pane `json:"panes"`
		} `json:"result"`
	}
	if err := list(ctx, bin, "pane", &response); err != nil {
		return nil, err
	}
	if response.Result.Panes == nil {
		return nil, errors.New("Herdr の応答にペイン一覧がありません")
	}
	return response.Result.Panes, nil
}

func focusTimeoutMessage(target string) string {
	return target + "のフォーカスがタイムアウト。状態を確認して再試行してください"
}

func FocusPane(bin, pane string) error {
	return runPaneCommand(bin, focusTimeoutMessage("ペイン"), "plugin", "pane", "focus", pane)
}

func FocusAgent(bin, pane string) error {
	return runPaneCommand(bin, focusTimeoutMessage("エージェント"), "agent", "focus", pane)
}

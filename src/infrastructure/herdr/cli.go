// Package herdr は Herdr CLI を通じてペインとワークスペースを操作する。
package herdr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/internal/cli"
)

type Workspace struct {
	ID          string `json:"workspace_id"`
	Label       string `json:"label"`
	Focused     bool   `json:"focused"`
	AgentStatus string `json:"agent_status"`
}

func command(bin string) cli.Command {
	return cli.Command{Name: bin, Timeout: 2 * time.Second, WaitDelay: 100 * time.Millisecond}
}

func list(ctx context.Context, bin, resource string, response any) error {
	out, err := command(bin).Output(ctx, resource, "list")
	if err != nil {
		return err
	}
	return json.Unmarshal(out, response)
}

func ListWorkspaces(bin string) ([]Workspace, error) {
	return ListWorkspacesContext(context.Background(), bin)
}

func RenameWorkspace(ctx context.Context, bin, workspace, label string) error {
	return run(ctx, bin, "workspace", "rename", workspace, label)
}

func run(ctx context.Context, bin string, args ...string) error {
	cmd := command(bin)
	cmd.Combined = true
	out, err := cmd.Output(ctx, args...)
	if err != nil && len(out) > 0 {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return err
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
	err := run(context.Background(), bin, args...)
	if errors.Is(err, context.DeadlineExceeded) {
		return paneTimeout(timeoutMessage)
	}
	return err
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

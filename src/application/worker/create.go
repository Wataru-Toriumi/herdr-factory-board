package worker

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

// CreateTask はカードと初回の起動予約を一緒に保存する。保存後の起動失敗でもカード番号を返す。
func CreateTask(s store.Store, herdrBin, dir, prompt, agent string, mode board.TaskStartMode) (int, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return 0, errors.New("作業内容を入力してください")
	}
	if dir == "" {
		return 0, errors.New("先に dir で作業先を指定してください")
	}
	var id, attempt int
	if err := s.Edit(func(b *board.State) error {
		c := b.NewCard(prompt, dir, "")
		c.Agent = b.AgentForNewItem(dir, agent)
		id = c.ID
		switch mode {
		case board.SaveOnly:
			return nil
		case board.StartWithDesign:
			if err := c.PreparePhase(board.DesignPhase, ""); err != nil {
				return err
			}
		case board.StartDirectly:
		default:
			return errors.New("タスクの開始方法を確認してください")
		}
		attempt = c.QueueAttempt()
		return nil
	}); err != nil {
		return 0, err
	}
	if attempt == 0 {
		return id, nil
	}
	err := LaunchAttempt(s, herdrBin, id, attempt)
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return id, fmt.Errorf("カード #%d は保存済みです。起動失敗: %w（start %d で再試行）", id, err, id)
	}
	return id, err
}

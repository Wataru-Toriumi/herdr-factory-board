package worker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/herdr"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

// Herdr が起動するワーカーペインに、対象カードと実行番号を一組で渡す。
const (
	cardIDEnv  = "FACTORY_CARD"
	attemptEnv = "FACTORY_ATTEMPT"
)

func Start(s store.Store, herdrBin string, id int) error {
	return launchCard(s, herdrBin, id, func(c *board.Card) error {
		if c.Status != board.Todo && c.Status != board.Failed {
			return fmt.Errorf("#%d は %s です", id, c.Status)
		}
		return nil
	})
}

var ErrTaskChanged = errors.New("カードが更新されたため起動しませんでした。最新の内容を確認してください")

// StartSelected は一覧で確認した未着手の手動タスクだけを直接実行する。
func StartSelected(s store.Store, herdrBin string, seen board.Card) error {
	return launchCard(s, herdrBin, seen.ID, func(c *board.Card) error {
		if !c.IsManual() || c.Status != board.Todo || !c.Equal(seen) {
			return ErrTaskChanged
		}
		return nil
	})
}

// Retry は詳細で確認した失敗だけを再試行する。
func Retry(s store.Store, herdrBin string, seen board.Card) error {
	return launchCard(s, herdrBin, seen.ID, func(c *board.Card) error {
		if c.Status != board.Failed || !c.Equal(seen) {
			return errors.New("カードが更新されました。最新の実行結果を確認してください")
		}
		return nil
	})
}

func launchCard(s store.Store, herdrBin string, id int, prepare func(*board.Card) error) error {
	var attempt int
	err := s.Edit(func(b *board.State) error {
		c, err := b.FindCard(id)
		if err != nil {
			return err
		}
		if err := prepare(c); err != nil {
			return err
		}
		scheduleID := c.SourceScheduleID()
		if b.HasScheduleWorker(scheduleID) {
			return fmt.Errorf("定期実行 #%d はすでに起動中または実行中です", scheduleID)
		}
		if err := CheckScheduleStopped(s, scheduleID); err != nil {
			return err
		}
		// 待機中の定期カードは、コマンドから起動する場合も現在の予定に従う。
		if c.Status == board.Todo && !c.IsManual() {
			rule, ok := b.ScheduleByID(scheduleID)
			if !ok {
				return fmt.Errorf("定期実行 #%d がありません", scheduleID)
			}
			if c.Source == "" {
				return fmt.Errorf("#%d の実行元を確認できません", id)
			}
			if !rule.Window.Allows(time.Now()) {
				return fmt.Errorf("定期実行 #%d は実行時間外です。次の実行時間帯までお待ちください", scheduleID)
			}
		}
		attempt = c.QueueAttempt()
		return nil
	})
	if err != nil {
		return err
	}
	return LaunchAttempt(s, herdrBin, id, attempt)
}

// LaunchAttempt はロック内で起動予約を保存したカードのワーカーを開く。
func LaunchAttempt(s store.Store, herdrBin string, id, attempt int) error {
	launchErr := herdr.OpenPlugin(herdrBin, "worker", cardIDEnv+"="+strconv.Itoa(id), attemptEnv+"="+strconv.Itoa(attempt))
	if launchErr == nil {
		return nil
	}
	// 応答がなくても要求は受理済みかもしれない。遅れて起動する同じ実行番号を有効に保つ。
	if errors.Is(launchErr, context.DeadlineExceeded) {
		return describeLaunchTimeout(s, id, attempt, launchErr)
	}
	saveErr := s.EditCard(id, func(c *board.Card) error {
		c.FailAttemptLaunch(attempt, launchErr.Error())
		return nil
	})
	return errors.Join(launchErr, saveErr)
}

func describeLaunchTimeout(s store.Store, id, attempt int, launchErr error) error {
	b, err := s.Read()
	if err != nil {
		return errors.Join(launchErr, err)
	}
	c, err := b.FindCard(id)
	if err != nil {
		return errors.Join(launchErr, err)
	}
	switch {
	case c.IsRunningAttempt(attempt):
		return fmt.Errorf("#%d %w。作業は実行中です。再試行は不要です", id, launchErr)
	case c.Attempt == attempt && c.Status == board.Starting:
		return fmt.Errorf("#%d %w。未起動を確認後 recover %d → start %d", id, launchErr, id, id)
	default:
		return fmt.Errorf("#%d %w。最新の状態を result %d で確認してください", id, launchErr, id)
	}
}

func readLaunchRequest() (cardID, attempt int, err error) {
	cardID, err = strconv.Atoi(os.Getenv(cardIDEnv))
	if err != nil {
		return 0, 0, errors.New("ボードから実行してください")
	}
	attempt, err = strconv.Atoi(os.Getenv(attemptEnv))
	return cardID, attempt, err
}

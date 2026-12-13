package board

import (
	"errors"
	"time"
)

// QueueAttempt は開始条件の確認後に呼び、ワーカーへ渡す実行番号を返す。
func (c *Card) QueueAttempt() int {
	if c.Status == Todo && c.ReopenCount > 0 {
		// 再オープン前の記録は、新しい作業を開始するまで詳細画面に残す。
		c.Design, c.Feedback, c.ImplementationFeedback, c.PreviousResult = "", "", "", ""
	}
	c.AttemptChatTurns = len(c.Chat)
	if c.AttemptChatTurns > 0 && c.Chat[c.AttemptChatTurns-1].Pending() {
		c.AttemptChatTurns--
	}
	c.Attempt++
	c.StartedAt, c.FinishedAt = time.Time{}, time.Time{}
	c.Status, c.Pane, c.Result = Starting, "", ""
	return c.Attempt
}

func (c Card) isStartingAttempt(attempt int) bool {
	return c.Attempt == attempt && c.Status == Starting
}

func (c *Card) MarkAttemptRunning(attempt int, pane string) bool {
	if !c.isStartingAttempt(attempt) {
		return false
	}
	c.StartedAt = time.Now().UTC()
	c.Status, c.Pane = Running, pane
	return true
}

func (c *Card) finishTiming() {
	if c.Status == Running && !c.StartedAt.IsZero() {
		c.FinishedAt = time.Now().UTC()
	}
}

func (c *Card) FailAttemptLaunch(attempt int, message string) {
	if c.isStartingAttempt(attempt) {
		c.Status, c.Result = Failed, message
	}
}

func (c Card) IsRunningAttempt(attempt int) bool {
	return c.Attempt == attempt && c.Status == Running
}

// RunningPane は実行中の担当ペインの ID を返す。該当するペインがなければ空文字を返す。
func (c Card) RunningPane() string {
	if c.Status == Running {
		return c.Pane
	}
	return ""
}

// RecoverInterruptedAttempt はワーカーの停止を確認した後に呼び、中断した実行を失敗として記録する。
func (c *Card) RecoverInterruptedAttempt() error {
	if c.Status != Starting && c.Status != Running {
		return errors.New("中断した実行だけを復旧できます")
	}
	c.finishTiming()
	c.Status, c.Result = Failed, "中断した実行を手動で復旧しました"
	return nil
}

// FinishAttempt は実行開始時のフェーズに従って結果を記録する。
// キャンセルや再試行の後に届いた結果は破棄する。
func (c *Card) FinishAttempt(attempt int, phase, status, result string) {
	if !c.IsRunningAttempt(attempt) {
		return
	}
	c.finishTiming()
	c.Status, c.Result = status, result
	if status != Done {
		return
	}
	switch phase {
	case DesignPhase:
		c.Design, c.Result, c.Status = result, "", AwaitingDesignReview
	case ImplementationPhase:
		c.Status = AwaitingResultReview
	}
}

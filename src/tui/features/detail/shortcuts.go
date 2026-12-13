package detail

import "github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"

type Action int

const (
	CancelCard Action = iota
	ChangeCardAgent
	ChangeProject
	CreateWorktree
	StartDesign
	ApproveResult
	EditFeedback
	StartImplementation
	RetryCard
	ReopenCard
	ChangeScheduleAgent
	RunNow
	EditTiming
	EditScheduleSettings
	ToggleSchedulePause
	OpenChat
	ApplyChat
	EditTask
	DuplicateTask
)

type Shortcut struct {
	Key    rune
	Label  string
	Action Action
}

type ShortcutList []Shortcut

func Shortcuts(card *board.Card, includeSchedule bool) ShortcutList {
	shortcuts := cardShortcuts(card)
	if includeSchedule {
		if card == nil {
			shortcuts = append(shortcuts,
				Shortcut{'r', "今すぐ実行", RunNow},
				Shortcut{'e', "予定を編集", EditScheduleSettings},
				Shortcut{'s', "一時停止・再開", ToggleSchedulePause},
				Shortcut{'g', "担当を変更", ChangeScheduleAgent},
			)
		}
		shortcuts = append(shortcuts, Shortcut{'t', "定期実行の設定変更", EditTiming})
	}
	return shortcuts
}

func (s ShortcutList) Hint() string {
	hint := ""
	for _, shortcut := range s {
		hint += string(shortcut.Key) + " " + shortcut.Label + "   "
	}
	return hint + "↑↓ スクロール   Esc 戻る"
}

func cardShortcuts(c *board.Card) ShortcutList {
	if c == nil {
		return nil
	}
	var shortcuts ShortcutList
	if c.IsManual() {
		shortcuts = append(shortcuts, Shortcut{'y', "複製", DuplicateTask})
	}
	if c.CanChat() {
		shortcuts = append(shortcuts, Shortcut{'c', "会話", OpenChat})
	}
	if c.CanApplyChat() {
		label := "会話で設計を更新"
		if c.CanReviewResult() {
			label = "会話で実装を修正"
		}
		shortcuts = append(shortcuts, Shortcut{'f', label, ApplyChat})
	}
	if c.Status == board.Failed {
		shortcuts = append(shortcuts, Shortcut{'r', "再試行", RetryCard})
	}
	if c.CanCancel() {
		shortcuts = append(shortcuts, Shortcut{'x', "キャンセル", CancelCard})
	}
	if c.CanConfigure() {
		shortcuts = append(shortcuts,
			Shortcut{'e', "本文編集", EditTask},
			Shortcut{'g', "担当を変更", ChangeCardAgent},
		)
		if c.Worktree == nil {
			shortcuts = append(shortcuts, Shortcut{'b', "Worktree を作成", CreateWorktree}, Shortcut{'p', "作業先を変更", ChangeProject})
		}
	}
	switch {
	case c.CanStartDesign():
		return append(shortcuts, Shortcut{'d', "設計から開始", StartDesign})
	case c.CanReviewResult():
		return append(shortcuts,
			Shortcut{'a', "結果を承認して完了", ApproveResult},
			Shortcut{'r', "修正を依頼", EditFeedback},
		)
	case c.CanReviewDesign():
		return append(shortcuts,
			Shortcut{'a', "承認して実装", StartImplementation},
			Shortcut{'r', "コメントして再設計", EditFeedback},
		)
	}
	switch c.ReopenTarget() {
	case board.Todo:
		return append(shortcuts, Shortcut{'u', "未着手に戻す", ReopenCard})
	case board.AwaitingResultReview:
		return append(shortcuts, Shortcut{'u', "承認を取り消す", ReopenCard})
	}
	return shortcuts
}

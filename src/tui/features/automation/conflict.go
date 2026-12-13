package automation

import (
	"fmt"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

// Reapply は編集しなかった項目に、別ペインで保存された値を引き継ぐ。
func (draft Settings) Reapply(original, latest Settings) Settings {
	if draft.Timing != original.Timing {
		latest.Timing = draft.Timing
	}
	if draft.Prompt != original.Prompt {
		latest.Prompt = draft.Prompt
	}
	if draft.Agent != original.Agent {
		latest.Agent = draft.Agent
	}
	if draft.Days != original.Days {
		latest.Days = draft.Days
	}
	if draft.From != original.From {
		latest.From = draft.From
	}
	if draft.Until != original.Until {
		latest.Until = draft.Until
	}
	return latest
}

func (s Settings) Summary() string {
	days := s.Days
	if days == "" {
		days = "毎日"
	}
	hours := "終日"
	if s.From != "" || s.Until != "" {
		hours = s.From + "〜" + s.Until
	}
	return fmt.Sprintf("%s  %s  %s  %s\n%s", s.Timing, days, hours, board.AgentLabel(s.Agent), s.Prompt)
}

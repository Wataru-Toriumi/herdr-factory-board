package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/herdr"
)

type workspaceSidebar struct {
	id, lastSummary  string
	renewAt, retryAt time.Time
}

func (s *workspaceSidebar) update(ctx context.Context, bin string, b boardSnapshot) {
	if s.id == "" || b.readErr != nil || b.readAt.Before(s.retryAt) {
		return
	}
	summary := workspaceSummary(b.state.Cards)
	changed := summary != s.lastSummary
	renewalDue := summary != "" && !b.readAt.Before(s.renewAt)
	if !changed && !renewalDue {
		return
	}
	const ttl = time.Minute
	if err := herdr.ReportBoardSummary(ctx, bin, s.id, summary, b.readAt, ttl); err != nil {
		// サイドバー API が利用できない環境では、ボードの操作を続けて再試行を遅らせる。
		s.retryAt = b.readAt.Add(ttl / 2)
		return
	}
	s.lastSummary = summary
	s.renewAt = b.readAt.Add(ttl / 2)
}

func workspaceSummary(cards []board.Card) string {
	var running, designReview, resultReview int
	for _, c := range cards {
		switch c.Status {
		case board.Starting, board.Running:
			running++
		case board.AwaitingDesignReview:
			designReview++
		case board.AwaitingResultReview:
			resultReview++
		}
	}
	var parts []string
	if designReview > 0 {
		parts = append(parts, fmt.Sprintf("設計承認待ち%d件", designReview))
	}
	if resultReview > 0 {
		parts = append(parts, fmt.Sprintf("実装レビュー待ち%d件", resultReview))
	}
	if running > 0 {
		parts = append(parts, fmt.Sprintf("進行中%d件", running))
	}
	return strings.Join(parts, " · ")
}

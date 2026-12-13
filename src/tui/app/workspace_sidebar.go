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
	var running, designReview, resultReview, failed int
	// カードは作成順。定期実行では予定ごとの最新カードだけで失敗を判定する。
	latest := make(map[int]string)
	for i := range cards {
		c := &cards[i]
		id := c.SourceScheduleID()
		if id > 0 {
			latest[id] = c.Status
		}
		switch c.Status {
		case board.Starting, board.Running:
			running++
		case board.Failed:
			if id == 0 {
				failed++
			}
		case board.AwaitingDesignReview:
			designReview++
		case board.AwaitingResultReview:
			resultReview++
		}
	}
	for _, status := range latest {
		if status == board.Failed {
			failed++
		}
	}
	var parts []string
	add := func(label string, count int) {
		if count > 0 {
			parts = append(parts, fmt.Sprintf("%s%d件", label, count))
		}
	}
	add("設計承認待ち", designReview)
	add("実装レビュー待ち", resultReview)
	add("進行中", running)
	add("失敗", failed)
	return strings.Join(parts, " · ")
}

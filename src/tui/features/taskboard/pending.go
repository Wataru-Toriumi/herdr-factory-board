package taskboard

import (
	"fmt"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/widgets"
)

type PendingReviews struct {
	*widgets.RowList[Row]
}

func NewPendingReviews() *PendingReviews {
	return &PendingReviews{RowList: widgets.NewRowList[Row]()}
}

func (l *PendingReviews) Render(cards []board.Card, projects []string) {
	names := projectNames(projects)
	var rows []Row
	for _, c := range cards {
		if c.CanReviewDesign() || c.CanReviewResult() {
			rows = append(rows, Row{Card: c, project: names[c.Dir]})
		}
	}
	l.SetRows(rows, func(a, b Row) bool { return a.Card.ID == b.Card.ID }, Row.Labels)
	l.SetTitle(fmt.Sprintf(" 承認待ち %d件 ", len(rows)))
}

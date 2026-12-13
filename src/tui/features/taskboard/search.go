package taskboard

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/widgets"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Search struct {
	*tview.Flex
	Input   *tview.InputField
	Results *widgets.RowList[Row]
	open    func(int)
	cancel  func()
}

func NewSearch(open func(int), cancel func()) *Search {
	s := &Search{
		Flex:    tview.NewFlex().SetDirection(tview.FlexRow),
		Input:   tview.NewInputField().SetLabel("検索  ").SetPlaceholder("作業内容 / #番号"),
		Results: widgets.NewRowList[Row](),
		open:    open,
		cancel:  cancel,
	}
	s.Results.SetSelectedFocusOnly(false)
	s.AddItem(s.Input, 1, 0, true).AddItem(s.Results, 0, 1, false)
	return s
}

func (s *Search) Render(cards []board.Card, projects []string, dir string) {
	query := strings.ToLower(strings.TrimSpace(s.Input.GetText()))
	id, _ := strconv.Atoi(strings.TrimPrefix(query, "#"))
	names := projectNames(projects)
	var rows []Row
	for _, c := range cards {
		if !c.IsManual() || LaneFor(c) < 0 || (dir != "" && dir != c.Dir) {
			continue
		}
		if c.ID == id || strings.Contains(strings.ToLower(c.Prompt), query) {
			rows = append(rows, Row{Card: c, project: names[c.Dir]})
		}
	}
	s.Results.SetRows(rows, func(a, b Row) bool { return a.Card.ID == b.Card.ID }, func(row Row) (string, string) {
		title, subtitle := row.Labels()
		return title, subtitle + "  " + taskLanes[LaneFor(row.Card)].name
	})
	title := fmt.Sprintf(" 検索結果 %d件 ", len(rows))
	if len(rows) == 0 {
		title = " 該当するタスクはありません "
	}
	s.Results.SetTitle(title)
}

func (s *Search) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEscape:
		s.cancel()
	case tcell.KeyEnter:
		if row, ok := s.Results.Selected(); ok {
			s.open(row.Card.ID)
		}
	case tcell.KeyDown, tcell.KeyUp, tcell.KeyPgUp, tcell.KeyPgDn:
		s.Results.InputHandler()(event, nil)
	default:
		return event
	}
	return nil
}

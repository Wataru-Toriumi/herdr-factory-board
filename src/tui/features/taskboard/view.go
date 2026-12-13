package taskboard

import (
	"fmt"
	"slices"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/widgets"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ListHint = "v 詳細  / 検索  w 承認待ち  n 追加  p プロジェクト  ? ヘルプ  Tab 切替  ←→ 列  ↑↓ 選択  Enter 操作  q 閉じる"

type View struct {
	*tview.Flex
	mode      Mode
	columns   []int
	lists     [LaneCount]*widgets.RowList[Row]
	lane      int
	compact   bool
	execute   func(string)
	focusLane func(tview.Primitive)
}

func NewView(mode Mode, execute func(string), focusLane func(tview.Primitive)) *View {
	columns := mode.columns()
	v := &View{Flex: tview.NewFlex(), mode: mode, columns: columns, lane: columns[0], execute: execute, focusLane: focusLane}
	for _, i := range v.columns {
		v.lists[i] = widgets.NewRowList[Row]()
		v.lists[i].SetTitleColor(taskLanes[i].color)
		v.lists[i].SetBorderPadding(0, 0, 3, 1)
	}
	v.layoutColumns()
	return v
}

func (v *View) Resize(width int) {
	if narrow := width < 17*len(v.columns); narrow != v.compact {
		v.compact = narrow
		v.layoutColumns()
	}
}

func (v *View) Lane() int                           { return v.lane }
func (v *View) List(lane int) *widgets.RowList[Row] { return v.lists[lane] }

func (v *View) Focus(delegate func(tview.Primitive)) {
	delegate(v.lists[v.lane])
}

func (v *View) layoutColumns() {
	v.Flex.Clear()
	for _, i := range v.columns {
		if !v.compact || i == v.lane {
			v.Flex.AddItem(v.lists[i], 0, 1, false)
		}
	}
}

func (v *View) SelectedCard() (board.Card, bool) {
	row, ok := v.lists[v.lane].Selected()
	return row.Card, ok
}

func (v *View) Render(cards []board.Card, projects []string, dir string) {
	selected, _ := v.SelectedCard()
	model := v.mode.Build(cards, projects, dir, v.lane, selected.ID)
	for _, lane := range v.columns {
		rows := model.Rows[lane]
		list := v.lists[lane]
		if !slices.EqualFunc(list.Rows(), rows, func(a, b Row) bool {
			return a.project == b.project && a.Card.Equal(b.Card)
		}) {
			index := list.GetCurrentItem()
			if lane == model.SelectedLane && model.SelectedRow >= 0 {
				index = model.SelectedRow
			}
			list.ReplaceRows(rows, index, Row.Labels)
		}
		list.SetTitle(fmt.Sprintf(" %s %d ", taskLanes[lane].name, len(rows)))
	}
	v.selectLane(model.SelectedLane)
}

func (v *View) selectLane(lane int) {
	if v.lane != lane {
		v.lane = lane
		v.layoutColumns()
		// 入力欄や詳細画面を操作中でも、戻ったときに表示する列は更新する。
		v.focusLane(v.lists[lane])
	}
	for _, i := range v.columns {
		border := tcell.ColorDarkSlateGray
		if i == v.lane {
			border = taskLanes[i].color
		}
		v.lists[i].SetBorderColor(border)
	}
}

func (v *View) moveLane(step int) {
	count := len(v.columns)
	current := slices.Index(v.columns, v.lane)
	next := (current + step + count) % count
	v.selectLane(v.columns[next])
}

func (v *View) HandleKey(event *tcell.EventKey) bool {
	switch event.Key() {
	case tcell.KeyLeft:
		v.moveLane(-1)
	case tcell.KeyRight:
		v.moveLane(1)
	case tcell.KeyEnter:
		v.activateCard()
	case tcell.KeyRune:
		if event.Rune() != 'v' {
			return false
		}
		if c, ok := v.SelectedCard(); ok {
			v.execute(fmt.Sprintf("result %d", c.ID))
		}
	default:
		return false
	}
	return true
}

func (v *View) activateCard() {
	c, ok := v.SelectedCard()
	if !ok {
		return
	}
	action := "result"
	switch {
	case c.Status == board.Todo && v.mode == Manual:
		action = "start"
	case c.Status == board.Running:
		action = "open"
	}
	v.execute(fmt.Sprintf("%s %d", action, c.ID))
}

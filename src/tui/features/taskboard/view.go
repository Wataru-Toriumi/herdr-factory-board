package taskboard

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/widgets"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/rivo/uniseg"
)

type View struct {
	*tview.Flex
	mode                     Mode
	columns                  []int
	lists                    [LaneCount]*widgets.RowList[Row]
	lane                     int
	firstColumn, columnCount int
	listView                 bool
	listOffset               int
	pageSize                 int
	showingElapsed           bool
	execute                  func(string, board.Card)
	focusLane                func(tview.Primitive)
}

func NewView(mode Mode, execute func(string, board.Card), focusLane func(tview.Primitive)) *View {
	columns := mode.columns()
	v := &View{Flex: tview.NewFlex(), mode: mode, columns: columns, columnCount: len(columns), lane: columns[0], execute: execute, focusLane: focusLane}
	for _, i := range v.columns {
		v.lists[i] = widgets.NewRowList[Row]()
	}
	v.layoutColumns()
	return v
}

func (v *View) Resize(width int) {
	count := len(v.columns)
	if v.mode == Manual {
		switch {
		case width < 60:
			count = 1
		case width < 100:
			count = 3
		case width < 140:
			count = 5
		}
	} else if width < 17*count {
		count = 1
	}
	if count != v.columnCount {
		v.columnCount = count
		v.layoutColumns()
	}
}

func (v *View) ListView() bool { return v.listView }

func (v *View) SetListView(enabled bool) {
	if v.mode != Manual {
		return
	}
	v.listView = enabled
	v.ensureSelection()
}

// 右ペインには必ず左の一覧で選べるカードを出す。ボードでは空の列にも移動できる。
func (v *View) ensureSelection() {
	if v.listView && v.lists[v.lane].GetItemCount() == 0 {
		v.moveLane(1)
	}
}

func (v *View) Lane() int                           { return v.lane }
func (v *View) List(lane int) *widgets.RowList[Row] { return v.lists[lane] }

func (v *View) Focus(delegate func(tview.Primitive)) {
	delegate(v.lists[v.lane])
}

func (v *View) layoutColumns() {
	v.Flex.Clear()
	// 選択列が表示範囲の端を越えたときだけ横にスクロールする。
	index := slices.Index(v.columns, v.lane)
	v.firstColumn = min(len(v.columns)-v.columnCount, index, max(v.firstColumn, index-v.columnCount+1))
	for _, i := range v.visibleColumns() {
		v.Flex.AddItem(v.lists[i], 0, 1, false)
	}
}

func (v *View) visibleColumns() []int {
	return v.columns[v.firstColumn : v.firstColumn+v.columnCount]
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
	}
	v.selectLane(model.SelectedLane)
	v.ensureSelection()
}

func (v *View) selectLane(lane int) {
	if v.lane != lane {
		v.lane = lane
		v.layoutColumns()
		// 入力欄や詳細画面を操作中でも、戻ったときに表示する列は更新する。
		v.focusLane(v.lists[lane])
	}
}

func (v *View) moveLane(step int) {
	count := len(v.columns)
	current := slices.Index(v.columns, v.lane)
	for i := 0; i < count; i++ {
		current = (current + step + count) % count
		lane := v.columns[current]
		if !v.listView || v.lists[lane].GetItemCount() > 0 {
			v.selectLane(lane)
			return
		}
	}
}

func (v *View) HandleKey(event *tcell.EventKey) bool {
	if v.listView && v.navigateList(event.Key()) {
		return true
	}
	switch event.Key() {
	case tcell.KeyPgUp, tcell.KeyPgDn:
		list := v.lists[v.lane]
		step := v.pageSize
		if event.Key() == tcell.KeyPgUp {
			step = -step
		}
		list.SetCurrentItem(max(0, list.GetCurrentItem()+step))
	case tcell.KeyLeft:
		v.moveLane(-1)
	case tcell.KeyRight:
		v.moveLane(1)
	case tcell.KeyEnter:
		if c, ok := v.SelectedCard(); ok {
			action, _ := v.enterAction(c)
			v.execute(action, c)
		}
	case tcell.KeyRune:
		if event.Rune() != 'v' {
			return false
		}
		if c, ok := v.SelectedCard(); ok {
			v.execute("result", c)
		}
	default:
		return false
	}
	return true
}

func (v *View) enterAction(c board.Card) (string, string) {
	switch {
	case c.Status == board.Todo && v.mode == Manual:
		return "start", "直接実行"
	case c.Status == board.Running:
		return "open", "担当ペインへ"
	default:
		return "result", "詳細"
	}
}

func (v *View) Hint(width int) string {
	var hint strings.Builder
	if c, ok := v.SelectedCard(); ok {
		action, label := v.enterAction(c)
		if action == "result" {
			hint.WriteString("Enter / v 詳細")
		} else {
			hint.WriteString("Enter " + label + "  v 詳細")
		}
	}
	used := uniseg.StringWidth(hint.String())
	for _, key := range []string{"V 表示切替", "↑↓ 選択", "←→ 列", "/ 検索", "? ヘルプ", "w 承認待ち", "n 追加", "p プロジェクト", "Tab 切替", "W Worktree", "q 閉じる", "Ctrl+G 既定の担当"} {
		n := uniseg.StringWidth(key)
		if used > 0 {
			if used+2+n > width {
				break
			}
			hint.WriteString("  ")
			used += 2
		}
		hint.WriteString(key)
		used += n
	}
	return hint.String()
}

func (v *View) LayoutLabel() string {
	if v.listView {
		_, total := v.listPosition()
		return fmt.Sprintf("リスト  %d件", total)
	}
	if v.columnCount == len(v.columns) {
		return fmt.Sprintf("ボード  全%d列", v.columnCount)
	}
	if v.columnCount == 1 {
		return fmt.Sprintf("ボード  %d/%d列", v.firstColumn+1, len(v.columns))
	}
	return fmt.Sprintf("ボード  %d–%d/%d列", v.firstColumn+1, v.firstColumn+v.columnCount, len(v.columns))
}

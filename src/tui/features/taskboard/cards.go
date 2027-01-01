package taskboard

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

var (
	canvasStyle     = tcell.StyleDefault.Background(tcell.NewHexColor(0x10141b))
	cardSurface     = tcell.NewHexColor(0x1c232e)
	selectedSurface = tcell.NewHexColor(0x1c3939)
	title           = canvasStyle.Foreground(tcell.NewHexColor(0xe7edf3)).Bold(true)
	muted           = canvasStyle.Foreground(tcell.NewHexColor(0xaab6c6))
	rule            = canvasStyle.Foreground(tcell.NewHexColor(0x394555))
	accent          = canvasStyle.Foreground(tcell.NewHexColor(0x80e3c5))
	waiting         = canvasStyle.Foreground(tcell.NewHexColor(0xf4c575))
	active          = canvasStyle.Foreground(tcell.NewHexColor(0x94c2ff))
	failure         = canvasStyle.Foreground(tcell.NewHexColor(0xfa9387))
)

func statusLabel(c board.Card) (string, tcell.Style) {
	switch c.Status {
	case board.Todo:
		if c.SourceScheduleID() > 0 {
			return "起動待ち", waiting
		}
		return "未着手", muted
	case board.Starting:
		return "起動中", active
	case board.Running:
		if phase := c.PhaseLabel(); phase != "" {
			return phase, active
		}
		return "実行中", active
	case board.AwaitingDesignReview:
		return "要承認", waiting
	case board.AwaitingResultReview:
		return "要確認", waiting
	case board.Failed:
		return c.PhaseLabel(), failure
	case board.Canceled:
		return "中止", muted
	default:
		return "完了", accent
	}
}

// 画面に表示した経過時間だけを定期更新の対象にする。
func (v *View) ShowingElapsed() bool { return v.showingElapsed }

func (v *View) elapsed(c board.Card) string {
	if c.Status != board.Running || c.StartedAt.IsZero() {
		return ""
	}
	v.showingElapsed = true
	return max(0, time.Since(c.StartedAt).Truncate(time.Second)).String()
}

func (v *View) Draw(screen tcell.Screen) {
	x, y, w, h := v.GetInnerRect()
	v.showingElapsed = false
	if w <= 0 || h <= 0 {
		return
	}
	a := area{screen, x, y, w, h}
	a.fill(0, h, ' ', canvasStyle)
	if v.listView {
		v.drawList(a)
		return
	}
	if v.mode == Manual && h >= 8 {
		a.height -= 3
		v.drawSummary(area{screen, x, y + a.height, w, 3})
	}
	columns := v.visibleColumns()
	for i, lane := range columns {
		left, right := w*i/len(columns), w*(i+1)/len(columns)
		v.drawLane(area{screen, x + left, y, max(0, right-left-1), a.height}, lane)
	}
}

func (v *View) drawLane(a area, lane int) {
	list := v.lists[lane]
	heading, bar, name := muted, rule, taskLanes[lane]
	if v.lane == lane {
		heading, bar, name = accent.Bold(true), accent, "› "+name
	}
	count := strconv.Itoa(list.GetItemCount())
	a.line(0, 0, a.width-len(count)-1, name, heading)
	a.line(0, a.width-len(count), len(count), count, heading)
	a.fill(1, 1, '─', bar)
	// 一覧のフォーカスと選択行を使い、カード間に1行空ける。
	visible := max(1, (a.height-1)/4)
	list.SetRect(a.x, a.y, a.width, a.height)
	first, _ := list.GetOffset()
	first = scrollOffset(first, list.GetCurrentItem(), list.GetItemCount(), visible)
	list.SetOffset(first, 0)
	if lane == v.lane {
		v.pageSize = visible
	}
	for i := first; i < min(first+visible, list.GetItemCount()); i++ {
		top := 2 + 4*(i-first)
		selected := list.HasFocus() && i == list.GetCurrentItem()
		v.drawCard(area{a.screen, a.x, a.y + top, a.width, min(3, a.height-top)}, list.Rows()[i], selected)
	}
}

func (a area) surface(selected bool) (tcell.Color, tcell.Style) {
	bg, ink := cardSurface, muted
	if selected {
		bg, ink = selectedSurface, accent
	}
	a.fill(0, a.height, ' ', tcell.StyleDefault.Background(bg))
	if selected {
		for y := 0; y < a.height; y++ {
			a.line(y, 0, 1, "▌", accent.Background(bg))
		}
	}
	return bg, ink.Background(bg)
}

func (v *View) drawCard(a area, row Row, selected bool) {
	c := row.Card
	bg, ink := a.surface(selected)
	id := fmt.Sprintf("#%d", c.ID)
	label, style := statusLabel(c)
	switch {
	case c.Status == board.Todo && v.mode == Manual, c.Status == board.Done:
		label = ""
	case c.Status == board.Running && v.mode == Manual:
		if d := v.elapsed(c); d != "" {
			label = d
		}
	}
	w := a.width - 2
	if c.Status == board.Failed && uniseg.StringWidth(label)+len(id)+1 > w {
		label = "失敗"
	}
	a.line(0, 1, w, id, ink)
	start := max(len(id)+2, 1+w-uniseg.StringWidth(label))
	a.line(0, start, w+1-start, label, style.Background(bg))
	a.line(1, 1, w, c.Prompt, title.Background(bg))
	project := row.project
	if project == "" && c.Dir != "" {
		project = filepath.Base(c.Dir)
	}
	if v.mode == RunHistory {
		source := c.Source
		if source == "" {
			source = fmt.Sprintf("定期 #%d", c.ScheduleID)
		}
		project = source + "  " + project
	}
	a.line(2, 1, w, project, muted.Background(bg))
}

func (v *View) drawSummary(a area) {
	c, ok := v.SelectedCard()
	a.fill(0, 1, '─', rule)
	if !ok {
		return
	}
	id := fmt.Sprintf("#%d", c.ID)
	metadata := board.AgentLabel(c.Agent) + "  " + c.ExecutionDir()
	a.line(1, 1, a.width-2, id, accent.Bold(true))
	a.line(1, len(id)+3, a.width-len(id)-4, c.Prompt, title)
	_, rest, _ := strings.Cut(c.Prompt, "\n")
	if metaWidth := uniseg.StringWidth(metadata); rest != "" && metaWidth <= a.width/2 {
		a.line(2, 1, a.width-metaWidth-4, rest, muted)
		a.line(2, a.width-metaWidth-1, metaWidth, metadata, muted)
	} else {
		a.line(2, 1, a.width-2, metadata, muted)
	}
}

package taskboard

import (
	"fmt"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/gdamore/tcell/v2"
)

// リストでも各列の選択位置を共有し、全工程を通した行番号だけを変換する。
func (v *View) listPosition() (current, total int) {
	for _, lane := range v.columns {
		if lane == v.lane {
			current = total + v.lists[lane].GetCurrentItem()
		}
		total += v.lists[lane].GetItemCount()
	}
	return current, total
}

func (v *View) navigateList(key tcell.Key) bool {
	current, count := v.listPosition()
	switch key {
	case tcell.KeyUp:
		current--
	case tcell.KeyDown:
		current++
	case tcell.KeyPgUp:
		current -= v.pageSize
	case tcell.KeyPgDn:
		current += v.pageSize
	case tcell.KeyHome:
		current = 0
	case tcell.KeyEnd:
		current = count - 1
	default:
		return false
	}
	current = max(0, min(current, count-1))
	for _, lane := range v.columns {
		list := v.lists[lane]
		if current < list.GetItemCount() {
			list.SetCurrentItem(current)
			v.selectLane(lane)
			break
		}
		current -= list.GetItemCount()
	}
	return true
}

func (v *View) drawList(a area) {
	left, preview := a, a
	if a.width >= 64 {
		left.width = a.width * 55 / 100
		preview.x += left.width + 2
		preview.width -= left.width + 3
		for y := 0; y < a.height; y++ {
			a.line(y, left.width, 1, "│", rule)
		}
	} else {
		left.height = min(a.height, max(3, a.height/2))
		preview.y += left.height
		preview.height -= left.height
	}
	left.line(0, 1, 6, "番号", muted)
	left.line(0, 8, 10, "状態", muted)
	left.line(0, 19, left.width-20, "依頼内容", muted)
	left.fill(1, 1, '─', rule)
	current, count := v.listPosition()
	if left.height <= 2 {
		return
	}
	if count == 0 {
		left.line(2, 1, left.width-1, "タスクがありません", muted)
		return
	}
	v.pageSize = max(1, left.height-2)
	v.listOffset = scrollOffset(v.listOffset, current, count, v.pageSize)
	// 表示のたびに全カードを複製せず、表示行と重なる範囲だけを描画する。
	base := 0
	for _, lane := range v.columns {
		list := v.lists[lane]
		start := max(0, v.listOffset-base)
		end := min(list.GetItemCount(), v.listOffset+v.pageSize-base)
		for i := start; i < end; i++ {
			line := area{left.screen, left.x, left.y + 2 + base + i - v.listOffset, left.width - 1, 1}
			line.drawListRow(list.Rows()[i].Card, list.HasFocus() && i == list.GetCurrentItem())
		}
		base += list.GetItemCount()
	}
	if c, ok := v.SelectedCard(); ok {
		v.drawPreview(preview, c)
	}
}

func (a area) drawListRow(c board.Card, selected bool) {
	bg, ink := a.surface(selected)
	label, style := statusLabel(c)
	a.line(0, 1, 6, fmt.Sprintf("#%d", c.ID), ink)
	a.line(0, 8, 10, label, style.Background(bg))
	a.line(0, 19, a.width-19, c.Prompt, title.Background(bg).Bold(selected))
}

func (v *View) drawPreview(a area, c board.Card) {
	label, style := statusLabel(c)
	id := fmt.Sprintf("#%d", c.ID)
	a.line(0, 0, a.width, id, accent.Bold(true))
	a.line(0, len(id)+2, a.width-len(id)-2, label, style)
	a.fill(1, 1, '─', rule)
	a.line(2, 0, a.width, "担当    "+board.AgentLabel(c.Agent), muted)
	a.line(3, 0, a.width, "作業先  "+c.ExecutionDir(), muted)
	var heading, body string
	switch c.Status {
	case board.AwaitingDesignReview:
		heading, body = "設計案", c.Design
	case board.AwaitingResultReview:
		heading, body = "実装結果", c.Result
	case board.Failed:
		heading, body = "エラー", c.Result
	case board.Done:
		heading, body = "実行結果", c.Result
	case board.Running:
		if elapsed := v.elapsed(c); elapsed != "" {
			a.line(4, 0, a.width, "経過時間  "+elapsed, active)
		}
	}
	height := a.height - 5
	if heading != "" {
		// 長い依頼でも判断に必要な結果を同じ画面に残す。
		height = min(4, max(1, height/3))
		y := 5 + height
		if a.height-y > 3 {
			y++
		}
		a.line(y, 0, a.width, heading, style.Bold(true))
		a.paragraph(y+1, a.height-y-1, body, title.Bold(false))
	}
	a.paragraph(5, height, c.Prompt, title)
}

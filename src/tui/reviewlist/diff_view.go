package reviewlist

import (
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type DiffView struct {
	*tview.Flex
	Lines  *tview.List
	rows   []diffRow
	Editor *tview.TextArea
}

func NewDiffView() *DiffView {
	v := &DiffView{
		Flex:  tview.NewFlex().SetDirection(tview.FlexRow),
		Lines: tview.NewList().ShowSecondaryText(false).SetHighlightFullLine(true).SetWrapAround(false),
	}
	// 差分をテキスト表示していたときの移動キーも受け付ける。
	movement := map[rune]tcell.Key{'j': tcell.KeyDown, 'k': tcell.KeyUp, 'h': tcell.KeyLeft, 'l': tcell.KeyRight, 'g': tcell.KeyHome, 'G': tcell.KeyEnd}
	v.Lines.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlF:
			return tcell.NewEventKey(tcell.KeyPgDn, 0, 0)
		case tcell.KeyCtrlB:
			return tcell.NewEventKey(tcell.KeyPgUp, 0, 0)
		case tcell.KeyRune:
			if key, ok := movement[event.Rune()]; ok {
				return tcell.NewEventKey(key, 0, 0)
			}
		}
		return event
	})
	v.Lines.SetBorder(true).SetTitle(" PR の差分 ")
	v.AddItem(v.Lines, 0, 1, true)
	v.Message("GitHub から差分を取得中…")
	return v
}

func (v *DiffView) Message(msg string) {
	v.rows = nil
	v.Lines.Clear().AddItem(tview.Escape(msg), "", 0, nil)
}

func (v *DiffView) Load(diff string) {
	v.rows = diffRows(diff)
	if len(v.rows) == 0 {
		v.Message("表示する差分はありません")
		return
	}
	v.Lines.Clear()
	for _, row := range v.rows {
		v.Lines.AddItem(row.text, "", 0, nil)
	}
}

func (v *DiffView) Target() (github.DiffLine, bool) {
	i := v.Lines.GetCurrentItem()
	if i < 0 || i >= len(v.rows) {
		return github.DiffLine{}, false
	}
	t := v.rows[i].target
	return t, t.Path != "" && t.Line > 0
}

func (v *DiffView) Edit(title string) {
	v.Editor = tview.NewTextArea()
	v.Editor.SetBorder(true).SetTitle(tview.Escape(title))
	v.AddItem(v.Editor, 5, 0, false)
}

func (v *DiffView) CloseEditor() {
	v.RemoveItem(v.Editor)
	v.Editor = nil
}

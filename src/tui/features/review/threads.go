package review

import (
	"fmt"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/rivo/tview"
)

// threadsView は選択中のスレッドの全文を表示し、返信中も会話を読めるようにする。
type threadsView struct {
	*tview.Flex
	List           *tview.List
	Body           *tview.TextView
	Editor         *tview.TextArea
	threads        []github.ReviewThread
	all            []github.ReviewThread
	unresolvedOnly bool
}

func newThreadsView() *threadsView {
	v := &threadsView{
		Flex: tview.NewFlex().SetDirection(tview.FlexRow),
		List: tview.NewList().ShowSecondaryText(false).SetWrapAround(false).SetHighlightFullLine(true),
		Body: tview.NewTextView().SetWordWrap(true),
	}
	v.List.SetBorder(true).SetTitle(" レビューコメント ")
	v.Body.SetBorder(true).SetTitle(" スレッド ")
	v.Body.SetText("GitHub からレビューコメントを取得中…")
	v.AddItem(v.List, 0, 1, true).AddItem(v.Body, 0, 2, false)
	v.List.SetChangedFunc(func(i int, _, _ string, _ rune) { v.show(i) })
	return v
}

func (v *threadsView) Load(threads []github.ReviewThread, selectedID int64) {
	v.all = threads
	v.List.Clear()
	v.threads = nil
	label := "すべて"
	if v.unresolvedOnly {
		label = "未解決のみ"
	}
	for _, t := range threads {
		if v.unresolvedOnly && (t.Resolved == nil || *t.Resolved) {
			continue
		}
		v.threads = append(v.threads, t)
	}
	v.List.SetTitle(fmt.Sprintf(" レビューコメント · %s %d件 ", label, len(v.threads)))
	if len(v.threads) == 0 {
		if v.unresolvedOnly {
			v.Body.SetText("未解決と確認できたスレッドはありません。f で全件を表示します")
			return
		}
		v.Body.SetText("レビューコメントはありません")
		return
	}
	selected := 0
	for i, thread := range v.threads {
		v.List.AddItem(tview.Escape(threadTitle(thread)), "", 0, nil)
		if thread.ID == selectedID {
			selected = i
		}
	}
	v.List.SetCurrentItem(selected)
	v.show(selected)
}

func threadTitle(thread github.ReviewThread) string {
	c := thread.Root
	if c.ID == 0 && len(thread.Replies) > 0 {
		c = thread.Replies[0]
	}
	location := c.Path
	switch {
	case c.Line > 0:
		location += fmt.Sprintf(":%d", c.Line)
	case c.OriginalLine > 0:
		location += fmt.Sprintf(":%d（以前の差分）", c.OriginalLine)
	}

	var state string
	switch {
	case thread.Resolved == nil:
		state = "状態不明"
	case *thread.Resolved:
		state = "解決済み"
	default:
		state = "未解決"
	}
	return fmt.Sprintf("%s  %s  @%s  %s", state, location, c.User.Login, strings.Join(strings.Fields(c.Body), " "))
}

func (v *threadsView) SelectedID() int64 {
	i := v.List.GetCurrentItem()
	if i < 0 || i >= len(v.threads) {
		return 0
	}
	return v.threads[i].ID
}

func (v *threadsView) show(i int) {
	if i < 0 || i >= len(v.threads) {
		return
	}
	t := v.threads[i]
	var body strings.Builder
	if t.Root.ID != 0 {
		fmt.Fprintf(&body, "@%s\n%s", t.Root.User.Login, t.Root.Body)
	}
	for _, c := range t.Replies {
		fmt.Fprintf(&body, "\n\n↳ @%s\n%s", c.User.Login, c.Body)
	}
	v.Body.SetText(body.String()).ScrollToBeginning()
}

func (v *threadsView) Edit() {
	v.Editor = tview.NewTextArea()
	v.Editor.SetBorder(true).SetTitle(" スレッドに返信 ")
	v.AddItem(v.Editor, 5, 0, false)
}

func (v *threadsView) CloseEditor() {
	v.RemoveItem(v.Editor)
	v.Editor = nil
}

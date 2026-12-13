package review

import (
	"fmt"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const reviewEditorHint = "Enter 改行  Ctrl+S 確認画面へ  Esc 取消"

func (d *diffSession) eventLabel() string {
	if d.event == github.Approve {
		return "承認（Approve）"
	}
	return "変更依頼（Request changes）"
}

func (u *Tab) confirmReview() {
	d := u.diff
	body := d.Editor.GetText()
	if strings.TrimSpace(body) == "" {
		if d.event == github.RequestChanges {
			u.notice.SetText("変更依頼の本文を入力してください")
			return
		}
		body = "（本文なし）"
	}
	preview := tview.NewTextView().SetWordWrap(true)
	preview.SetBorder(true).SetTitle(" GitHub にレビューを送信 ")
	preview.SetText(fmt.Sprintf("%s#%d\n%s\n\n%s", d.pr.Repository.NameWithOwner, d.pr.Number, d.eventLabel(), body))
	u.AddAndSwitchToPage("review-confirm", preview, true)
	u.app.SetFocus(preview)
	u.hint.SetText("↑↓ 本文を確認  Enter GitHub に送信  Esc 編集に戻る")
	u.notice.SetText("")
}

func (u *Tab) confirmKey(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEscape, tcell.KeyEnter:
		u.RemovePage("review-confirm").SwitchToPage("review-diff")
		u.app.SetFocus(u.diff.Editor)
		if event.Key() == tcell.KeyEnter {
			u.submitReview()
		} else {
			u.hint.SetText(reviewEditorHint)
		}
		return nil
	}
	return event
}

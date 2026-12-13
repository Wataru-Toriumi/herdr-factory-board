package review

import (
	"context"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/gdamore/tcell/v2"
)

const threadHint = "f 未解決/全件  ↑↓ スレッド選択  PgUp/PgDn 本文  r 返信  Ctrl+R 更新  Esc 差分へ"
const replyHint = "Enter 改行  PgUp/PgDn 本文  Ctrl+S GitHub に返信  Esc 取消"

type threadSession struct {
	*threadsView
	ctx              context.Context
	cancel           context.CancelFunc
	pr               github.PullRequest
	loading, sending bool
	replyTo          int64
}

func (u *Tab) openReviewThreads() {
	d := u.diff
	ctx, cancel := context.WithCancel(d.ctx)
	t := &threadSession{threadsView: newThreadsView(), ctx: ctx, cancel: cancel, pr: d.pr}
	u.threads = t
	u.Pages.AddAndSwitchToPage("review-threads", t.threadsView, true)
	u.app.SetFocus(t.List)
	u.hint.SetText(threadHint)
	u.loadThreads("")
}

// 投稿成功後の再取得が失敗しても、返信そのものの結果は画面に残す。
func (u *Tab) loadThreads(status string) {
	t := u.threads
	t.loading = true
	u.notice.SetText(status + "レビューコメントを取得中…")
	go func() {
		threads, err := github.ReviewThreads(t.ctx, t.pr)
		if t.ctx.Err() != nil {
			return
		}
		u.app.QueueUpdateDraw(func() {
			if t.ctx.Err() != nil {
				return
			}
			t.loading = false
			if err != nil {
				if len(threads) > 0 {
					t.unresolvedOnly = false
					t.Load(threads, t.SelectedID())
					u.notice.SetText(status + err.Error())
					return
				}
				message := "取得に失敗しました: " + err.Error()
				if t.List.GetItemCount() == 0 {
					t.Body.SetText(message)
				}
				u.notice.SetText(status + message)
				return
			}
			t.Load(threads, t.SelectedID())
			u.notice.SetText(status)
		})
	}()
}

func (u *Tab) threadsKey(event *tcell.EventKey) *tcell.EventKey {
	t := u.threads
	if t.sending {
		return nil
	}
	key := event.Key()
	if key == tcell.KeyPgUp || key == tcell.KeyPgDn {
		t.Body.InputHandler()(event, nil)
		return nil
	}
	if t.Editor != nil {
		switch key {
		case tcell.KeyCtrlS:
			u.sendReviewReply()
		case tcell.KeyEscape:
			u.closeReplyEditor()
			u.notice.SetText("")
		default:
			return event
		}
		return nil
	}
	switch {
	case key == tcell.KeyEscape:
		t.cancel()
		u.threads = nil
		u.Pages.RemovePage("review-threads").SwitchToPage("review-diff")
		u.app.SetFocus(u.diff.Lines)
		u.hint.SetText(diffHint)
		u.notice.SetText("")
	case key == tcell.KeyCtrlR:
		if !t.loading {
			u.loadThreads("")
		}
	case key == tcell.KeyRune && event.Rune() == 'f':
		if !t.loading {
			t.unresolvedOnly = !t.unresolvedOnly
			t.Load(t.all, t.SelectedID())
		}
	case key == tcell.KeyRune && event.Rune() == 'r':
		if t.loading || t.SelectedID() == 0 {
			return nil
		}
		t.replyTo = t.SelectedID()
		t.Edit()
		u.app.EnablePaste(true).SetFocus(t.Editor)
		u.notice.SetText("")
		u.hint.SetText(replyHint)
	default:
		return event
	}
	return nil
}

func (u *Tab) closeReplyEditor() {
	t := u.threads
	t.CloseEditor()
	u.app.EnablePaste(false).SetFocus(t.List)
	u.hint.SetText(threadHint)
}

func (u *Tab) sendReviewReply() {
	t := u.threads
	body := t.Editor.GetText()
	if strings.TrimSpace(body) == "" {
		u.notice.SetText("返信を入力してください")
		return
	}
	t.sending = true
	u.app.EnablePaste(false)
	u.notice.SetText("GitHub に返信中…")
	u.hint.SetText("")
	go func() {
		err := github.ReplyToReview(t.ctx, t.pr, t.replyTo, body)
		if t.ctx.Err() != nil {
			return
		}
		u.app.QueueUpdateDraw(func() {
			if t.ctx.Err() != nil {
				return
			}
			t.sending = false
			if err != nil {
				u.app.EnablePaste(true)
				u.notice.SetText("返信の投稿を確認できませんでした: " + err.Error())
				u.hint.SetText(replyHint)
				return
			}
			u.closeReplyEditor()
			u.loadThreads("返信を投稿しました。")
		})
	}()
}

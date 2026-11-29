package app

import (
	"context"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/reviewlist"
	"github.com/gdamore/tcell/v2"
)

const threadHint = "↑↓ スレッド選択  PgUp/PgDn 本文  r 返信  Ctrl+R 更新  Esc 差分へ"
const replyHint = "Enter 改行  PgUp/PgDn 本文  Ctrl+S GitHub に返信  Esc 取消"

type reviewThreads struct {
	*reviewlist.Threads
	ctx              context.Context
	cancel           context.CancelFunc
	pr               github.PullRequest
	loading, sending bool
	replyTo          int64
}

func (u *boardUI) openReviewThreads() {
	d := u.reviewDiff
	ctx, cancel := context.WithCancel(d.ctx)
	t := &reviewThreads{Threads: reviewlist.NewThreads(), ctx: ctx, cancel: cancel, pr: d.pr}
	u.reviewThreads = t
	u.pages.AddAndSwitchToPage("review-threads", t.Threads, true)
	u.app.SetFocus(t.List)
	u.hint.SetText(threadHint)
	u.loadThreads("")
}

// 投稿成功後の再取得が失敗しても、返信そのものの結果は画面に残す。
func (u *boardUI) loadThreads(status string) {
	t := u.reviewThreads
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

func (u *boardUI) reviewThreadsKey(event *tcell.EventKey) *tcell.EventKey {
	t := u.reviewThreads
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
		u.reviewThreads = nil
		u.pages.RemovePage("review-threads").SwitchToPage("review-diff")
		u.app.SetFocus(u.reviewDiff.Lines)
		u.hint.SetText(diffHint)
		u.notice.SetText("")
	case key == tcell.KeyCtrlR:
		if !t.loading {
			u.loadThreads("")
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

func (u *boardUI) closeReplyEditor() {
	t := u.reviewThreads
	t.CloseEditor()
	u.app.EnablePaste(false).SetFocus(t.List)
	u.hint.SetText(threadHint)
}

func (u *boardUI) sendReviewReply() {
	t := u.reviewThreads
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

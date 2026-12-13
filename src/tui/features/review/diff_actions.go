package review

import (
	"context"
	"fmt"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/gdamore/tcell/v2"
)

const diffHint = "a 承認  r 変更依頼  t スレッド  c コメント  ↑↓ 行選択  ←→ 横移動  PgUp/PgDn ページ移動  Esc 一覧へ"

// 行コメントは PR 全体のレビュー種別を持たない。
const lineComment github.ReviewEvent = ""

type diffSession struct {
	*diffView
	pr          github.PullRequest
	ctx         context.Context
	cancel      context.CancelFunc
	revision    github.Revision
	commentLine github.DiffLine
	sending     bool
	event       github.ReviewEvent
}

func (u *Tab) openReviewDiff(pr github.PullRequest) {
	ctx, cancel := context.WithCancel(u.ctx)
	d := &diffSession{diffView: newDiffView(), pr: pr, ctx: ctx, cancel: cancel}
	u.diff = d
	u.Pages.AddAndSwitchToPage("review-diff", d.diffView, true)
	u.app.SetFocus(d.Lines)
	u.context.SetText(u.Context())
	u.notice.SetText("")
	u.hint.SetText(diffHint)

	go func() {
		// 差分より先に版を取得し、投稿の直前にも同じ版かを確認する。
		revision, revisionErr := github.PullRequestRevision(ctx, pr)
		diff, err := github.PullRequestDiff(ctx, pr.URL)
		if ctx.Err() != nil {
			return
		}
		u.app.QueueUpdateDraw(func() {
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				d.Message("差分を取得できませんでした: " + err.Error())
				return
			}
			d.Load(diff)
			if revisionErr != nil {
				if u.activePage() == "review-diff" {
					u.notice.SetText("差分は閲覧専用です: " + revisionErr.Error())
				}
				return
			}
			d.revision = revision
		})
	}()
}

func (u *Tab) diffKey(event *tcell.EventKey) *tcell.EventKey {
	d := u.diff
	if d.sending {
		return nil
	}
	if d.Editor != nil {
		switch event.Key() {
		case tcell.KeyEscape:
			u.closeReviewEditor()
			u.notice.SetText("")
		case tcell.KeyCtrlS:
			if d.event != lineComment {
				u.confirmReview()
			} else {
				u.submitReview()
			}
		default:
			return event
		}
		return nil
	}
	if event.Key() == tcell.KeyEscape {
		d.cancel()
		u.diff = nil
		u.Pages.RemovePage("review-diff")
		u.notice.SetText("")
		u.Activate(u.listHint)
		return nil
	}
	if event.Key() != tcell.KeyRune {
		return event
	}
	switch event.Rune() {
	case 't':
		u.openReviewThreads()
	case 'a':
		u.openReviewEditor(github.Approve)
	case 'r':
		u.openReviewEditor(github.RequestChanges)
	case 'c':
		u.openReviewEditor(lineComment)
	default:
		return event
	}
	return nil
}

func (u *Tab) openReviewEditor(event github.ReviewEvent) {
	d := u.diff
	var line github.DiffLine
	if event == lineComment {
		var ok bool
		line, ok = d.Target()
		if !ok {
			u.notice.SetText("コメントする追加行・削除行・文脈行を選んでください")
			return
		}
	}
	if d.revision.HeadRefOid == "" {
		u.notice.SetText("PR の版を確認できません。差分を開き直してください")
		return
	}

	d.event, d.commentLine = event, line
	if event == lineComment {
		d.Edit(fmt.Sprintf(" コメント  %s:%d (%s) ", line.Path, line.Line, line.Side))
		u.hint.SetText("Enter 改行  Ctrl+S GitHub に投稿  Esc 取消")
	} else {
		d.Edit(" " + d.eventLabel() + " ")
		u.hint.SetText(reviewEditorHint)
	}
	u.app.EnablePaste(true).SetFocus(d.Editor)
	u.notice.SetText("")
}

func (u *Tab) closeReviewEditor() {
	d := u.diff
	d.CloseEditor()
	d.event = lineComment
	u.app.EnablePaste(false).SetFocus(d.Lines)
	u.hint.SetText(diffHint)
}

func (u *Tab) submitReview() {
	d := u.diff
	body := d.Editor.GetText()
	if d.event == lineComment && strings.TrimSpace(body) == "" {
		u.notice.SetText("コメントを入力してください")
		return
	}
	d.sending = true
	u.app.EnablePaste(false)
	u.notice.SetText("GitHub に投稿中…")
	u.hint.SetText("")
	go func() {
		var err error
		label := "レビューコメント"
		if d.event != lineComment {
			label = d.eventLabel()
			err = github.SubmitReview(d.ctx, d.pr, d.revision, d.event, body)
		} else {
			err = github.PostReviewComment(d.ctx, d.pr, d.revision, d.commentLine, body)
		}
		if d.ctx.Err() != nil {
			return
		}
		u.app.QueueUpdateDraw(func() {
			if d.ctx.Err() != nil {
				return
			}
			d.sending = false
			if err != nil {
				u.app.EnablePaste(true)
				if d.event != lineComment {
					u.hint.SetText(reviewEditorHint)
				} else {
					u.hint.SetText("Ctrl+S GitHub に投稿  Esc 取消")
				}
				u.notice.SetText(label + "の投稿を確認できませんでした: " + err.Error())
				return
			}
			u.closeReviewEditor()
			u.notice.SetText(label + "を投稿しました")
		})
	}()
}

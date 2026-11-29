package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/reviewlist"
	"github.com/gdamore/tcell/v2"
)

const diffHint = "t スレッド  c コメント  ↑↓ 行選択  ←→ 横移動  PgUp/PgDn ページ移動  Esc 一覧へ"

type reviewDiff struct {
	*reviewlist.DiffView
	pr          github.PullRequest
	ctx         context.Context
	cancel      context.CancelFunc
	revision    github.Revision
	commentLine github.DiffLine
	sending     bool
}

func (u *boardUI) openReviewDiff(pr github.PullRequest) {
	ctx, cancel := context.WithCancel(context.Background())
	d := &reviewDiff{DiffView: reviewlist.NewDiffView(), pr: pr, ctx: ctx, cancel: cancel}
	u.reviewDiff = d
	u.pages.AddAndSwitchToPage("review-diff", d.DiffView, true)
	u.app.SetFocus(d.Lines)
	u.context.SetText(fmt.Sprintf("%s#%d  %s", pr.Repository.NameWithOwner, pr.Number, pr.Title))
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

func (u *boardUI) reviewDiffKey(event *tcell.EventKey) *tcell.EventKey {
	d := u.reviewDiff
	if d.sending {
		return nil
	}
	if d.Editor != nil {
		switch event.Key() {
		case tcell.KeyEscape:
			u.closeReviewEditor()
			u.notice.SetText("")
		case tcell.KeyCtrlS:
			u.submitReviewComment()
		default:
			return event
		}
		return nil
	}
	switch {
	case event.Key() == tcell.KeyEscape:
		d.cancel()
		u.reviewDiff = nil
		u.pages.RemovePage("review-diff")
		u.notice.SetText("")
		u.switchView()
	case event.Key() == tcell.KeyRune && event.Rune() == 't':
		u.openReviewThreads()
	case event.Key() == tcell.KeyRune && event.Rune() == 'c':
		line, ok := d.Target()
		if !ok {
			u.notice.SetText("コメントする追加行・削除行・文脈行を選んでください")
			return nil
		}
		if d.revision.HeadRefOid == "" {
			u.notice.SetText("PR の版を確認できません。差分を開き直してください")
			return nil
		}
		d.commentLine = line
		d.Edit(fmt.Sprintf(" コメント  %s:%d (%s) ", line.Path, line.Line, line.Side))
		u.app.EnablePaste(true).SetFocus(d.Editor)
		u.notice.SetText("")
		u.hint.SetText("Enter 改行  Ctrl+S GitHub に投稿  Esc 取消")
	default:
		return event
	}
	return nil
}

func (u *boardUI) closeReviewEditor() {
	d := u.reviewDiff
	d.CloseEditor()
	u.app.EnablePaste(false).SetFocus(d.Lines)
	u.hint.SetText(diffHint)
}

func (u *boardUI) submitReviewComment() {
	d := u.reviewDiff
	body := d.Editor.GetText()
	if strings.TrimSpace(body) == "" {
		u.notice.SetText("コメントを入力してください")
		return
	}
	d.sending = true
	u.app.EnablePaste(false)
	u.notice.SetText("GitHub に投稿中…")
	u.hint.SetText("")
	go func() {
		err := github.PostReviewComment(d.ctx, d.pr, d.revision, d.commentLine, body)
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
				u.hint.SetText("Ctrl+S GitHub に投稿  Esc 取消")
				u.notice.SetText("レビューコメントの投稿を確認できませんでした: " + err.Error())
				return
			}
			u.closeReviewEditor()
			u.notice.SetText("レビューコメントを投稿しました")
		})
	}()
}

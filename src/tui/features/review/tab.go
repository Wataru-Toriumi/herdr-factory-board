// Package review は GitHub の PR 一覧、差分、レビュースレッドの表示と操作をまとめる。
package review

import (
	"context"
	"fmt"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/widgets"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Tab struct {
	*tview.Pages
	app                   *tview.Application
	context, hint, notice *tview.TextView
	ctx                   context.Context
	list                  *requestList
	prs                   []github.PullRequest
	repository            string
	repositories          *widgets.RowList[string]
	diff                  *diffSession
	threads               *threadSession
	requests              chan string
	busy                  bool
	status, listHint      string
	sync                  syncState
}

func NewTab(app *tview.Application, contextLabel, hint, notice *tview.TextView) *Tab {
	u := &Tab{
		Pages: tview.NewPages(), app: app, context: contextLabel, hint: hint, notice: notice,
		requests: make(chan string, 1),
	}
	u.list = newList()
	u.AddPage("reviews", u.list, true, true)
	u.repositories = u.newRepositoryPicker()
	u.AddPage("repositories", u.repositories, true, false)
	return u
}

func (u *Tab) Start(ctx context.Context) {
	u.ctx = ctx
	go u.processReviews(ctx)
}

func (u *Tab) Activate(hint string) {
	u.listHint = hint
	u.SwitchToPage("reviews")
	u.app.SetFocus(u.list)
	u.hint.SetText(hint)
	u.requestReview("")
	u.context.SetText(u.Context())
}

func (u *Tab) Context() string {
	if u.diff != nil {
		pr := u.diff.pr
		return fmt.Sprintf("%s#%d  %s", pr.Repository.NameWithOwner, pr.Number, pr.Title)
	}
	return u.sync.label() + "  " + tview.Escape(u.status)
}

func (u *Tab) activePage() string {
	page, _ := u.GetFrontPage()
	return page
}

// Capture はレビューが扱うキーとフォーカス先に渡すキーを返す。
// 一覧の未割り当てキーだけは、ボード共通の操作として扱う。
func (u *Tab) Capture(event *tcell.EventKey) (*tcell.EventKey, bool) {
	switch u.activePage() {
	case "repositories":
		if event.Key() == tcell.KeyEscape {
			u.closeRepositoryPicker()
			return nil, true
		}
		return event, true
	case "reviews":
		return u.listKey(event)
	case "review-confirm":
		return u.confirmKey(event), true
	case "review-diff":
		return u.diffKey(event), true
	case "review-threads":
		return u.threadsKey(event), true
	}
	return event, false
}

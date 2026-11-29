package review

import (
	"fmt"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/widgets"
	"github.com/gdamore/tcell/v2"
)

const Help = "レビュータブで GitHub の自分宛ての PR レビュー依頼を確認できます。d で差分を開き、行を選んで c でコメントを入力、Ctrl+S で GitHub に投稿します。差分の t で既存スレッドを読み、r で返信します。r で更新、Enter でブラウザに開きます。"

const ListHint = "↑↓ 選択  d 差分  Enter GitHubで開く  r 更新  Tab 切替  q 閉じる"

type requestList struct {
	*widgets.RowList[github.PullRequest]
	refresh func()
	open    func(string)
	diff    func(github.PullRequest)
}

func newList(refresh func(), open func(string), diff func(github.PullRequest)) *requestList {
	l := &requestList{RowList: widgets.NewRowList[github.PullRequest](), refresh: refresh, open: open, diff: diff}
	l.SetTitle(" GitHub のレビュー依頼 ")
	return l
}

func (l *requestList) Render(prs []github.PullRequest) {
	l.SetRows(prs, func(a, b github.PullRequest) bool { return a.URL == b.URL }, func(pr github.PullRequest) (string, string) {
		return pr.Title, fmt.Sprintf("%s#%d", pr.Repository.NameWithOwner, pr.Number)
	})
	l.SetTitle(fmt.Sprintf(" GitHub のレビュー依頼 %d件 ", len(prs)))
}

func (l *requestList) HandleKey(event *tcell.EventKey) bool {
	switch {
	case event.Key() == tcell.KeyEnter:
		if pr, ok := l.Selected(); ok {
			l.open(pr.URL)
		}
	case event.Key() == tcell.KeyRune && event.Rune() == 'd':
		if pr, ok := l.Selected(); ok {
			l.diff(pr)
		}
	case event.Key() == tcell.KeyRune && event.Rune() == 'r':
		l.refresh()
	default:
		return false
	}
	return true
}

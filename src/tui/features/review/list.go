package review

import (
	"fmt"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/widgets"
	"github.com/gdamore/tcell/v2"
)

const Help = "レビュータブで GitHub の自分宛ての PR レビュー依頼を確認できます。f でリポジトリを絞り込みます。d で差分を開き、行を選んで c でコメントを入力、Ctrl+S で GitHub に投稿します。差分の t で既存スレッドを読み、f で未解決に絞り込み、r で返信します。差分の a で承認、r で変更依頼。Ctrl+S で確認し Enter で送信します。一覧の r で更新、Enter でブラウザに開きます。"

const ListHint = "↑↓ 選択  f リポジトリ  d 差分  Enter GitHubで開く  r 更新  Tab 切替  q 閉じる"

type requestList struct {
	*widgets.RowList[github.PullRequest]
}

func newList() *requestList {
	l := &requestList{RowList: widgets.NewRowList[github.PullRequest]()}
	l.SetTitle(" GitHub のレビュー依頼 ")
	return l
}

func (l *requestList) Render(prs []github.PullRequest, repository string) {
	title := "GitHub のレビュー依頼"
	if repository != "" {
		var matching []github.PullRequest
		for _, pr := range prs {
			if pr.Repository.NameWithOwner == repository {
				matching = append(matching, pr)
			}
		}
		prs = matching
		title += " · " + repository
	}
	l.SetRows(prs, func(a, b github.PullRequest) bool { return a.URL == b.URL }, func(pr github.PullRequest) (string, string) {
		return pr.Title, fmt.Sprintf("%s#%d", pr.Repository.NameWithOwner, pr.Number)
	})
	l.SetTitle(fmt.Sprintf(" %s %d件 ", title, len(prs)))
}

func (u *Tab) listKey(event *tcell.EventKey) (*tcell.EventKey, bool) {
	switch {
	case event.Key() == tcell.KeyEnter:
		if pr, ok := u.list.Selected(); ok {
			u.requestReview(pr.URL)
		}
	case event.Key() == tcell.KeyRune && event.Rune() == 'f':
		u.openRepositoryPicker()
	case event.Key() == tcell.KeyRune && event.Rune() == 'd':
		if pr, ok := u.list.Selected(); ok {
			u.openReviewDiff(pr)
		}
	case event.Key() == tcell.KeyRune && event.Rune() == 'r':
		u.requestReview("")
	default:
		return event, false
	}
	return nil, true
}

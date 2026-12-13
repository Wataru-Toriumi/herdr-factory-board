package review

import (
	"fmt"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/widgets"
	"github.com/gdamore/tcell/v2"
)

const Help = "レビュー一覧では f でリポジトリを絞り込み、r で一覧を更新します。s で自動同期の間隔を切り替えます。d で差分を開き、Enter でブラウザに PR を表示します。\n" +
	"差分で行を選び、c でコメントを入力し、Ctrl+S で GitHub に投稿します。\n" +
	"差分で t を押すとスレッド一覧が開きます。一覧では f で未解決のみと全件を切り替え、r で返信します。\n" +
	"差分では a で PR の承認、r で変更依頼を選びます。Ctrl+S で内容を確認し、Enter で GitHub に送信します。"

const ListHint = "↑↓ 選択  f リポジトリ  d 差分  Enter GitHubで開く  r 更新  s 自動同期  Tab 切替  q 閉じる"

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
	case event.Key() == tcell.KeyRune && event.Rune() == 's':
		u.cycleSyncInterval()
	default:
		return event, false
	}
	return nil, true
}

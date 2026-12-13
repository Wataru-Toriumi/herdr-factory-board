package review

import (
	"context"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
)

// 空の URL は一覧の更新、それ以外は選択した PR を開く操作。
func (u *Tab) requestReview(url string) {
	if u.busy {
		return
	}
	u.busy = true
	if url == "" {
		u.sync.failed = false
		u.status = "同期中…"
	} else {
		u.status = "ブラウザで PR を開いています…"
	}
	u.context.SetText(u.Context())
	u.requests <- url
}

func (u *Tab) processReviews(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case url := <-u.requests:
			var prs []github.PullRequest
			var err error
			if url == "" {
				prs, err = github.RequestedReviews(ctx)
			} else {
				err = github.OpenPullRequest(ctx, url)
			}
			if ctx.Err() != nil {
				return
			}
			u.app.QueueUpdateDraw(func() {
				u.finishRequest(url, prs, err)
			})
		}
	}
}

func (u *Tab) finishRequest(url string, prs []github.PullRequest, err error) {
	u.busy = false
	now := time.Now()
	if url == "" {
		u.sync.next = now.Add(u.sync.interval)
		u.sync.failed = err != nil
	}
	switch {
	case err != nil:
		u.status = "GitHub: " + err.Error()
	case url != "":
		u.status = "ブラウザで PR を開きました"
	default:
		if !u.sync.lastSuccess.IsZero() {
			u.sync.newCount = countNewRequests(u.prs, prs)
		}
		u.sync.lastSuccess = now
		u.prs = prs
		u.list.Render(prs, u.repository)
		if u.activePage() == "repositories" {
			u.updateRepositories()
		}
		u.status = "同期済み"
		if len(prs) == 0 {
			u.status = "自分へのレビュー依頼はありません"
		}
	}
	if u.list.HasFocus() {
		u.context.SetText(u.Context())
	}
}

package review

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func newSyncTab() *Tab {
	u := NewTab(tview.NewApplication(), tview.NewTextView(), tview.NewTextView(), tview.NewTextView())
	u.app.SetFocus(u.list)
	return u
}

func syncPR(repo string, number int) github.PullRequest {
	pr := github.PullRequest{Number: number, URL: repo, Title: "テスト"}
	pr.Repository.NameWithOwner = repo
	return pr
}

func TestSyncCountsSinceLastSuccess(t *testing.T) {
	u := newSyncTab()
	a, b := syncPR("org/a", 5), syncPR("org/b", 5)
	u.finishRequest("", []github.PullRequest{a}, nil)
	last := u.sync.lastSuccess
	if last.IsZero() || !strings.Contains(u.Context(), last.Format("01/02 15:04:05")) || !strings.Contains(u.Context(), "新着0件") {
		t.Fatal(u.Context())
	}
	u.finishRequest("", nil, errors.New("取得エラー"))
	if !strings.Contains(u.Context(), "同期失敗") || u.sync.lastSuccess != last || u.list.GetItemCount() != 1 {
		t.Fatalf("取得失敗時の表示 = %s", u.Context())
	}
	u.finishRequest(a.URL, nil, nil)
	if !strings.Contains(u.Context(), "同期失敗") || u.sync.lastSuccess != last {
		t.Fatal("ブラウザを開くと同期状態が変わりました")
	}
	u.finishRequest("", []github.PullRequest{syncPR("Org/A", 5), b, b, syncPR("org/b", 6)}, nil)
	if !strings.Contains(u.Context(), "新着2件") || strings.Contains(u.Context(), "同期失敗") {
		t.Fatal(u.Context())
	}
	u.finishRequest("", nil, nil)
	u.finishRequest("", []github.PullRequest{b}, nil)
	if u.sync.newCount != 1 {
		t.Fatal("空の一覧を取得した後の依頼が新着になりません")
	}
}

func TestAutoSyncScheduleAndManualRefresh(t *testing.T) {
	u := newSyncTab()
	if u.SyncIfDue(time.Now()) || !strings.Contains(u.Context(), "自動オフ") {
		t.Fatal("起動時に自動同期が有効です")
	}
	key := func(r rune) { u.Capture(tcell.NewEventKey(tcell.KeyRune, r, 0)) }
	key('s')
	next := u.sync.next
	if u.sync.interval != time.Minute || u.SyncIfDue(next.Add(-time.Second)) || !u.SyncIfDue(next) {
		t.Fatal("自動同期の時刻が異なります")
	}
	if url := <-u.requests; url != "" {
		t.Fatal(url)
	}
	key('r')
	if u.SyncIfDue(next) || len(u.requests) != 0 {
		t.Fatal("自動同期中に再取得しました")
	}
	u.finishRequest("", nil, errors.New("失敗"))
	if u.SyncIfDue(time.Now()) {
		t.Fatal("取得失敗直後に再試行しました")
	}
	key('r')
	if len(u.requests) != 1 || u.SyncIfDue(u.sync.next) || !strings.Contains(u.Context(), "同期中") {
		t.Fatal("手動更新と重複しました")
	}
	<-u.requests
	u.finishRequest("", nil, nil)
	for _, minutes := range []time.Duration{5, 15, 30, 0} {
		key('s')
		if u.sync.interval != minutes*time.Minute {
			t.Fatal(u.Context())
		}
	}
	if u.SyncIfDue(u.sync.next) {
		t.Fatal("オフにした後に同期しました")
	}
}

func TestSyncPreservesFilterAndComment(t *testing.T) {
	u := newSyncTab()
	a := syncPR("org/a", 5)
	u.repository = a.Repository.NameWithOwner
	u.finishRequest("", []github.PullRequest{a}, nil)
	u.cycleSyncInterval()
	u.requestReview("")
	<-u.requests
	d := &diffSession{diffView: newDiffView(), pr: a}
	u.diff = d
	u.AddAndSwitchToPage("review-diff", d.diffView, true)
	d.Load("+++ b/main.go\n@@ -1 +1 @@\n+text")
	d.Lines.SetCurrentItem(2)
	d.revision.HeadRefOid = "head"
	u.openReviewEditor(lineComment)
	d.Editor.SetText("質問\n続き", true)
	u.finishRequest("", []github.PullRequest{syncPR("org/b", 5)}, nil)
	if u.repository != "org/a" || u.list.GetItemCount() != 0 || u.sync.newCount != 1 {
		t.Fatal("絞り込み中の一覧または新着件数が異なります")
	}
	if u.activePage() != "review-diff" || u.diff != d || d.Lines.GetCurrentItem() != 2 || !d.Editor.HasFocus() || d.Editor.GetText() != "質問\n続き" {
		t.Fatal("差分の選択行または入力中のコメントが変わりました")
	}
	if u.SyncIfDue(u.sync.next) {
		t.Fatal("コメント編集中に自動同期しました")
	}
}

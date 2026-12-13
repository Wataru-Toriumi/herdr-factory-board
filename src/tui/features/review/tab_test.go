package review

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestGitHubReviewsAcrossRepositories(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("REVIEW_FIXTURE", dir)
	script := `#!/bin/sh
case "$1 $2" in
  "search prs")
    test "$*" = "search prs --review-requested=@me --state=open --sort=updated --limit=1000 --json repository,number,title,url" || exit 2
    test ! -f "$REVIEW_FIXTURE/auth-error" || exit 4
    cat "$REVIEW_FIXTURE/prs"
    ;;
  "pr diff")
    test "$3" = --color=never && test "$4" = -- && test "$5" = https://github.com/team/web/pull/1 || exit 2
    cat "$REVIEW_FIXTURE/diff"
    ;;
  "pr view")
    if test "$3" = --json; then
      test "$4" = baseRefOid,headRefOid && test "$6" = https://github.com/team/web/pull/1 || exit 2
      cat "$REVIEW_FIXTURE/revision"
      exit $?
    fi
    test "$3" = --web && test "$4" = -- || exit 2
    echo "$5" > "$REVIEW_FIXTURE/opened"
    ;;
  "api graphql")
    test "$4" = github.com || exit 2
    cat "$REVIEW_FIXTURE/states"
    ;;
  "api --hostname")
    if test "$6" = repos/team/web/pulls/1/reviews; then
      test "$*" = "api --hostname github.com --method POST repos/team/web/pulls/1/reviews --input -" || exit 2
      test ! -f "$REVIEW_FIXTURE/forbidden" || exit 1
      cat >> "$REVIEW_FIXTURE/decisions"
      exit $?
    fi
    if test "$4" = --paginate; then
      test "$*" = "api --hostname github.com --paginate --slurp repos/team/web/pulls/1/comments?per_page=100&sort=created&direction=asc" || exit 2
      cat "$REVIEW_FIXTURE/threads"
      exit $?
    fi
    if test "$6" = repos/team/web/pulls/1/comments/22/replies; then
      test "$*" = "api --hostname github.com --method POST repos/team/web/pulls/1/comments/22/replies --input -" || exit 2
      test ! -f "$REVIEW_FIXTURE/reply-error" || exit 1
      cat >> "$REVIEW_FIXTURE/replies"
      exit $?
    fi
    test "$*" = "api --hostname github.com --method POST repos/team/web/pulls/1/comments --input -" || exit 2
    cat >> "$REVIEW_FIXTURE/posted"
    ;;
  *) exit 2 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("prs", `[{"repository":{"nameWithOwner":"team/api"},"number":1,"title":"API","url":"https://github.com/team/api/pull/1"},{"repository":{"nameWithOwner":"team/web"},"number":1,"title":"UI","url":"https://github.com/team/web/pull/1"}]`)

	app := tview.NewApplication().SetScreen(tcell.NewSimulationScreen("UTF-8"))
	u := NewTab(app, tview.NewTextView(), tview.NewTextView(), tview.NewTextView())
	app.SetRoot(u, true).SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		key, _ := u.Capture(e)
		return key
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	u.Start(ctx)
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	defer func() {
		app.QueueUpdateDraw(func() { app.Stop() })
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("レビュー画面を終了できません")
		}
	}()
	app.QueueUpdateDraw(func() { u.Activate(ListHint) })
	waitFor := func(check func() bool) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for {
			var ok bool
			var status string
			u.app.QueueUpdateDraw(func() {
				ok = !u.busy && check()
				status = u.status
			})
			if ok {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("レビュー一覧の更新を確認できません: %s", status)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	waitFor(func() bool { return u.activePage() == "reviews" && u.list.GetItemCount() == 2 })
	press := func(key tcell.Key, r rune) { u.app.QueueEvent(tcell.NewEventKey(key, r, 0)) }
	press(tcell.KeyRune, 'f')
	waitFor(func() bool { return u.repositories.HasFocus() && u.repositories.GetItemCount() == 3 })
	press(tcell.KeyDown, 0)
	press(tcell.KeyDown, 0)
	press(tcell.KeyEnter, 0)
	waitFor(func() bool {
		return u.list.HasFocus() && u.list.GetItemCount() == 1 && strings.Contains(u.list.GetTitle(), "team/web")
	})
	press(tcell.KeyEnter, 0)
	waitFor(func() bool { return strings.Contains(u.status, "開きました") })
	got, err := os.ReadFile(filepath.Join(dir, "opened"))
	if err != nil || strings.TrimSpace(string(got)) != "https://github.com/team/web/pull/1" {
		t.Fatalf("選択した PR の URL = %s, %v", got, err)
	}
	// 同じ番号でも選択中のリポジトリの差分を開き、戻ると選択を保持する。
	write("revision", `{"baseRefOid":"base","headRefOid":"head"}`)
	write("diff", "diff --git a/main.go b/main.go\n--- a/main.go\n+++ b/main.go\n@@ -1 +1 @@\n-old\n+[red]更新\n")
	pressDiff := func() { u.app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, 'd', 0)) }
	diffContains := func(want string) bool {
		if u.activePage() == "review-diff" {
			l := u.diff.Lines
			for i := 0; i < l.GetItemCount(); i++ {
				line, _ := l.GetItemText(i)
				if strings.Contains(line, tview.Escape(want)) {
					return true
				}
			}
		}
		return false
	}
	back := func() {
		u.app.QueueEvent(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
		waitFor(func() bool {
			pr, ok := u.list.Selected()
			return u.activePage() == "reviews" && ok && pr.Repository.NameWithOwner == "team/web" && u.list.GetItemCount() == 1
		})
	}
	pressDiff()
	waitFor(func() bool { return diffContains("+[red]更新") })
	u.app.QueueUpdateDraw(func() {
		tab := tcell.NewEventKey(tcell.KeyTab, 0, 0)
		if key, handled := u.Capture(tab); !handled || key != tab {
			t.Error("差分を開いている間は Tab をボードのタブ切り替えに渡しません")
		}
		u.diff.Lines.SetCurrentItem(5)
		u.Capture(tcell.NewEventKey(tcell.KeyRune, 'c', 0))
	})
	const comment = "この行の意図は？\n`[red]`"
	waitFor(func() bool { return u.diff.Editor != nil })
	for _, ch := range comment {
		if ch == '\n' {
			u.app.QueueEvent(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
		} else {
			u.app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, ch, 0))
		}
	}
	waitFor(func() bool { return u.diff.Editor.GetText() == comment })
	write("revision", `{"baseRefOid":"base","headRefOid":"updated"}`)
	submit := func() { u.app.QueueEvent(tcell.NewEventKey(tcell.KeyCtrlS, 0, 0)) }
	submit()
	waitFor(func() bool {
		return strings.Contains(u.notice.GetText(false), "更新されています") && u.diff.Editor.GetText() == comment
	})
	if _, err := os.Stat(filepath.Join(dir, "posted")); !os.IsNotExist(err) {
		t.Fatal("古い差分に投稿されました")
	}
	write("revision", `{"baseRefOid":"base","headRefOid":"head"}`)
	submit()
	waitFor(func() bool {
		return u.diff.Editor == nil && strings.Contains(u.notice.GetText(false), "投稿しました")
	})
	posted, err := os.ReadFile(filepath.Join(dir, "posted"))
	var payload map[string]any
	if err != nil || json.Unmarshal(posted, &payload) != nil || payload["commit_id"] != "head" || payload["side"] != "RIGHT" || payload["path"] != "main.go" || payload["line"] != float64(1) || payload["body"] != comment {
		t.Fatalf("レビューコメントの送信内容: %s, %v", posted, err)
	}

	checkReviewReply(t, u, dir, waitFor)
	checkDecisions(t, u, dir, waitFor, write)

	back()
	write("diff", "")
	pressDiff()
	waitFor(func() bool { return diffContains("表示する差分はありません") })
	back()
	if err := os.Remove(filepath.Join(dir, "diff")); err != nil {
		t.Fatal(err)
	}
	pressDiff()
	waitFor(func() bool { return diffContains("差分を取得できませんでした") })
	back()
	refresh := func() { u.app.QueueUpdateDraw(func() { u.Capture(tcell.NewEventKey(tcell.KeyRune, 'r', 0)) }) }
	write("auth-error", "")
	refresh()
	waitFor(func() bool { return strings.Contains(u.status, "gh auth login") && u.list.GetItemCount() == 1 })
	if err := os.Remove(filepath.Join(dir, "auth-error")); err != nil {
		t.Fatal(err)
	}
	// 選択中のリポジトリから依頼が消えても、他のリポジトリの PR は混ぜない。
	write("prs", `[{"repository":{"nameWithOwner":"team/api"},"number":2,"title":"API","url":"https://github.com/team/api/pull/2"}]`)
	refresh()
	waitFor(func() bool { return u.list.GetItemCount() == 0 && strings.Contains(u.list.GetTitle(), "team/web") })
	press(tcell.KeyRune, 'f')
	press(tcell.KeyHome, 0)
	press(tcell.KeyEscape, 0)
	waitFor(func() bool { return u.list.HasFocus() && u.repository == "team/web" })
	press(tcell.KeyRune, 'f')
	waitFor(func() bool {
		selected, ok := u.repositories.Selected()
		return u.repositories.HasFocus() && ok && selected == "team/web"
	})
	press(tcell.KeyHome, 0)
	press(tcell.KeyEnter, 0)
	waitFor(func() bool {
		pr, ok := u.list.Selected()
		return u.list.HasFocus() && ok && pr.Repository.NameWithOwner == "team/api"
	})
	write("prs", "[]")
	refresh()
	waitFor(func() bool {
		return strings.Contains(u.status, "ありません") && u.list.GetItemCount() == 0
	})
}

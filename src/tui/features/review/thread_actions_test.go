package review

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func checkReviewReply(t *testing.T, u *Tab, dir string, waitFor func(func() bool)) {
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	press := func(k tcell.Key, r rune) { u.app.QueueEvent(tcell.NewEventKey(k, r, 0)) }
	// 同じファイルの同じ行に独立したスレッドがあり、返信は別ページに含まれる。
	root := `[{"id":11,"path":"main.go","line":1,"user":{"login":"first"},"body":"先のスレッド"},{"id":22,"path":"main.go","original_line":1,"user":{"login":"second"},"body":"親の本文\n2行目"}]`
	reply := `{"id":33,"in_reply_to_id":22,"user":{"login":"third"},"body":"[red]既存の返信"}`
	write("threads", "["+root+",["+reply+"]]")
	write("states", `[{"data":{"repository":{"pullRequest":{"reviewThreads":{"nodes":[{"isResolved":true,"comments":{"nodes":[{"fullDatabaseId":"11"}]}}]}}}}},{"data":{"repository":{"pullRequest":{"reviewThreads":{"nodes":[{"isResolved":false,"comments":{"nodes":[{"fullDatabaseId":"22"}]}}]}}}}}]`)
	press(tcell.KeyRune, 't')
	waitFor(func() bool { return u.activePage() == "review-threads" && u.threads.List.GetItemCount() == 2 })
	press(tcell.KeyRune, 'f')
	waitFor(func() bool {
		title, _ := u.threads.List.GetItemText(0)
		return u.threads.List.GetItemCount() == 1 && u.threads.SelectedID() == 22 && strings.Contains(title, "未解決")
	})
	press(tcell.KeyRune, 'f')
	waitFor(func() bool {
		title, _ := u.threads.List.GetItemText(0)
		return u.threads.List.GetItemCount() == 2 && u.threads.SelectedID() == 22 && strings.Contains(title, "解決済み")
	})
	waitFor(func() bool {
		body := u.threads.Body.GetText(false)
		return strings.Contains(body, "@second\n親の本文\n2行目") && strings.Contains(body, "@third\n[red]既存の返信") && !strings.Contains(body, "先のスレッド")
	})
	press(tcell.KeyRune, 'r')
	waitFor(func() bool { return u.threads.Editor != nil })
	const message = "返答です\n続き"
	u.app.QueueUpdateDraw(func() { u.threads.Editor.SetText(message, true) })
	write("reply-error", "")
	press(tcell.KeyCtrlS, 0)
	waitFor(func() bool {
		return strings.Contains(u.notice.GetText(false), "投稿を確認できませんでした") && u.threads.Editor.GetText() == message
	})
	if err := os.Remove(filepath.Join(dir, "reply-error")); err != nil {
		t.Fatal(err)
	}
	write("threads", "["+root+",["+reply+`,{"id":44,"in_reply_to_id":22,"user":{"login":"me"},"body":"返答です\n続き"}]]`)
	press(tcell.KeyCtrlS, 0)
	waitFor(func() bool {
		return u.threads.Editor == nil && u.threads.SelectedID() == 22 && strings.Contains(u.threads.Body.GetText(false), "@me\n"+message)
	})
	data, err := os.ReadFile(filepath.Join(dir, "replies"))
	var sent struct{ Body string }
	if err != nil || json.Unmarshal(data, &sent) != nil || sent.Body != message {
		t.Fatalf("返信の送信内容: %s, %v", data, err)
	}
	if err := os.Remove(filepath.Join(dir, "states")); err != nil {
		t.Fatal(err)
	}
	press(tcell.KeyCtrlR, 0)
	waitFor(func() bool {
		return strings.Contains(u.notice.GetText(false), "解決状態の取得に失敗") &&
			u.threads.SelectedID() == 22 && strings.Contains(u.threads.Body.GetText(false), message)
	})
	write("threads", "[[]]")
	press(tcell.KeyCtrlR, 0)
	waitFor(func() bool {
		return u.threads.SelectedID() == 0 && strings.Contains(u.threads.Body.GetText(false), "ありません")
	})
	press(tcell.KeyEscape, 0)
	waitFor(func() bool { return u.activePage() == "review-diff" && u.diff.Lines.GetCurrentItem() == 5 })
}

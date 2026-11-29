package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func checkReviewReply(t *testing.T, u *boardUI, dir string, waitFor func(func() bool)) {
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
	press(tcell.KeyRune, 't')
	waitFor(func() bool { return u.activePage() == "review-threads" && u.reviewThreads.List.GetItemCount() == 2 })
	press(tcell.KeyDown, 0)
	waitFor(func() bool {
		body := u.reviewThreads.Body.GetText(false)
		return strings.Contains(body, "@second\n親の本文\n2行目") && strings.Contains(body, "@third\n[red]既存の返信") && !strings.Contains(body, "先のスレッド")
	})
	press(tcell.KeyRune, 'r')
	waitFor(func() bool { return u.reviewThreads.Editor != nil })
	const message = "返答です\n続き"
	u.app.QueueUpdateDraw(func() { u.reviewThreads.Editor.SetText(message, true) })
	write("reply-error", "")
	press(tcell.KeyCtrlS, 0)
	waitFor(func() bool {
		return strings.Contains(u.notice.GetText(false), "投稿を確認できませんでした") && u.reviewThreads.Editor.GetText() == message
	})
	if err := os.Remove(filepath.Join(dir, "reply-error")); err != nil {
		t.Fatal(err)
	}
	write("threads", "["+root+",["+reply+`,{"id":44,"in_reply_to_id":22,"user":{"login":"me"},"body":"返答です\n続き"}]]`)
	press(tcell.KeyCtrlS, 0)
	waitFor(func() bool {
		return u.reviewThreads.Editor == nil && u.reviewThreads.SelectedID() == 22 && strings.Contains(u.reviewThreads.Body.GetText(false), "@me\n"+message)
	})
	data, err := os.ReadFile(filepath.Join(dir, "replies"))
	var sent struct{ Body string }
	if err != nil || json.Unmarshal(data, &sent) != nil || sent.Body != message {
		t.Fatalf("返信の送信内容: %s, %v", data, err)
	}
	write("threads", "[[]]")
	press(tcell.KeyCtrlR, 0)
	waitFor(func() bool {
		return u.reviewThreads.SelectedID() == 0 && strings.Contains(u.reviewThreads.Body.GetText(false), "ありません")
	})
	press(tcell.KeyEscape, 0)
	waitFor(func() bool { return u.activePage() == "review-diff" && u.reviewDiff.Lines.GetCurrentItem() == 5 })
}

package review

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func checkDecisions(t *testing.T, u *Tab, dir string, waitFor func(func() bool), write func(string, string)) {
	t.Helper()
	press := func(key tcell.Key, r rune) { u.app.QueueEvent(tcell.NewEventKey(key, r, 0)) }
	preview := func() {
		press(tcell.KeyCtrlS, 0)
		waitFor(func() bool { return u.activePage() == "review-confirm" })
	}
	send := func() { press(tcell.KeyEnter, 0) }
	press(tcell.KeyRune, 'r')
	press(tcell.KeyCtrlS, 0)
	waitFor(func() bool { return strings.Contains(u.notice.GetText(false), "本文を入力") })
	const body = "修正してください\n確認手順もお願いします"
	u.app.QueueUpdateDraw(func() { u.diff.Editor.SetText(body, true) })
	preview()
	u.app.QueueUpdateDraw(func() {
		_, page := u.GetFrontPage()
		text := page.(*tview.TextView).GetText(false)
		for _, part := range []string{"team/web#1", "Request changes", body} {
			if !strings.Contains(text, part) {
				t.Errorf("確認画面に %q がありません: %s", part, text)
			}
		}
	})
	press(tcell.KeyEscape, 0)
	waitFor(func() bool { return u.activePage() == "review-diff" && u.diff.Editor.GetText() == body })
	preview()
	write("revision", "{\"baseRefOid\":\"base\",\"headRefOid\":\"new\"}")
	send()
	waitFor(func() bool {
		return strings.Contains(u.notice.GetText(false), "更新されています") && u.diff.Editor.GetText() == body
	})
	write("revision", "{\"baseRefOid\":\"base\",\"headRefOid\":\"head\"}")
	write("forbidden", "")
	preview()
	send()
	waitFor(func() bool {
		return strings.Contains(u.notice.GetText(false), "exit status") && u.diff.Editor.GetText() == body
	})
	if err := os.Remove(filepath.Join(dir, "forbidden")); err != nil {
		t.Fatal(err)
	}
	preview()
	send()
	send()
	waitFor(func() bool {
		return u.diff.Editor == nil && strings.Contains(u.notice.GetText(false), "投稿しました")
	})
	press(tcell.KeyRune, 'a')
	preview()
	send()
	waitFor(func() bool { return u.diff.Editor == nil && strings.Contains(u.notice.GetText(false), "Approve") })
	f, err := os.Open(filepath.Join(dir, "decisions"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for _, want := range []struct{ event, body string }{{"REQUEST_CHANGES", body}, {"APPROVE", ""}} {
		var got map[string]string
		if err := dec.Decode(&got); err != nil || got["event"] != want.event || got["body"] != want.body || got["commit_id"] != "head" {
			t.Fatalf("送信されたレビュー: %v, %v", got, err)
		}
	}
	if dec.More() {
		t.Fatal("レビューが重複して投稿されました")
	}
}

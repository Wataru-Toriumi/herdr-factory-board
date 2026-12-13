package github

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPostReviewCommentAndReply(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CAPTURE", dir)
	fakeGH(t, `if [ "$1" = pr ]; then
 test "$*" = 'pr view --json baseRefOid,headRefOid -- https://example.org/org/project/pull/42'
 printf '%s' "$REVISION"
else
 printf '%s\n' "$@" > "$CAPTURE/args"
 /bin/cat > "$CAPTURE/body"
fi`)
	ctx := context.Background()
	pr := testPR()
	seen := Revision{BaseRefOid: "base", HeadRefOid: "head"}
	line := DiffLine{Path: "src/a b.go", Line: 17, Side: "LEFT"}
	body := "確認をお願いします\n引用 \"test\" & $HOME"
	post := func() error { return PostReviewComment(ctx, pr, seen, line, body) }
	for _, revision := range []string{`{"baseRefOid":"base","headRefOid":"new"}`, `{"baseRefOid":"new","headRefOid":"head"}`} {
		t.Setenv("REVISION", revision)
		if err := post(); err == nil || !strings.Contains(err.Error(), "更新") {
			t.Fatalf("版の変更: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "args")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("古い差分に投稿しました")
		}
	}
	check := func(path string, want map[string]any) {
		t.Helper()
		args, err := os.ReadFile(filepath.Join(dir, "args"))
		if err != nil || string(args) != "api\n--hostname\nexample.org\n--method\nPOST\nrepos/org/project/pulls/42/"+path+"\n--input\n-\n" {
			t.Fatalf("送信先: %s %v", args, err)
		}
		raw, err := os.ReadFile(filepath.Join(dir, "body"))
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("本文: %s %v", raw, err)
		}
	}
	t.Setenv("REVISION", `{"baseRefOid":"base","headRefOid":"head"}`)
	if err := post(); err != nil {
		t.Fatal(err)
	}
	check("comments", map[string]any{"body": body, "path": line.Path, "line": float64(line.Line), "side": line.Side, "commit_id": "head"})
	if err := ReplyToReview(ctx, pr, 11, body); err != nil {
		t.Fatal(err)
	}
	check("comments/11/replies", map[string]any{"body": body})
}

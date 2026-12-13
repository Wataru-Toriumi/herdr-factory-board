package github

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// PATH をテスト専用にして、実際の gh が起動しないようにする。
func fakeGH(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\nset -eu\n"+script+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

func TestRequestedReviews(t *testing.T) {
	fakeGH(t, `test "$*" = 'search prs --review-requested=@me --state=open --sort=updated --limit=1000 --json repository,number,title,url'
printf '%s' "$RESPONSE"`)
	ctx := context.Background()
	t.Setenv("RESPONSE", `[{"repository":{"nameWithOwner":"org/project"},"number":42,"title":"変更","url":"https://example.org/org/project/pull/42"}]`)
	prs, err := RequestedReviews(ctx)
	if err != nil || len(prs) != 1 || prs[0] != testPR() {
		t.Fatalf("一覧: %+v %v", prs, err)
	}
	t.Setenv("RESPONSE", "[]")
	if prs, err := RequestedReviews(ctx); err != nil || len(prs) != 0 {
		t.Fatalf("空の一覧: %v %v", prs, err)
	}
	t.Setenv("RESPONSE", "[")
	if _, err := RequestedReviews(ctx); err == nil || !strings.Contains(err.Error(), "読み込み") {
		t.Fatalf("不正な JSON: %v", err)
	}
}

func testPR() PullRequest {
	pr := PullRequest{Number: 42, Title: "変更", URL: "https://example.org/org/project/pull/42"}
	pr.Repository.NameWithOwner = "org/project"
	return pr
}

func TestReviewCommandErrors(t *testing.T) {
	for _, tc := range []struct{ name, script, want string }{
		{"未導入", "", "インストール"},
		{"未認証", "exit 4", "gh auth login"},
		{"標準エラー", `printf ' error  \n  detail  ' >&2
exit 1`, "error detail"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.script == "" {
				t.Setenv("PATH", t.TempDir())
			} else {
				fakeGH(t, tc.script)
			}
			if _, err := RequestedReviews(context.Background()); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("エラー: %v", err)
			}
		})
	}
	t.Run("キャンセル", func(t *testing.T) {
		fakeGH(t, "exit 1")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := RequestedReviews(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("キャンセル: %v", err)
		}
	})
}

package github

import (
	"context"
	"strings"
	"testing"
)

func TestReviewThreadsAcrossPages(t *testing.T) {
	fakeGH(t, `if [ "$2" = "graphql" ]; then
 test "$3 $4 $5 $6" = '--hostname example.org --paginate --slurp'
 shift 8
 test "$*" = '-f owner=org -f name=project -F number=42'
 if [ "$FAIL_STATES" = yes ]; then exit 1; fi
 /bin/cat <<'JSON'
[
 {"data":{"repository":{"pullRequest":{"reviewThreads":{"nodes":[{"isResolved":true,"comments":{"nodes":[{"fullDatabaseId":"11"}]}}]}}}}},
 {"data":{"repository":{"pullRequest":{"reviewThreads":{"nodes":[{"isResolved":false,"comments":{"nodes":[{"fullDatabaseId":"22"}]}}]}}}}}
]
JSON
else
 test "$*" = 'api --hostname example.org --paginate --slurp repos/org/project/pulls/42/comments?per_page=100&sort=created&direction=asc'
 /bin/cat <<'JSON'
[
 [{"id":11,"user":{"login":"user"},"path":"a.go","original_line":4,"body":"親"},{"id":22,"body":"別の親"}],
 [{"id":33,"in_reply_to_id":11,"body":"回答1"},{"id":44,"in_reply_to_id":22,"body":"別の回答"}],
 [{"id":55,"in_reply_to_id":11,"body":"回答2"}]
]
JSON
fi`)
	t.Setenv("FAIL_STATES", "no")
	threads, err := ReviewThreads(context.Background(), testPR())
	if err != nil || len(threads) != 2 {
		t.Fatalf("取得: %+v %v", threads, err)
	}
	a, b := threads[0], threads[1]
	if a.ID != 11 || a.Root.User.Login != "user" || a.Root.OriginalLine != 4 || len(a.Replies) != 2 || a.Replies[0].Body != "回答1" || a.Replies[1].ID != 55 || a.Resolved == nil || !*a.Resolved {
		t.Fatalf("先頭: %+v", a)
	}
	if b.ID != 22 || len(b.Replies) != 1 || b.Replies[0].ID != 44 || b.Resolved == nil || *b.Resolved {
		t.Fatalf("次: %+v", b)
	}
	t.Setenv("FAIL_STATES", "yes")
	threads, err = ReviewThreads(context.Background(), testPR())
	if err == nil || !strings.Contains(err.Error(), "解決状態") || len(threads) != 2 || threads[0].Resolved != nil || len(threads[0].Replies) != 2 {
		t.Fatalf("状態不明: %+v %v", threads, err)
	}
}

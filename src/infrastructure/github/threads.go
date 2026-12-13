package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type ReviewComment struct {
	ID           int64
	InReplyTo    int64 `json:"in_reply_to_id"`
	User         struct{ Login string }
	Body, Path   string
	Line         int
	OriginalLine int `json:"original_line"`
}

type ReviewThread struct {
	ID       int64
	Root     ReviewComment
	Replies  []ReviewComment
	Resolved *bool
}

func ReviewThreads(ctx context.Context, pr PullRequest) ([]ReviewThread, error) {
	target, err := url.Parse(pr.URL)
	if err != nil {
		return nil, err
	}
	out, err := run(ctx, "api", "--hostname", target.Hostname(), "--paginate", "--slurp", pr.commentsEndpoint()+"?per_page=100&sort=created&direction=asc")
	if err != nil {
		return nil, err
	}
	var pages [][]ReviewComment
	if err := json.Unmarshal(out, &pages); err != nil {
		return nil, err
	}
	threads := groupComments(pages)
	if len(threads) > 0 {
		states, err := threadStates(ctx, pr, target.Hostname())
		if err != nil {
			return threads, fmt.Errorf("解決状態の取得に失敗しました: %w", err)
		}
		for i := range threads {
			if resolved, ok := states[strconv.FormatInt(threads[i].ID, 10)]; ok {
				threads[i].Resolved = &resolved
			}
		}
	}
	return threads, nil
}

func groupComments(pages [][]ReviewComment) []ReviewThread {
	var threads []ReviewThread
	indices := make(map[int64]int)
	for _, page := range pages {
		for _, c := range page {
			root := c.InReplyTo
			if root == 0 {
				root = c.ID
			}
			i, found := indices[root]
			if !found {
				i = len(threads)
				indices[root] = i
				threads = append(threads, ReviewThread{ID: root})
			}
			if c.InReplyTo == 0 {
				threads[i].Root = c
			} else {
				threads[i].Replies = append(threads[i].Replies, c)
			}
		}
	}
	return threads
}

func ReplyToReview(ctx context.Context, pr PullRequest, rootID int64, body string) error {
	return pr.post(ctx, pr.commentsEndpoint()+fmt.Sprintf("/%d/replies", rootID), struct {
		Body string `json:"body"`
	}{body})
}

// REST のコメント一覧には解決状態がないため、先頭コメントの ID でスレッドを照合する。
const threadQuery = `query($owner:String!, $name:String!, $number:Int!, $endCursor:String) {
  repository(owner:$owner, name:$name) {
    pullRequest(number:$number) {
      reviewThreads(first:100, after:$endCursor) {
        nodes { isResolved comments(first:1) { nodes { fullDatabaseId } } }
        pageInfo { hasNextPage endCursor }
      }
    }
  }
}`

func threadStates(ctx context.Context, pr PullRequest, host string) (map[string]bool, error) {
	owner, name, _ := strings.Cut(pr.Repository.NameWithOwner, "/")
	out, err := run(ctx, "api", "graphql", "--hostname", host, "--paginate", "--slurp",
		"-f", "query="+threadQuery, "-f", "owner="+owner, "-f", "name="+name, "-F", fmt.Sprintf("number=%d", pr.Number))
	if err != nil {
		return nil, err
	}
	type thread struct {
		IsResolved bool
		Comments   struct {
			Nodes []struct{ FullDatabaseID string }
		}
	}
	var pages []struct {
		Data struct {
			Repository struct {
				PullRequest struct {
					ReviewThreads struct{ Nodes []thread }
				}
			}
		}
	}
	if err := json.Unmarshal(out, &pages); err != nil {
		return nil, err
	}
	states := make(map[string]bool)
	for _, page := range pages {
		for _, t := range page.Data.Repository.PullRequest.ReviewThreads.Nodes {
			if len(t.Comments.Nodes) > 0 {
				states[t.Comments.Nodes[0].FullDatabaseID] = t.IsResolved
			}
		}
	}
	return states, nil
}

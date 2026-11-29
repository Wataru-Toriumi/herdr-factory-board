package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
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
	ID      int64
	Root    ReviewComment
	Replies []ReviewComment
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
	return threads, nil
}

func ReplyToReview(ctx context.Context, pr PullRequest, rootID int64, body string) error {
	return pr.postComment(ctx, fmt.Sprintf("/%d/replies", rootID), struct {
		Body string `json:"body"`
	}{body})
}

package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type Revision struct {
	BaseRefOid string
	HeadRefOid string
}

func PullRequestRevision(ctx context.Context, pr PullRequest) (Revision, error) {
	out, err := run(ctx, "pr", "view", "--json", "baseRefOid,headRefOid", "--", pr.URL)
	if err != nil {
		return Revision{}, err
	}
	var rev Revision
	if err := json.Unmarshal(out, &rev); err != nil {
		return Revision{}, err
	}
	if rev.BaseRefOid == "" || rev.HeadRefOid == "" {
		return Revision{}, errors.New("PR のコミットを特定できませんでした")
	}
	return rev, nil
}

type DiffLine struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Side string `json:"side"`
}

func PostReviewComment(ctx context.Context, pr PullRequest, seen Revision, line DiffLine, body string) error {
	if err := checkRevision(ctx, pr, seen); err != nil {
		return err
	}
	return pr.post(ctx, pr.commentsEndpoint(), struct {
		DiffLine
		Commit string `json:"commit_id"`
		Body   string `json:"body"`
	}{line, seen.HeadRefOid, body})
}

func checkRevision(ctx context.Context, pr PullRequest, seen Revision) error {
	current, err := PullRequestRevision(ctx, pr)
	if err != nil {
		return err
	}
	if current != seen {
		return errors.New("PR が更新されています。最新の差分を開き直してください")
	}
	return nil
}

type ReviewEvent string

const (
	Approve        ReviewEvent = "APPROVE"
	RequestChanges ReviewEvent = "REQUEST_CHANGES"
)

func SubmitReview(ctx context.Context, pr PullRequest, seen Revision, event ReviewEvent, body string) error {
	if event != Approve && event != RequestChanges {
		return errors.New("レビュー種別が不正です")
	}
	if event == RequestChanges && strings.TrimSpace(body) == "" {
		return errors.New("変更依頼の本文を入力してください")
	}
	if err := checkRevision(ctx, pr, seen); err != nil {
		return err
	}
	endpoint := fmt.Sprintf("repos/%s/pulls/%d/reviews", pr.Repository.NameWithOwner, pr.Number)
	return pr.post(ctx, endpoint, map[string]string{"commit_id": seen.HeadRefOid, "event": string(event), "body": body})
}

func (pr PullRequest) commentsEndpoint() string {
	return fmt.Sprintf("repos/%s/pulls/%d/comments", pr.Repository.NameWithOwner, pr.Number)
}

func (pr PullRequest) post(ctx context.Context, endpoint string, data any) error {
	target, err := url.Parse(pr.URL)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = runWithInput(ctx, bytes.NewReader(payload), "api", "--hostname", target.Hostname(), "--method", "POST", endpoint, "--input", "-")
	return err
}

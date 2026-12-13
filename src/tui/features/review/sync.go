package review

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
)

type syncState struct {
	interval          time.Duration
	next, lastSuccess time.Time
	newCount          int
	failed            bool
}

func (u *Tab) cycleSyncInterval() {
	intervals := []time.Duration{0, time.Minute, 5 * time.Minute, 15 * time.Minute, 30 * time.Minute}
	index := slices.Index(intervals, u.sync.interval)
	u.sync.interval = intervals[(index+1)%len(intervals)]
	u.sync.next = time.Now().Add(u.sync.interval)
	u.context.SetText(u.Context())
}

// SyncIfDue はボードの定期更新から呼び出し、一覧を操作中のときだけ取得を始める。
func (u *Tab) SyncIfDue(now time.Time) bool {
	if u.sync.interval == 0 || now.Before(u.sync.next) || u.busy || !u.list.HasFocus() {
		return false
	}
	u.requestReview("")
	return true
}

func (s syncState) label() string {
	auto := "自動オフ"
	if s.interval > 0 {
		auto = fmt.Sprintf("自動%d分", int(s.interval.Minutes()))
	}
	last := "未取得"
	if !s.lastSuccess.IsZero() {
		last = fmt.Sprintf("最終成功 %s  新着%d件", s.lastSuccess.Format("01/02 15:04:05"), s.newCount)
	}
	if s.failed {
		last = "同期失敗  " + last
	}
	return last + "  " + auto
}

func countNewRequests(previous, current []github.PullRequest) int {
	type key struct {
		repository string
		number     int
	}
	seen := make(map[key]bool, len(previous))
	for _, pr := range previous {
		seen[key{strings.ToLower(pr.Repository.NameWithOwner), pr.Number}] = true
	}
	count := 0
	for _, pr := range current {
		id := key{strings.ToLower(pr.Repository.NameWithOwner), pr.Number}
		if !seen[id] {
			seen[id] = true
			count++
		}
	}
	return count
}

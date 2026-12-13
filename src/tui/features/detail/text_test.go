package detail

import (
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestAttemptTiming(t *testing.T) {
	now := time.Now()
	c := board.Card{Status: board.Running}
	if attemptTiming(c, now) != "" {
		t.Fatal("旧カードに実行時間が表示されました")
	}
	c.StartedAt = now.Add(-65 * time.Second)
	if !strings.Contains(attemptTiming(c, now), "経過時間: 1m5s") {
		t.Fatal(attemptTiming(c, now))
	}
	c.Status, c.FinishedAt = board.Done, now
	if !strings.Contains(attemptTiming(c, now.Add(time.Hour)), "所要時間: 1m5s") {
		t.Fatal(attemptTiming(c, now))
	}
}

func TestRefreshElapsedTimeKeepsChatPosition(t *testing.T) {
	c := board.Card{ID: 1, Status: board.Running, StartedAt: time.Now().Add(-time.Minute)}
	v := NewView(nil, func(string) {})
	v.Open("詳細", "更新前", 0, &c)
	v.Refresh(board.State{Cards: []board.Card{c}})
	if v.Card() != &c || !strings.Contains(v.GetText(false), "経過時間:") {
		t.Fatal("経過時間だけの更新が会話の変更として扱われました")
	}
}

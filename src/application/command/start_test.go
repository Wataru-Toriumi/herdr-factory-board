package command

import (
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

func TestStartCommandChecksPendingSchedule(t *testing.T) {
	now := time.Now()
	// 日付や分の境界をまたいでも対象外になるよう、数日・数時間離す。
	otherDay := string([]rune("日月火水木金土")[(now.Weekday()+3)%7])
	outside := schedule.Window{From: now.Add(6 * time.Hour).Format("15:04"), Until: now.Add(9 * time.Hour).Format("15:04")}
	for _, tc := range []struct {
		name    string
		card    board.Card
		window  schedule.Window
		wantErr string
	}{
		{"手動", board.Card{Status: board.Todo}, outside, ""},
		{"対象時間内", board.Card{Status: board.Todo, Source: "定期 #1", ScheduleID: 1}, schedule.Window{}, ""},
		{"対象時間外", board.Card{Status: board.Todo, Source: "定期 #1", ScheduleID: 1}, outside, "実行時間外"},
		{"旧形式・対象曜日外", board.Card{Status: board.Todo, Source: "定期 #1 09:00"}, schedule.Window{Days: otherDay}, "実行時間外"},
		{"実行元なし", board.Card{Status: board.Todo, ScheduleID: 1}, schedule.Window{}, "実行元"},
		{"解除済み", board.Card{Status: board.Todo, Source: "定期 #9", ScheduleID: 9}, schedule.Window{}, "ありません"},
		{"定期の再試行", board.Card{Status: board.Failed, Source: "定期 #1", ScheduleID: 1}, outside, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := store.Store{Dir: t.TempDir()}
			tc.card.ID = 2
			if err := s.Edit(func(b *board.State) error {
				b.AddSchedule(schedule.Rule{Time: "09:00", Window: tc.window})
				b.NextID = 2
				b.Cards = []board.Card{tc.card}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			_, err := Parse("start 2").Run(s, "true", s.Dir)
			want := tc.card
			if tc.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				want.QueueAttempt()
			} else if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("起動時のエラー = %v, 期待値 = %s", err, tc.wantErr)
			}
			if got, err := s.CardResult(2); err != nil || !got.Equal(want) {
				t.Fatalf("起動操作後のカード = %+v, 期待値 = %+v, %v", got, want, err)
			}
		})
	}
}

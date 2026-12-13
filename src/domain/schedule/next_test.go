package schedule

import (
	"strings"
	"testing"
	"time"
)

func TestNextOccurrenceUsesSchedulerRules(t *testing.T) {
	jst := time.FixedZone("JST", 9*3600)
	at := func(day, hour, minute int) time.Time {
		return time.Date(2026, 12, day, hour, minute, 0, 0, jst)
	}
	work := Window{Days: "月火水木金", From: "09:00", Until: "18:00"}
	night := Window{Days: work.Days, From: "22:00", Until: "02:00"}
	friday := at(4, 18, 0)
	for _, tc := range []struct {
		name      string
		rule      Rule
		now, want time.Time
	}{
		{"平日の間隔を週末も維持", Rule{Window: work, Interval: &Interval{Minutes: 15, NextRun: at(4, 17, 52).UTC()}}, friday, at(7, 9, 7)},
		{"日付をまたぐ時間帯の金曜深夜", Rule{Window: night, Interval: &Interval{Minutes: 15, NextRun: at(5, 0, 5)}}, at(4, 23, 51), at(7, 0, 5)},
		{"夜の開始時に当日朝の未実行分を拾う", Rule{Window: night, Time: "01:00"}, friday, at(4, 22, 0)},
		{"平日の日次", Rule{Window: work, Time: "09:30"}, friday, at(7, 9, 30)},
		{"当日実行済み", Rule{Window: Window{Days: "金"}, Time: "19:00", LastDate: "2026-12-04"}, friday, at(11, 19, 0)},
		{"復帰時に直近の回を実行", Rule{Window: work, Interval: &Interval{Minutes: 15, NextRun: at(4, 10, 0)}}, at(4, 11, 7), at(4, 11, 7)},
		{"30日より先に初めて曜日が合う", Rule{Window: Window{Days: "金"}, Interval: &Interval{Minutes: 8 * 24 * 60, NextRun: friday.AddDate(0, 0, 8)}}, friday, friday.AddDate(0, 0, 56)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.rule
			var anchor time.Time
			if r.Interval != nil {
				anchor = r.Interval.NextRun
			}
			next, ok := r.NextOccurrence(tc.now)
			if !ok || !next.Equal(tc.want) || next.Location() != jst || !r.Due(next) {
				t.Fatalf("次回 = %v, %v, 期待値 = %v", next, ok, tc.want)
			}
			if next.After(tc.now) && r.Due(next.Add(-time.Nanosecond)) {
				t.Fatal("次回より前に実行対象になりました")
			}
			if r.Interval != nil && r.Interval.NextRun != anchor {
				t.Fatal("表示用の計算で周期が変わりました")
			}
		})
	}
}

func TestIntervalWithoutOpportunity(t *testing.T) {
	now := time.Date(2026, 12, 4, 19, 0, 0, 0, time.FixedZone("JST", 9*3600))
	r := Rule{Window: Window{Days: "月火水木金", From: "09:00", Until: "18:00"}}
	if err := r.SetTiming(Every, "24h", now); err == nil || !strings.Contains(err.Error(), "実行間隔") || r.Interval != nil {
		t.Fatalf("時間帯外の登録 = %+v, %v", r, err)
	}
	r.Interval = &Interval{Minutes: 1440, NextRun: now.Add(24 * time.Hour)}
	if got := r.NextLabel(now); got != "実行機会なし" {
		t.Fatalf("旧設定の表示 = %q", got)
	}
	if err := r.SetTiming(Every, "1h", now); err != nil {
		t.Fatal(err)
	}
	if next, ok := r.NextOccurrence(now); !ok || !next.Equal(now.Add(62*time.Hour)) {
		t.Fatalf("間隔修正後の次回 = %v", next)
	}
}

func TestNextOccurrenceAfterResume(t *testing.T) {
	now := time.Date(2026, 12, 4, 19, 7, 0, 0, time.FixedZone("JST", 9*3600))
	r := Rule{Paused: true, Window: Window{From: "09:00", Until: "18:00"}, Interval: &Interval{Minutes: 1440, NextRun: now.Add(-9 * time.Hour)}}
	original := r.Interval.NextRun
	if _, ok := r.NextOccurrence(now); ok || r.NextLabel(now) != "一時停止中" {
		t.Fatal("一時停止中に次回が表示されました")
	}
	if err := r.SetPaused(false, now); err == nil || !r.Paused || r.Interval.NextRun != original {
		t.Fatalf("再開すると実行機会がなくなる予定 = %+v, %v", r, err)
	}
	resume := now.Add(15 * time.Hour)
	if err := r.SetPaused(false, resume); err != nil {
		t.Fatal(err)
	}
	if next, ok := r.NextOccurrence(resume); !ok || !next.Equal(resume.Add(24*time.Hour)) || !r.Due(next) {
		t.Fatalf("再開時刻からの周期 = %v", next)
	}
}

func TestNextOccurrenceAcrossDaylightSaving(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	now := time.Date(2026, 3, 7, 19, 0, 0, 0, ny)
	// 3月8日は 01:59 の次が 03:00。毎日指定は当日分を実行し、間隔指定は実時間で進む。
	daily := Rule{Time: "02:30", LastDate: "2026-03-07"}
	if next, ok := daily.NextOccurrence(now); !ok || !next.Equal(time.Date(2026, 3, 8, 3, 0, 0, 0, ny)) || !daily.Due(next) {
		t.Fatalf("夏時間開始日の未実行分 = %v", next)
	}
	r := Rule{Window: Window{From: "20:00", Until: "21:00"}}
	registered := now.AddDate(0, 0, -30)
	if err := r.SetTiming(Every, "24h", registered); err != nil {
		t.Fatal(err)
	}
	if next, ok := r.NextOccurrence(registered); !ok || !next.Equal(time.Date(2026, 3, 8, 20, 0, 0, 0, ny)) || !r.Due(next) {
		t.Fatalf("夏時間開始後の間隔指定 = %v", next)
	}
}

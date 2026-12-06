package schedule

import (
	"testing"
	"time"
)

func TestIntervalWindowKeepsCadenceAcrossWeekend(t *testing.T) {
	friday := time.Date(2026, 12, 4, 17, 52, 0, 0, time.Local)
	window, err := ParseWindow("平日", "09:00", "18:00")
	if err != nil {
		t.Fatal(err)
	}
	r := Rule{Window: window, Interval: &Interval{Minutes: 15, NextRun: friday}}
	monday := time.Date(2026, 12, 7, 9, 0, 0, 0, time.Local)
	for _, tc := range []struct {
		at  time.Time
		due bool
	}{
		{friday, true}, {friday.Add(8 * time.Minute), false},
		{friday.AddDate(0, 0, 1), false}, {friday.AddDate(0, 0, 2), false},
		{monday, false}, {monday.Add(7 * time.Minute), true},
	} {
		if got := r.Due(tc.at); got != tc.due {
			t.Fatalf("%v の実行判定 = %v", tc.at, got)
		}
		if tc.due {
			r.RecordOccurrence(tc.at)
		}
	}
	if !r.Interval.NextRun.Equal(monday.Add(22 * time.Minute)) {
		t.Errorf("次の実行時刻 = %v", r.Interval.NextRun)
	}
}

func TestOvernightWindowUsesCalendarDay(t *testing.T) {
	window, err := ParseWindow("平日", "22:00", "02:00")
	if err != nil {
		t.Fatal(err)
	}
	friday := time.Date(2026, 12, 4, 0, 0, 0, 0, time.Local)
	for _, tc := range []struct {
		hour  int
		allow bool
	}{{0, true}, {2, false}, {21, false}, {22, true}, {24, false}} {
		if window.Allows(friday.Add(time.Duration(tc.hour)*time.Hour)) != tc.allow {
			t.Errorf("金曜0時から%d時間後の判定が不正です", tc.hour)
		}
	}
}

func TestDailyWindowAndValidation(t *testing.T) {
	for _, input := range [][3]string{{"月X", "", ""}, {"", "9:00", "17:00"}, {"平日", "09:00", ""}, {"", "", "18:00"}, {"", "11:00", "11:00"}, {"", "24:00", "06:00"}} {
		if _, err := ParseWindow(input[0], input[1], input[2]); err == nil {
			t.Errorf("無効な入力を受理: %v", input)
		}
	}
	w, err := ParseWindow("金月月", "09:00", "24:00")
	if err != nil || w.Days != "月金" {
		t.Fatalf("指定曜日 = %+v, %v", w, err)
	}
	r := Rule{Window: w}
	monday := time.Date(2026, 12, 7, 9, 0, 0, 0, time.Local)
	if err := r.SetTiming(Daily, "08:59", monday); err == nil {
		t.Fatal("時間帯外の指定時刻を受理")
	}
	if err := r.SetTiming(Daily, "09:00", monday); err != nil {
		t.Fatal(err)
	}
	if !r.Due(monday) || r.Due(monday.AddDate(0, 0, 1)) {
		t.Fatal("曜日または開始時刻の判定が不正です")
	}
}

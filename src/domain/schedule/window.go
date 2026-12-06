package schedule

import (
	"errors"
	"strings"
	"time"
)

// Window の空欄は全曜日・終日を表す。曜日は実行マシンのローカル日付で判定する。
type Window struct {
	Days  string `json:",omitempty"`
	From  string `json:",omitempty"`
	Until string `json:",omitempty"`
}

const weekdays = "月火水木金土日"

func ParseWindow(days, from, until string) (Window, error) {
	w := Window{From: strings.TrimSpace(from), Until: strings.TrimSpace(until)}
	switch days = strings.TrimSpace(days); days {
	case "", "毎日":
	case "平日":
		w.Days = "月火水木金"
	default:
		for _, day := range days {
			if !strings.ContainsRune(weekdays, day) {
				return Window{}, errors.New("曜日は「平日」「毎日」または「月水金」のように入力してください")
			}
		}
		for _, day := range weekdays {
			if strings.ContainsRune(days, day) {
				w.Days += string(day)
			}
		}
		if w.Days == weekdays {
			w.Days = ""
		}
	}
	if w.From == "" && w.Until == "" {
		return w, nil
	}
	if !clockValid(w.From) || (!clockValid(w.Until) && w.Until != "24:00") || w.From == w.Until {
		return Window{}, errors.New("開始・終了に異なる時刻を HH:MM で入力してください（終日は両方空欄）")
	}
	return w, nil
}

func clockValid(value string) bool {
	clock, err := time.Parse("15:04", value)
	return err == nil && clock.Format("15:04") == value
}

func (w Window) containsClock(clock string) bool {
	if w.From == "" {
		return true
	}
	if w.From > w.Until {
		return clock >= w.From || clock < w.Until
	}
	return clock >= w.From && clock < w.Until
}

func (w Window) Allows(at time.Time) bool {
	if w.Days != "" && !strings.Contains(w.Days, [...]string{"日", "月", "火", "水", "木", "金", "土"}[at.Weekday()]) {
		return false
	}
	return w.From == "" || w.containsClock(at.Format("15:04"))
}

func (w Window) Label() string {
	days := w.Days
	if days == "月火水木金" {
		days = "平日"
	}
	if w.From == "" {
		return days
	}
	return strings.TrimSpace(days + " " + w.From + "〜" + w.Until)
}

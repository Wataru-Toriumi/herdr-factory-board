// Package schedule は定期実行の時刻と実行履歴を管理する。
package schedule

import (
	"errors"
	"fmt"
	"time"
)

// Rule はボードに保存する定期実行の予定を表す。
type Rule struct {
	Window
	ID                          int
	Time, Prompt, Dir, LastDate string
	Agent                       string    `json:",omitempty"`
	Interval                    *Interval `json:",omitempty"`
	Paused                      bool      `json:",omitempty"`
}

// IndexByID は指定した予定番号の位置を返す。見つからなければ -1 を返す。
func IndexByID(rules []Rule, id int) int {
	for i := range rules {
		if rules[i].ID == id {
			return i
		}
	}
	return -1
}

// Interval は分単位の実行間隔と次の予定時刻を保持する。
type Interval struct {
	Minutes int64
	NextRun time.Time
}

const (
	Daily = "daily"
	Every = "every"
)

// TimingKind は保存済みの予定の種類を返す。間隔の情報がない旧形式の予定も毎日実行として扱う。
func (r Rule) TimingKind() string {
	if r.Interval != nil {
		return Every
	}
	return Daily
}

// TimingValue は編集できる設定値を返す。実行に伴って変わる次回時刻は含めない。
func (r Rule) TimingValue() string {
	if r.Interval != nil {
		return fmt.Sprintf("%dm", r.Interval.Minutes)
	}
	return r.Time
}

// SetTiming は毎日の実行時刻または実行間隔を設定する。
func (r *Rule) SetTiming(kind, when string, now time.Time) error {
	if kind == Every {
		period, err := time.ParseDuration(when)
		if err != nil || period < time.Minute || period%time.Minute != 0 {
			return errors.New("間隔は 15m のように1分単位で指定してください")
		}
		next := r.Interval
		if next == nil || next.period() != period {
			next = &Interval{Minutes: int64(period / time.Minute), NextRun: now.Add(period)}
		}
		return r.setInterval(next, now)
	}

	if !clockValid(when) {
		return errors.New("時刻は HH:MM の形式で指定してください")
	}
	if !r.Window.containsClock(when) {
		return errors.New("毎日の実行時刻は実行時間帯の中に設定してください")
	}
	if r.Time != when {
		r.Time = when
		if when < now.Format("15:04") {
			r.LastDate = now.Format("2006-01-02")
		}
	}
	return nil
}

func (r *Rule) setInterval(next *Interval, now time.Time) error {
	candidate := *r
	candidate.Interval, candidate.Paused = next, false
	if _, ok := candidate.NextOccurrence(now); !ok {
		return errors.New("実行機会がありません。実行間隔・実行曜日・時間帯を変更してください")
	}
	r.Interval = next
	return nil
}

func (i Interval) period() time.Duration {
	return time.Duration(i.Minutes) * time.Minute
}

// Frequency はボードに表示する頻度を返す。
func (r Rule) Frequency() string {
	label := r.Window.Label()
	if r.Interval != nil {
		frequency := fmt.Sprintf("%d分おき", r.Interval.Minutes)
		if label != "" {
			return frequency + " · " + label
		}
		return frequency
	}
	if label == "" {
		return "毎日 " + r.Time
	}
	return r.Time + " · " + label
}

// Due は現在時刻までに未実行の予定があるかを返す。
func (r Rule) Due(now time.Time) bool {
	if r.Paused || !r.Window.Allows(now) {
		return false
	}
	if i := r.Interval; i != nil {
		return i.period() > 0 && !i.NextRun.IsZero() && !now.Before(i.NextRun) && r.Window.Allows(i.latest(now))
	}
	return r.LastDate < now.Format("2006-01-02") && r.Time <= now.Format("15:04")
}

// SetPaused は再開時に休止中の回を飛ばし、次の予定から実行する。
func (r *Rule) SetPaused(paused bool, now time.Time) error {
	if r.Paused == paused {
		return nil
	}
	if !paused {
		if i := r.Interval; i != nil {
			next := &Interval{Minutes: i.Minutes, NextRun: now.Add(i.period())}
			if err := r.setInterval(next, now); err != nil {
				return err
			}
		} else if r.Time <= now.Format("15:04") {
			r.LastDate = now.Format("2006-01-02")
		}
	}
	r.Paused = paused
	return nil
}

// latest は登録した間隔に沿って、now 以前で最も新しい回の時刻を返す。
func (i Interval) latest(now time.Time) time.Time {
	return now.Add(-(now.Sub(i.NextRun) % i.period()))
}

// RecordOccurrence は Due が成立した予定の実行を記録し、履歴カードの作成元を返す。
func (r *Rule) RecordOccurrence(now time.Time) string {
	if i := r.Interval; i != nil {
		// 休止中に複数回分を過ぎた場合も、登録時刻を基準に直近の一回を記録する。
		scheduled := i.latest(now)
		i.NextRun = scheduled.Add(i.period())
		return fmt.Sprintf("定期 #%d %s", r.ID, scheduled.Format("2006-01-02 15:04"))
	}
	r.LastDate = now.Format("2006-01-02")
	return fmt.Sprintf("定期 #%d %s %s", r.ID, r.LastDate, r.Time)
}

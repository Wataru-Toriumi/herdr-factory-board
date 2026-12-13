package schedule

import "time"

// NextOccurrence は現在の実行機会を含め、次に Due が成立する日時を現地時刻で返す。
// 停止中や、曜日・時間帯に合う回がない場合は false を返す。
func (r Rule) NextOccurrence(now time.Time) (time.Time, bool) {
	if r.Paused {
		return time.Time{}, false
	}
	if r.Interval != nil {
		return r.nextInterval(now)
	}
	clock, err := time.Parse("15:04", r.Time)
	if err != nil {
		return time.Time{}, false
	}
	if r.Due(now) {
		return now, true
	}
	// 同じ曜日の次回まで調べる。夏時間への移行で指定時間帯が消えた場合はさらに翌週を見る。
	lastDay := 7
	for day := 0; day <= lastDay; day++ {
		start := time.Date(now.Year(), now.Month(), now.Day()+day, 0, 0, 0, 0, now.Location())
		end := start.AddDate(0, 0, 1)
		if end.Sub(start) != 24*time.Hour {
			// 現地時刻が飛ぶ日や重複する日だけ、実時間の順に判定する。
			lastDay = 14
			for at := start; at.Before(end); at = at.Add(time.Minute) {
				if at.After(now) && r.Due(at) {
					return at, true
				}
			}
			continue
		}
		at := start.Add(time.Duration(clock.Hour()*60+clock.Minute()) * time.Minute)
		// 日付をまたぐ時間帯では、未実行の朝の分が夜の開始時に対象になる。
		if !at.After(now) && r.From > r.Until && r.Time < r.Until {
			open, _ := time.Parse("15:04", r.From)
			at = start.Add(time.Duration(open.Hour()*60+open.Minute()) * time.Minute)
		}
		if at.After(now) && r.Due(at) {
			return at, true
		}
	}
	return time.Time{}, false
}

func (r Rule) nextInterval(now time.Time) (time.Time, bool) {
	i := r.Interval
	if i.period() <= 0 || i.NextRun.IsZero() {
		return time.Time{}, false
	}
	if r.Due(now) {
		return now, true
	}
	at := i.NextRun.In(now.Location())
	if !at.After(now) {
		at = i.latest(now).Add(i.period())
	}

	// 週の分数と間隔の最大公約数から、同じ曜日・時刻に戻るまでの回数を求める。
	const week = 7 * 24 * 60
	a, b := int64(week), i.Minutes
	for b != 0 {
		a, b = b, a%b
	}
	count := week / a
	// 夏時間のある地域では、同じ間隔でも現地時刻が変わるため季節を一巡する。
	if _, end := at.ZoneBounds(); !end.IsZero() {
		count = max(count, 366*24*60/i.Minutes+1)
	}
	for ; count > 0; count-- {
		if r.Window.Allows(at) {
			return at, true
		}
		at = at.Add(i.period())
	}
	return time.Time{}, false
}

func (r Rule) NextLabel(now time.Time) string {
	if r.Paused {
		return "一時停止中"
	}
	if at, ok := r.NextOccurrence(now); ok {
		return "次回 " + at.Format("2006-01-02 15:04")
	}
	return "実行機会なし"
}

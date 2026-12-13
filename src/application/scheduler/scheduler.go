// Package scheduler は定期実行の予定を管理し、実行時刻を迎えたカードを起動する。
package scheduler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/worker"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/herdr"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

// 稼働確認と起動を直列化し、確認中の一時的なロックを別のスケジューラーの稼働と誤認するのを防ぐ。
func schedulerLease(s store.Store, probe bool) (lease *os.File, active bool, err error) {
	gate, err := s.Lock("scheduler-start.lock", false)
	if err != nil {
		return nil, false, err
	}
	defer gate.Close()
	l, err := s.Lock("scheduler.lock", true)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return nil, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	if probe {
		return nil, false, l.Close()
	}
	return l, false, nil
}

func Running(s store.Store) (bool, error) {
	_, active, err := schedulerLease(s, true)
	return active, err
}

// すでに稼働中なら nil を返す。取得したロックは終了時に閉じる。
func tryAcquireSchedulerLock(s store.Store) (*os.File, error) {
	lock, _, err := schedulerLease(s, false)
	return lock, err
}

func EnsureRunning(s store.Store, herdrBin string) error {
	active, err := Running(s)
	if err != nil || active {
		return err
	}
	err = herdr.OpenPlugin(herdrBin, "scheduler")
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w。停止中なら scheduler で再試行", err)
	}
	return err
}

// 同じ予定の二重実行を防ぐため、実行時刻の更新と履歴カードの作成を一度に保存する。
func RunDue(s store.Store, herdrBin string, now time.Time) error {
	return runDue(s, herdrBin, func() time.Time { return now })
}

func runDue(s store.Store, herdrBin string, clock func() time.Time) error {
	now := clock()
	b, err := s.Read()
	if err != nil {
		return err
	}
	// 実行時刻を迎えた予定があるときだけ書き込む。
	// 読み込み後に予定が変更されることがあるため、ロックを取得してから再確認する。
	if b.HasDueSchedule(now) {
		err = s.Edit(func(current *board.State) error {
			stopping := make(map[int]bool)
			for _, r := range current.Schedules {
				if !r.Due(now) {
					continue
				}
				locked, err := worker.ScheduleLocked(s, r.ID)
				if err != nil {
					return err
				}
				stopping[r.ID] = locked
			}
			current.RecordDueSchedules(now, stopping)
			b = *current
			return nil
		})
		if err != nil {
			return err
		}
	}
	// 前回の停止直前に保存した未実行の定期カードも起動する。
	for _, c := range b.Cards {
		if c.Status == board.Todo && c.SourceScheduleID() > 0 {
			if launchErr := startPending(s, herdrBin, c.ID, clock); launchErr != nil {
				err = errors.Join(err, launchErr)
			}
		}
	}
	return err
}

// 起動予約の直前に現在の予定と時刻を照合する。復帰直後や複数カードの起動中に
// 終了時刻を越えた場合も、未起動カードを次の実行時間帯まで残す。
func startPending(s store.Store, herdrBin string, id int, clock func() time.Time) error {
	var attempt int
	skip := errors.New("起動を見送る")
	err := s.Edit(func(b *board.State) error {
		c, err := b.FindCard(id)
		if err != nil {
			return err
		}
		scheduleID := c.SourceScheduleID()
		if c.Status != board.Todo || scheduleID <= 0 {
			return skip
		}
		i := schedule.IndexByID(b.Schedules, scheduleID)
		if i < 0 {
			// 旧版で解除された予定の待機カードも、起動せずに中止として保存する。
			c.Cancel()
			return nil
		}
		if c.Source == "" || b.HasScheduleWorker(scheduleID) || !b.Schedules[i].Window.Allows(clock()) {
			return skip
		}
		locked, err := worker.ScheduleLocked(s, scheduleID)
		if err != nil {
			return err
		}
		if locked {
			return skip
		}
		attempt = c.QueueAttempt()
		return nil
	})
	if err == skip {
		return nil
	}
	if err != nil || attempt == 0 {
		return err
	}
	return worker.LaunchAttempt(s, herdrBin, id, attempt)
}

func Run(s store.Store, herdrBin string) error {
	lock, err := tryAcquireSchedulerLock(s)
	if err != nil || lock == nil {
		return err
	}
	defer lock.Close()
	fmt.Println("Factory Board 定期実行中。このタブを閉じると停止します。")
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		if err := runDue(s, herdrBin, time.Now); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		<-ticker.C
	}
}

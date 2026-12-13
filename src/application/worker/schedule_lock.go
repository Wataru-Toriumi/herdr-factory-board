package worker

import (
	"errors"
	"fmt"
	"os"
	"syscall"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
)

// カードがキャンセル済みになっても、同じ予定のロックは担当の終了まで保持する。
// ボードの保存ロック内から呼ぶため、他のワーカーの終了をここでは待たない。
func lockSchedule(s store.Store, id int) (*os.File, error) {
	return s.Lock(fmt.Sprintf("schedule-%d.lock", id), true)
}

// ScheduleLocked は起動予約の直前に、カードの状態だけでは分からない停止待ちを調べる。
func ScheduleLocked(s store.Store, id int) (bool, error) {
	if id == 0 {
		return false, nil
	}
	lock, err := lockSchedule(s, id)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, lock.Close()
}

func CheckScheduleStopped(s store.Store, id int) error {
	locked, err := ScheduleLocked(s, id)
	if locked {
		return fmt.Errorf("定期実行 #%d の前回の担当が終了するまでお待ちください", id)
	}
	return err
}

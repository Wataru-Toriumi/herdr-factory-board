package worker

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/worktree"
)

func worktreeRoot(s store.Store, id int, branch string) string {
	key := sha256.Sum256([]byte(branch))
	return filepath.Join(s.Dir, "worktrees", fmt.Sprintf("card-%d-%x", id, key[:6]))
}

func CreateWorktree(s store.Store, seen board.Card, branch, base string) error {
	if !seen.CanConfigure() || seen.Worktree != nil {
		return errors.New("専用の作業先がない未着手の手動タスクを選んでください")
	}
	lock, err := s.Lock(fmt.Sprintf("worktree-%d.lock", seen.ID), true)
	if err != nil {
		return fmt.Errorf("Worktree の作成を開始できません: %w", err)
	}
	defer lock.Close()
	b, err := s.Read()
	if err != nil {
		return err
	}
	c, err := b.FindCard(seen.ID)
	if err != nil || !c.Equal(seen) {
		return errors.New("カードが更新されました。詳細を確認してください")
	}
	// Git の処理中はボード全体のロックを取らず、保存時にもう一度照合する。
	root := worktreeRoot(s, seen.ID, branch)
	w, err := worktree.Create(seen.Dir, root, branch, base)
	if err != nil {
		return err
	}
	err = s.EditCard(seen.ID, func(c *board.Card) error {
		if !c.Equal(seen) {
			return errors.New("カードが更新されました")
		}
		c.Worktree = w
		return nil
	})
	if err != nil {
		return fmt.Errorf("作成済みの %s (%s) は未登録です。git worktree list で確認してください: %w", root, branch, err)
	}
	return nil
}

// ManageWorktree は確認画面のカードを照合し、処理中の実行・相談と競合させない。
func ManageWorktree(s store.Store, seen board.Card, restore bool) error {
	w := seen.Worktree
	if !seen.IsManual() || w == nil || w.Root != worktreeRoot(s, seen.ID, w.Branch) {
		return errors.New("このカード専用の Worktree を確認できません")
	}
	if seen.Status == board.Starting || seen.Status == board.Running {
		return errors.New("作業が終了するまでお待ちください")
	}
	if !restore && seen.Status != board.Done && seen.Status != board.Canceled {
		return errors.New("完了・キャンセル済みのカードだけ削除できます")
	}
	for _, name := range []string{fmt.Sprintf("worktree-%d.lock", seen.ID), workerLockName(seen.ID), fmt.Sprintf("chat-%d.lock", seen.ID)} {
		lock, err := s.Lock(name, true)
		if err != nil {
			return fmt.Errorf("作業や相談が終了してから再試行してください: %w", err)
		}
		defer lock.Close()
	}
	b, err := s.Read()
	if err != nil {
		return err
	}
	c, err := b.FindCard(seen.ID)
	if err != nil || !c.Equal(seen) {
		return errors.New("カードが更新されました。一覧を開き直してください")
	}
	if restore {
		return worktree.Restore(*c)
	}
	return worktree.Remove(*c)
}

package worktree

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

// Status は一覧と操作直前の両方で確認する。Changes には無視対象のファイルも含む。
type Status struct {
	Missing bool
	Changes string
}

func Inspect(c board.Card) (Status, error) {
	w := c.Worktree
	if w == nil || !filepath.IsAbs(w.Root) || !filepath.IsAbs(c.Dir) {
		return Status{}, errors.New("Worktree の保存先が不正です")
	}
	prefix, err := git(c.Dir, "rev-parse", "--show-prefix")
	if err != nil || filepath.Join(w.Root, prefix) != w.Dir {
		return Status{}, errors.New("元の作業先を確認できません")
	}
	// 管理ディレクトリが別の場所に差し替えられていたら操作しない。
	if parent, err := os.Lstat(filepath.Dir(w.Root)); err == nil && !parent.IsDir() {
		return Status{}, errors.New("Worktree の管理ディレクトリを確認してください")
	}
	info, err := os.Lstat(w.Root)
	if errors.Is(err, os.ErrNotExist) {
		if _, err := git(c.Dir, "check-ref-format", "refs/heads/"+w.Branch); err != nil || strings.HasPrefix(w.Branch, "-") {
			return Status{}, errors.New("復元先のブランチ名が不正です")
		}
		ref := "refs/heads/" + w.Branch
		if _, err := git(c.Dir, "show-ref", "--verify", "--quiet", ref); err != nil {
			return Status{}, errors.New("削除済み・元のブランチがありません")
		}
		if _, err := git(c.Dir, "merge-base", "--is-ancestor", w.Base, ref); err != nil {
			return Status{}, errors.New("削除済み・作成元とブランチの履歴を確認できません")
		}
		if prefix != "" {
			kind, err := git(c.Dir, "cat-file", "-t", ref+":"+strings.TrimSuffix(prefix, "/"))
			if err != nil || kind != "tree" {
				return Status{}, errors.New("復元先のブランチに作業ディレクトリがありません")
			}
		}
		return Status{Missing: true}, nil
	}
	if err != nil {
		return Status{}, err
	}
	if !info.IsDir() {
		return Status{}, errors.New("Worktree の保存先がディレクトリではありません")
	}
	if err := Verify(c); err != nil {
		return Status{}, err
	}
	changes, err := git(w.Root, "status", "--porcelain=v1", "--ignored", "--untracked-files=all", "--ignore-submodules=none")
	return Status{Changes: changes}, err
}

func Remove(c board.Card) error {
	status, err := Inspect(c)
	if err != nil {
		return err
	}
	if status.Missing {
		return errors.New("Worktree はすでに削除されています")
	}
	if status.Changes != "" {
		return errors.New("変更・未追跡・無視対象のファイルがあるため削除できません")
	}
	_, err = git(c.Dir, "worktree", "remove", "--", c.Worktree.Root)
	return err
}

func Restore(c board.Card) error {
	status, err := Inspect(c)
	if err != nil {
		return err
	}
	if !status.Missing {
		return errors.New("既存の Worktree は上書きできません")
	}
	w := c.Worktree
	if err := os.MkdirAll(filepath.Dir(w.Root), 0700); err != nil {
		return err
	}
	if _, err := git(c.Dir, "worktree", "add", "--no-guess-remote", "--", w.Root, w.Branch); err != nil {
		return err
	}
	if err := Verify(c); err != nil {
		return fmt.Errorf("復元した %s を確認してください: %w", w.Root, err)
	}
	return nil
}

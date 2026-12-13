// Package worktree は手動タスク用の Git 作業ツリーを作成・検証する。
package worktree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/internal/cli"
)

func git(dir string, args ...string) (string, error) {
	cmd := cli.Command{Name: "git", Dir: dir, Timeout: 30 * time.Second, WaitDelay: time.Second}
	data, err := cmd.Output(context.Background(), args...)
	if errors.Is(err, context.DeadlineExceeded) {
		return "", errors.New("Git がタイムアウトしました。git worktree list で作成状況を確認してください")
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", fmt.Errorf("Git: %s", strings.TrimSpace(string(exit.Stderr)))
	}
	return strings.TrimSuffix(string(data), "\n"), err
}

func Head(dir string) (string, error) {
	if !filepath.IsAbs(dir) {
		return "", errors.New("作業先を指定してください")
	}
	return git(dir, "rev-parse", "--verify", "HEAD^{commit}")
}

// Create は指定コミットから新しいブランチだけを作る。既存の場所やブランチは再利用しない。
func Create(project, root, branch, base string) (*board.Worktree, error) {
	head, err := Head(project)
	if err != nil {
		return nil, err
	}
	if head != base {
		return nil, errors.New("作成元が変わりました。詳細で b を押して確認し直してください")
	}
	if !filepath.IsAbs(root) {
		return nil, errors.New("Worktree の保存先が不正です")
	}
	if _, err := os.Lstat(root); err == nil {
		return nil, fmt.Errorf("既存の場所は使用できません: %s", root)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if _, err := git(project, "check-ref-format", "refs/heads/"+branch); err != nil || strings.HasPrefix(branch, "-") {
		return nil, errors.New("新しいブランチ名を指定してください")
	}
	prefix, err := git(project, "rev-parse", "--show-prefix")
	if err != nil {
		return nil, err
	}
	if prefix != "" {
		if _, err := git(project, "cat-file", "-e", base+":"+strings.TrimSuffix(prefix, "/")); err != nil {
			return nil, errors.New("作業先が作成元コミットに含まれていません")
		}
	}
	if err := os.MkdirAll(filepath.Dir(root), 0700); err != nil {
		return nil, err
	}
	if _, err := git(project, "worktree", "add", "-b", branch, root, base); err != nil {
		return nil, fmt.Errorf("%s の作成失敗。git worktree list で確認してください: %w (%s)", branch, err, root)
	}
	return &board.Worktree{Root: root, Dir: filepath.Join(root, prefix), Branch: branch, Base: base}, nil
}

// Verify は削除やブランチ変更の後に別の作業先で実行してしまうのを防ぐ。
func Verify(c board.Card) error {
	w := c.Worktree
	if w == nil {
		return nil
	}
	if !filepath.IsAbs(w.Root) || !filepath.IsAbs(w.Dir) || !filepath.IsAbs(c.Dir) {
		return errors.New("Worktree の保存先が不正です")
	}
	branch, err := git(w.Dir, "symbolic-ref", "--quiet", "HEAD")
	if err != nil || branch != "refs/heads/"+w.Branch {
		return fmt.Errorf("Worktree %s とブランチ %s を確認してください", w.Dir, w.Branch)
	}
	top, err := git(w.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	actual, err := os.Stat(top)
	if err != nil {
		return err
	}
	root, err := os.Stat(w.Root)
	if err != nil || !os.SameFile(root, actual) {
		return errors.New("Worktree のルートが変わりました")
	}
	project, err := commonDir(c.Dir)
	if err != nil {
		return err
	}
	linked, err := commonDir(w.Dir)
	if err != nil || !os.SameFile(project, linked) {
		return errors.New("作業先とは異なるリポジトリです")
	}
	return nil
}

func commonDir(dir string) (os.FileInfo, error) {
	path, err := git(dir, "rev-parse", "--git-common-dir")
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return os.Stat(path)
}

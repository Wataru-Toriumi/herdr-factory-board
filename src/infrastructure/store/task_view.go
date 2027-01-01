package store

import (
	"errors"
	"os"
	"path/filepath"
)

// タスク表示の設定はワークスペース内で共有し、カードの更新・移行とは独立して保存する。
const taskViewFile = "task-view"

func (s Store) TaskListView() (bool, error) {
	data, err := os.ReadFile(filepath.Join(s.Dir, taskViewFile))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return string(data) == "list", err
}

func (s Store) SaveTaskListView(list bool) error {
	name := "board"
	if list {
		name = "list"
	}
	return s.writeBoardFile(func(f *os.File) error {
		_, err := f.WriteString(name)
		return err
	}, func(tmp string) error {
		return os.Rename(tmp, filepath.Join(s.Dir, taskViewFile))
	})
}

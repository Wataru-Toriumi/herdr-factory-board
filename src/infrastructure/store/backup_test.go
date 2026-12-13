package store

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestBackupAndRestoreLegacyBoard(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	path := filepath.Join(s.Dir, "board.json")
	backup := filepath.Join(s.Dir, legacyBackup)
	original, err := os.ReadFile("testdata/legacy.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	before, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(backup); !os.IsNotExist(err) {
		t.Fatalf("読み込みだけでバックアップを作成しました: %v", err)
	}
	update := func(b *board.State) error {
		b.NewCard("移行後の変更", "/api", "")
		return nil
	}
	if err := s.Edit(update); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(backup)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("バックアップの権限: %v %v", info, err)
	}
	if err := s.Edit(update); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(backup)
	if err != nil || !bytes.Equal(saved, original) {
		t.Fatalf("元のファイルを保持できていません: %v", err)
	}
	if err := os.WriteFile(path, saved, 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Read(); err != nil || !reflect.DeepEqual(got, before) {
		t.Fatalf("復元後の状態: %+v %v", got, err)
	}
	// 復元直後はバックアップ確定後・本体置換前に中断した場合と同じ。
	if err := s.Edit(update); err != nil {
		t.Fatal(err)
	}
	if reused, err := os.Stat(backup); err != nil || !os.SameFile(info, reused) {
		t.Fatalf("中断後にバックアップを作り直しました: %v", err)
	}
	if got, err := s.Read(); err != nil || len(got.Cards) != len(before.Cards)+1 {
		t.Fatalf("再試行後の状態: %+v %v", got, err)
	}
}

func TestBackupFailurePreservesBothFiles(t *testing.T) {
	for _, tc := range []struct {
		name, saved string
		mode        os.FileMode
	}{
		{"別の世代", "別のデータ", 0600},
		{"権限が広い", "{}", 0644},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := Store{Dir: t.TempDir()}
			path := filepath.Join(s.Dir, "board.json")
			backup := filepath.Join(s.Dir, legacyBackup)
			for name, data := range map[string]string{path: "{}", backup: tc.saved} {
				if err := os.WriteFile(name, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Chmod(backup, tc.mode); err != nil {
				t.Fatal(err)
			}
			if err := s.Edit(func(*board.State) error { return nil }); err == nil {
				t.Fatal("バックアップを確保できないのに更新しました")
			}
			for name, want := range map[string]string{path: "{}", backup: tc.saved} {
				if got, err := os.ReadFile(name); err != nil || string(got) != want {
					t.Fatalf("%s が変更されました: %s %v", name, got, err)
				}
			}
		})
	}
}

package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestLegacyBoardMigration(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	path := filepath.Join(s.Dir, "board.json")
	data, err := os.ReadFile("testdata/legacy.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	var want board.State
	if err = json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	want.Cards[1].ScheduleID = 7
	got, err := s.Read()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("移行結果: %+v %v", got, err)
	}
	stop := errors.New("中断")
	if err = s.Edit(func(b *board.State) error { b.Cards = nil; return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != string(data) {
		t.Fatal("保存前に元のデータが変わりました")
	}
	if _, err := os.Stat(filepath.Join(s.Dir, legacyBackup)); !os.IsNotExist(err) {
		t.Fatalf("更新の中断時にバックアップを作成しました: %v", err)
	}
	done := make(chan error, 4)
	for i := 0; i < cap(done); i++ {
		go func() { done <- s.Edit(func(b *board.State) error { b.NewCard("新規", "/api", ""); return nil }) }()
	}
	for i := 0; i < cap(done); i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		want.NewCard("新規", "/api", "")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file boardFile
	if err = json.Unmarshal(raw, &file); err != nil || file.SchemaVersion != 1 || !reflect.DeepEqual(file.State, want) {
		t.Fatalf("保存結果: %s %v", raw, err)
	}
}

func TestRejectUnsupportedBoard(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	path := filepath.Join(s.Dir, "board.json")
	for _, raw := range []string{`{"SchemaVersion":2,"Cards":{}}`, `{"SchemaVersion":2}`, `null`, `{"Cards":`} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		err := s.Edit(func(*board.State) error { t.Fatal("更新が実行されました"); return nil })
		if err == nil || strings.Contains(raw, "SchemaVersion") && !strings.Contains(err.Error(), "更新") {
			t.Fatalf("エラー: %v", err)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != raw {
			t.Fatal("元のデータが変わりました")
		}
		if _, err := os.Stat(filepath.Join(s.Dir, legacyBackup)); !os.IsNotExist(err) {
			t.Fatalf("非対応の保存形式をバックアップしました: %v", err)
		}
	}
}

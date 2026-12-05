package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
)

func TestWorkspaceSidebarReportsChangesAndRenewsWhileOpen(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "args")
	t.Setenv("REPORT_LOG", log)
	bin := filepath.Join(dir, "herdr")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf '<%s>' \"$@\" >> \"$REPORT_LOG\"\nprintf '\\n' >> \"$REPORT_LOG\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	b := boardSnapshot{readAt: time.Unix(100, 0)}
	b.state.Cards = []board.Card{
		{Status: board.AwaitingDesignReview}, {Status: board.AwaitingResultReview},
		{Status: board.Starting}, {Status: board.Running, ScheduleID: 1},
		{Status: board.Todo}, {Status: board.Done}, {Status: board.Canceled}, {Status: board.Failed},
	}
	sidebar := workspaceSidebar{id: "ws-test"}
	update := func(seconds int64) {
		b.readAt = time.Unix(seconds, 0)
		sidebar.update(context.Background(), bin, b)
	}
	update(100)
	update(102)
	update(130)
	b.state.Cards = nil
	b.readErr = errors.New("読込失敗")
	update(132)
	b.readErr = nil
	update(134)
	update(136)
	got, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "<workspace><report-metadata><ws-test><--source><factory-board><--seq>"
	const value = "<--token><factory_board=設計承認待ち1件 · 実装レビュー待ち1件 · 進行中2件><--ttl-ms><60000>\n"
	want := prefix + "<100000000>" + value + prefix + "<130000000>" + value + prefix + "<134000000><--clear-token><factory_board>\n"
	if string(got) != want {
		t.Fatalf("Spaces への送信内容:\n%s\n期待値:\n%s", got, want)
	}
}

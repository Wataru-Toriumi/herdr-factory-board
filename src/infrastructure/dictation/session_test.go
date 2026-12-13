package dictation

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// 外部コマンドを起動せず、標準入出力だけで録音ヘルパーの応答を再現する。
func startHelper(t *testing.T, body string) *Session {
	t.Helper()
	path := filepath.Join(t.TempDir(), "helper")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nset -eu\n"+body+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	s, err := Start(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Cancel)
	return s
}

func nextUpdate(t *testing.T, s *Session, wantOpen bool) Update {
	t.Helper()
	select {
	case u, ok := <-s.Updates:
		if ok != wantOpen {
			t.Fatalf("通知チャネルの状態 = %t, 通知 = %+v", ok, u)
		}
		return u
	case <-time.After(5 * time.Second):
		t.Fatal("通知が届きません")
		return Update{}
	}
}

func TestStopReturnsTranscript(t *testing.T) {
	s := startHelper(t, `echo ready
IFS= read -r command
test "$command" = stop
printf '  日本語の認識結果\n次の行  \n'`)
	if u := nextUpdate(t, s, true); u != (Update{Ready: true}) {
		t.Fatalf("準備完了: %+v", u)
	}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	if u := nextUpdate(t, s, true); u != (Update{Text: "日本語の認識結果\n次の行"}) {
		t.Fatalf("認識結果: %+v", u)
	}
	nextUpdate(t, s, false)
}

func TestHelperErrors(t *testing.T) {
	if _, err := Start(filepath.Join(t.TempDir(), "missing")); !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "再ビルド") {
		t.Fatalf("起動失敗: %v", err)
	}
	for _, tc := range []struct {
		name, script string
		ready        bool
		want         string
	}{
		{"準備通知なし", `printf 'unexpected\n結果\n'`, false, "音声を認識できませんでした"},
		{"空の結果", `printf 'ready\n \n'`, true, "音声を認識できませんでした"},
		{"準備前の異常終了", `echo '権限がありません' >&2; exit 3`, false, "権限がありません"},
		{"準備後の異常終了", `echo ready; echo ' 認識エラー ' >&2; exit 7`, true, "認識エラー"},
		{"診断なし", `exit 5`, false, "exit status 5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := startHelper(t, tc.script)
			if tc.ready {
				if u := nextUpdate(t, s, true); u != (Update{Ready: true}) {
					t.Fatalf("準備完了: %+v", u)
				}
			}
			u := nextUpdate(t, s, true)
			if u.Ready || u.Err == nil || u.Err.Error() != tc.want {
				t.Fatalf("診断: %+v", u)
			}
			nextUpdate(t, s, false)
		})
	}
}

func TestCancelDiscardsTranscriptAndWaitsForHelper(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pid")
	t.Setenv("HELPER_PID", path)
	s := startHelper(t, `echo "$$" > "$HELPER_PID"
printf 'ready\n途中の認識結果\n'
IFS= read -r command`)
	if u := nextUpdate(t, s, true); !u.Ready {
		t.Fatalf("準備完了: %+v", u)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		t.Fatalf("ヘルパーの PID: %s", data)
	}
	s.Cancel()
	nextUpdate(t, s, false)
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("キャンセル後のプロセス: %v", err)
	}
}

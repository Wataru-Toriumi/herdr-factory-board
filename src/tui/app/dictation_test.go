package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func newDictationUI(t *testing.T, script string) *boardUI {
	t.Helper()
	u := newBoardUI(store.Store{Dir: t.TempDir()}, "")
	u.voiceHelper = filepath.Join(t.TempDir(), "dictation")
	if err := os.WriteFile(u.voiceHelper, []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if u.voice != nil {
			u.voice.session.Cancel()
		}
	})
	return u
}

func TestDictationForms(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action string
		script string
		want   string
	}{
		{"新規タスク", "stop", "printf 'ready\\n'; read -r cmd && [ \"$cmd\" = stop ] && printf '日本語'", "前日本語後"},
		{"チケットの会話", "stop", "printf 'ready\\n'; read -r cmd && [ \"$cmd\" = stop ] && printf '日本語'", "前日本語後"},
		{"予定の編集", "stop", "printf 'ready\\n'; read -r cmd && [ \"$cmd\" = stop ] && printf '日本語'", "前日本語後"},
		{"取消", "cancel", "printf 'ready\\n'; read -r cmd", "前文後"},
		{"許可エラー", "error", "echo 'マイクの許可が必要です' >&2; exit 1", "前文後"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := newDictationUI(t, tc.script)
			var field *tview.TextArea
			page := "task-form"
			switch tc.name {
			case "チケットの会話":
				u.openCardDetail(board.Card{ID: 1, Status: board.Todo})
				u.openChat()
				field = u.chatForm.Message.SetText("前文後", true)
				page = "chat"
			case "予定の編集":
				u.openScheduleForm(schedule.Rule{ID: 1, Dir: "/tmp", Prompt: "前文後", Time: "08:00"}, schedule.Daily)
				field = u.scheduleForm.Prompt
				page = "schedule-form"
			default:
				u.newTaskForm()
				field = u.taskForm.Prompt.SetText("前文後", true)
			}
			field.Select(len("前"), len("前文"))
			press := func(k tcell.Key) { u.key(tcell.NewEventKey(k, 0, 0)) }
			press(tcell.KeyCtrlR)
			if u.activePage() != "dictation" {
				t.Fatalf("録音画面を開けません: %s", u.notice.GetText(false))
			}
			waitFor := func(done func() bool) {
				t.Helper()
				until := time.Now().Add(3 * time.Second)
				for !done() {
					u.applyRefresh(boardSnapshot{readAt: time.Now()}, sessionSnapshot{})
					if time.Now().After(until) {
						t.Fatal("音声入力の応答がありません")
					}
					time.Sleep(time.Millisecond)
				}
			}
			if tc.action != "error" {
				waitFor(func() bool { return u.voice != nil && u.voice.ready })
				if tc.action == "cancel" {
					press(tcell.KeyEscape)
				} else {
					press(tcell.KeyCtrlR)
				}
			}
			waitFor(func() bool { return u.voice == nil })
			if u.activePage() != page || field.GetText() != tc.want || u.app.GetFocus() != field {
				t.Fatalf("復帰先=%s, 本文=%q", u.activePage(), field.GetText())
			}
			if tc.action == "error" && !strings.Contains(u.notice.GetText(false), "マイクの許可") {
				t.Fatal("許可エラーが表示されません")
			}
		})
	}
}

func TestChatReplyDuringDictation(t *testing.T) {
	for _, tc := range []struct {
		name, text, want string
		err              error
	}{
		{"確定", "続き", "下書き続き", nil},
		{"取消", "", "下書き", nil},
		{"エラー", "", "下書き", errors.New("認識エラー")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := newDictationUI(t, "read -r cmd")
			c := board.Card{ID: 1, Status: board.AwaitingDesignReview, Phase: board.DesignPhase, Design: "設計案",
				Chat: []board.ChatTurn{{Question: "質問"}}}
			update := func(card board.Card) {
				u.applyRefresh(boardSnapshot{readAt: time.Now(), state: board.State{Cards: []board.Card{card}}}, sessionSnapshot{})
			}
			update(c)
			u.openCardDetail(c)
			u.openChat()
			field := u.chatForm.Message.SetText("下書き", true)
			u.key(tcell.NewEventKey(tcell.KeyCtrlR, 0, 0))
			if u.activePage() != "dictation" {
				t.Fatal("音声入力を開始できません")
			}
			// 録音中の1回だけカードが更新され、ダイアログを閉じた後は差分がない。
			c.Chat = []board.ChatTurn{{Question: "質問", Reply: "届いた回答"}}
			update(c)
			u.finishVoiceInput(tc.text, tc.err)
			if u.activePage() != "chat" || !strings.Contains(u.detail.GetText(false), "届いた回答") || u.chatForm.Form.GetButtonIndex("会話で設計を更新") < 0 {
				t.Fatal("復帰時に回答と設計更新ボタンが表示されません")
			}
			update(c)
			if u.app.GetFocus() != field || field.GetText() != tc.want || !strings.Contains(u.hint.GetText(false), "送信") {
				t.Fatalf("復帰後の入力欄 = %q, 操作案内 = %q", field.GetText(), u.hint.GetText(false))
			}
			if tc.err != nil && u.notice.GetText(false) != tc.err.Error() {
				t.Fatal("エラー通知が消えました")
			}
		})
	}
}

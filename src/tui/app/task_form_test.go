package app

import (
	"strings"
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/store"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/terminal"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func taskPromptField(u *boardUI) *tview.TextArea {
	return u.taskForm.GetFormItemByLabel("作業内容").(*tview.TextArea)
}

func TestNewTaskFormPreservesDraftWhileChoosingProject(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	t.Setenv("HOME", s.Dir)
	u := newBoardUI(s, "true")
	press := func(key tcell.Key) { u.key(tcell.NewEventKey(key, 0, 0)) }
	open := func() { u.key(tcell.NewEventKey(tcell.KeyRune, 'n', 0)) }
	open()
	draft := "調査する\n\n  手順を記録"
	taskPromptField(u).SetText(draft, true)
	press(tcell.KeyCtrlG)
	press(tcell.KeyCtrlP)
	press(tcell.KeyEscape)
	if u.activePage() != "task-form" || taskPromptField(u).GetText() != draft {
		t.Fatal("作業先の選択を取り消すと下書きが失われます")
	}
	press(tcell.KeyCtrlS)
	page, picker := u.pages.GetFrontPage()
	if page != "directory" {
		t.Fatal("作業先を選択できません")
	}
	picker.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, 0), func(p tview.Primitive) { u.app.SetFocus(p) })
	if u.activePage() != "task-form" || u.taskForm.Project != s.Dir || taskPromptField(u).GetText() != draft {
		t.Fatal("作業先の登録後にフォームへ戻れません")
	}
	taskPromptField(u).SetText(" \n　", true)
	press(tcell.KeyCtrlS)
	if u.activePage() != "task-form" || !strings.Contains(u.notice.GetText(false), "作業内容を入力") {
		t.Fatal("空白だけの作業内容が受理されました")
	}
	taskPromptField(u).SetText(draft, true)
	press(tcell.KeyCtrlS)
	if u.activePage() != "tasks" {
		t.Fatal("保存後にタスク一覧に戻れません")
	}
	open()
	if u.taskForm.Project != s.Dir || taskPromptField(u).GetText() != "" {
		t.Fatal("次の登録で作業先または本文の初期値が不正です")
	}
	taskPromptField(u).SetText("取り消す本文", true)
	press(tcell.KeyEscape)
	b, err := s.Read()
	if err != nil || len(b.Cards) != 1 {
		t.Fatalf("登録後のカード: %+v, %v", b.Cards, err)
	}
	c := b.Cards[0]
	if c.Prompt != draft || c.Agent != board.Claude || c.Dir != s.Dir || c.Status != board.Todo {
		t.Fatalf("新規タスクの設定が失われました: %+v", c)
	}
}

func TestTaskFormKeyboardAndPaste(t *testing.T) {
	s := store.Store{Dir: t.TempDir()}
	u := newBoardUI(s, "true")
	u.workDir = s.Dir
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := terminal.SetScreen(u.app, screen); err != nil {
		t.Fatal(err)
	}
	key := func(k tcell.Key) { screen.PostEventWait(tcell.NewEventKey(k, 0, 0)) }
	typeText := func(text string) {
		for _, r := range text {
			screen.PostEventWait(tcell.NewEventKey(tcell.KeyRune, r, 0))
		}
	}
	go func() {
		typeText("n調査")
		key(tcell.KeyEnter)
		screen.PostEventWait(tcell.NewEventPaste(true))
		typeText("手順")
		key(tcell.KeyCtrlJ)
		typeText("  詳細")
		screen.PostEventWait(tcell.NewEventPaste(false))
		key(tcell.KeyTab)
		key(tcell.KeyEnter)
		key(tcell.KeyDown)
		key(tcell.KeyEnter)
		key(tcell.KeyTab) // 保存後の動作
		key(tcell.KeyTab) // 確定ボタン
		key(tcell.KeyEnter)
		key(tcell.KeyCtrlC)
	}()
	if err := u.app.Run(); err != nil {
		t.Fatal(err)
	}
	b, err := s.Read()
	if err != nil || len(b.Cards) != 1 || b.Cards[0].Prompt != "調査\n手順\n  詳細" || b.Cards[0].Agent != board.Claude {
		t.Fatalf("キー入力から保存したタスク: %+v, %v", b.Cards, err)
	}
}

func TestTaskFormStartModes(t *testing.T) {
	for _, tc := range []struct {
		name, button, bin, status, phase string
		option, attempt                  int
		shortcut                         bool
	}{
		{"設計開始", "保存して設計開始", "true", board.Starting, board.DesignPhase, 1, 1, false},
		{"直接実行", "保存して直接実行", "true", board.Starting, "", 2, 1, false},
		{"設計を選択中に未着手で保存", "保存して設計開始", "false", board.Todo, "", 1, 0, true},
		{"設計の起動失敗", "保存して設計開始", "false", board.Failed, board.DesignPhase, 1, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := store.Store{Dir: t.TempDir()}
			u := newBoardUI(s, tc.bin)
			u.workDir = s.Dir
			u.newTaskForm()
			mode := u.taskForm.GetFormItemByLabel("保存後の動作").(*tview.DropDown)
			mode.SetCurrentOption(tc.option)
			u.key(tcell.NewEventKey(tcell.KeyCtrlG, 0, 0))
			button := u.taskForm.GetButton(0)
			if button.GetLabel() != tc.button {
				t.Fatalf("確定ボタン = %q", button.GetLabel())
			}
			confirm := func() { button.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, 0), nil) }
			confirm()
			if u.activePage() != "task-form" {
				t.Fatal("本文未入力でフォームが閉じました")
			}
			taskPromptField(u).SetText("作業する", true)
			if tc.shortcut {
				u.key(tcell.NewEventKey(tcell.KeyCtrlS, 0, 0))
			} else {
				confirm()
			}
			b, err := s.Read()
			if err != nil || len(b.Cards) != 1 || u.activePage() != "tasks" {
				t.Fatalf("保存後のカード = %+v, %v", b.Cards, err)
			}
			c := b.Cards[0]
			if c.ID != 1 || c.Phase != tc.phase || c.Status != tc.status || c.Attempt != tc.attempt || c.Agent != board.Claude || c.Dir != s.Dir || c.Prompt != "作業する" {
				t.Fatalf("作成したカード = %+v", c)
			}
			if tc.status == board.Failed {
				if !strings.Contains(u.notice.GetText(false), "start 1") {
					t.Fatal("再試行の案内がありません")
				}
				u.herdr = "true"
				u.execute("start 1")
				b, err = s.Read()
				if err != nil || len(b.Cards) != 1 || b.Cards[0].Attempt != 2 || b.Cards[0].Phase != tc.phase || b.Cards[0].Status != board.Starting {
					t.Fatalf("再試行後 = %+v, %v", b.Cards, err)
				}
			}
		})
	}
}

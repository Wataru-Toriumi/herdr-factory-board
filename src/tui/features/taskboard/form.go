package taskboard

import (
	"slices"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const FormHint = "Enter 改行  Tab 項目移動  Ctrl+S 未着手で保存  Esc 取消  Ctrl+G 担当切替"

type Form struct {
	*tview.Form
	Prompt                    *tview.TextArea
	Project                   string
	agentSelected             bool
	agent, mode               *tview.DropDown
	save, pickProject, cancel func()
}

func NewForm(project string, submit func(prompt, agent string, mode board.TaskStartMode), pickProject, cancel func()) *Form {
	prompt := tview.NewTextArea().SetLabel("作業内容").SetSize(6, 0)
	agent := tview.NewDropDown().SetLabel("担当")
	agents := board.Agents()
	for _, id := range agents {
		agent.AddOption(board.AgentLabel(id), nil)
	}
	agent.SetCurrentOption(0)
	f := &Form{Form: tview.NewForm(), Prompt: prompt, Project: project, agent: agent, pickProject: pickProject, cancel: cancel}
	agent.SetSelectedFunc(func(string, int) { f.agentSelected = true })
	save := func(mode board.TaskStartMode) {
		index, _ := agent.GetCurrentOption()
		submit(strings.TrimSpace(prompt.GetText()), agents[index], mode)
	}
	f.save = func() { save(board.SaveOnly) }
	f.mode = tview.NewDropDown().SetLabel("保存後の動作")
	selected := board.SaveOnly
	f.AddFormItem(prompt).AddFormItem(agent).AddFormItem(f.mode).
		AddButton("未着手で保存", func() { save(selected) }).AddButton("作業先を選択", pickProject).AddButton("取消", cancel)
	for _, option := range []struct {
		label string
		mode  board.TaskStartMode
	}{
		{"未着手で保存", board.SaveOnly},
		{"保存して設計開始", board.StartWithDesign},
		{"保存して直接実行", board.StartDirectly},
	} {
		label, mode := option.label, option.mode
		f.mode.AddOption(label, func() {
			selected = mode
			f.GetButton(0).SetLabel(label)
		})
	}
	f.mode.SetCurrentOption(0)
	f.SetBorder(true).SetTitle(" 新規タスク ")
	return f
}

func NewEditForm(card board.Card, submit func(string), cancel func()) *Form {
	f := &Form{Form: tview.NewForm(), Project: card.Dir, cancel: cancel}
	f.Prompt = tview.NewTextArea().SetLabel("作業内容").SetSize(6, 0).SetText(card.Prompt, true)
	f.save = func() { submit(f.Prompt.GetText()) }
	f.AddFormItem(f.Prompt).AddButton("保存", f.save).AddButton("取消", cancel)
	f.SetBorder(true).SetTitle(" タスクの本文を編集 ")
	return f
}

func (f *Form) Editing() bool { return f.agent == nil }

func (f *Form) Hint() string {
	if f.Editing() {
		return "Enter 改行  Tab 項目移動  Ctrl+S 保存  Esc 取消"
	}
	return FormHint
}

func (f *Form) SelectAgent(agent string) {
	f.agent.SetCurrentOption(max(0, slices.Index(board.Agents(), agent)))
}

// ApplyDefaultAgent は担当を手動で選ぶまで、作業先の変更に追従する。
func (f *Form) ApplyDefaultAgent(agent string) {
	if f.agentSelected {
		return
	}
	f.SelectAgent(agent)
	f.agentSelected = false
}

func (f *Form) Context() string {
	if f.Editing() {
		return "作業先: " + f.Project
	}
	dir := f.Project
	if dir == "" {
		dir = "未選択"
	}
	return "作業先（Ctrl+P で選択）: " + dir
}

func (f *Form) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyCtrlS {
		f.save()
		return nil
	}
	if !f.Editing() && (f.agent.IsOpen() || f.mode.IsOpen()) {
		return event
	}
	switch event.Key() {
	case tcell.KeyEscape:
		f.cancel()
	case tcell.KeyCtrlP:
		if !f.Editing() {
			f.pickProject()
		}
	case tcell.KeyCtrlG:
		if f.Editing() {
			return nil
		}
		index, _ := f.agent.GetCurrentOption()
		f.agent.SetCurrentOption((index + 1) % f.agent.GetOptionCount())
	default:
		return event
	}
	return nil
}

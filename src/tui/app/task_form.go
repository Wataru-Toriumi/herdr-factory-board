package app

import (
	"fmt"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/worker"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/features/taskboard"
)

func (u *boardUI) newTaskForm() {
	dir := u.workDir
	if dir == "" && len(u.projects) == 1 {
		dir = u.projects[0]
	}
	u.openTaskForm(dir, "", "")
}

func (u *boardUI) openTaskForm(dir, agent, prompt string) {
	u.taskForm = taskboard.NewForm(dir, u.saveTaskForm, u.pickTaskProject, func() {
		u.notice.SetText("")
		u.closeTaskForm()
	})
	if prompt != "" || agent != "" {
		u.taskForm.SelectAgent(agent)
	} else {
		u.taskForm.ApplyDefaultAgent(u.board.state.AgentForNewItem(dir, ""))
	}
	u.taskForm.Prompt.SetText(prompt, true)
	u.showTaskForm()
}

func (u *boardUI) editTask(seen board.Card) {
	u.taskForm = taskboard.NewEditForm(seen, func(prompt string) {
		if err := u.store.ChangeCardPrompt(seen, prompt); err != nil {
			u.notice.SetText(err.Error())
			return
		}
		u.closeTaskForm()
	}, u.closeTaskForm)
	u.showTaskForm()
}

func (u *boardUI) showTaskForm() {
	u.addVoiceButton(u.taskForm.Form, u.taskForm.Prompt)
	u.pages.AddAndSwitchToPage("task-form", u.taskForm, true)
	u.notice.SetText("")
	u.focusTaskForm()
}

func (u *boardUI) focusTaskForm() {
	u.hint.SetText(u.voiceHint(u.taskForm.Hint()))
	u.showWorkDir()
	u.app.EnablePaste(true).SetFocus(u.taskForm)
}

func (u *boardUI) pickTaskProject() {
	u.pickProject(u.taskForm.Project, false, func(dir string) {
		u.taskForm.Project = dir
		u.refresh()
		u.taskForm.ApplyDefaultAgent(u.board.state.AgentForNewItem(dir, ""))
	})
}

func (u *boardUI) saveTaskForm(prompt, agent string, mode board.TaskStartMode) {
	dir := u.taskForm.Project
	if dir == "" {
		u.pickTaskProject()
		return
	}
	u.notice.SetText("")
	id, err := worker.CreateTask(u.store, u.herdr, dir, prompt, agent, mode)
	if id != 0 {
		u.closeTaskForm()
		u.refresh()
		u.notice.SetText(fmt.Sprintf("カード #%d を追加しました。作業先: %s", id, dir))
	}
	if err != nil {
		u.notice.SetText(err.Error())
	}
}

func (u *boardUI) closeTaskForm() {
	u.pages.RemovePage("task-form")
	editing := u.taskForm.Editing()
	u.taskForm = nil
	u.app.EnablePaste(false)
	if editing {
		u.pages.SwitchToPage("detail")
		u.app.SetFocus(u.detail)
		u.detail.Render()
		u.finishDetailAction(nil)
		return
	}
	u.switchView()
}

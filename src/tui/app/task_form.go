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
	u.taskForm = taskboard.NewForm(dir, u.saveTaskForm, u.pickTaskProject, func() {
		u.notice.SetText("")
		u.closeTaskForm()
	})
	u.taskForm.SelectAgent(u.board.state.EffectiveDefaultAgent())
	u.addVoiceButton(u.taskForm.Form, u.taskForm.Prompt)
	u.pages.AddAndSwitchToPage("task-form", u.taskForm, true)
	u.notice.SetText("")
	u.focusTaskForm()
}

func (u *boardUI) focusTaskForm() {
	u.hint.SetText(u.voiceHint(taskboard.FormHint))
	u.showWorkDir()
	u.app.EnablePaste(true).SetFocus(u.taskForm)
}

func (u *boardUI) pickTaskProject() {
	u.pickProject(u.taskForm.Project, false, func(dir string) {
		u.taskForm.Project = dir
		u.refresh()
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
	u.taskForm = nil
	u.app.EnablePaste(false)
	u.switchView()
}

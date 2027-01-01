package app

import "github.com/gdamore/tcell/v2"

func (u *boardUI) key(event *tcell.EventKey) *tcell.EventKey {
	if u.updatingWorktree {
		return nil
	}
	key := event.Key()
	switch u.activePage() {
	case "task-search":
		return u.search.HandleKey(event)
	case "worktrees", "worktree-confirm":
		return event
	case "tasks":
		if key == tcell.KeyRune && event.Rune() == 'V' {
			u.tasks.SetListView(!u.tasks.ListView())
			if err := u.store.SaveTaskListView(u.tasks.ListView()); err != nil {
				u.notice.SetText("タスクの表示設定を保存できません: " + err.Error())
			}
			return nil
		}
		if key == tcell.KeyRune && event.Rune() == 'W' {
			u.notice.SetText("")
			u.openWorktrees()
			return nil
		}
		if key == tcell.KeyRune && event.Rune() == 'G' {
			u.pickProject(u.workDir, false, u.pickDefaultAgent)
			return nil
		}
		if key == tcell.KeyRune && event.Rune() == '/' {
			u.openTaskSearch()
			return nil
		}
		if key == tcell.KeyRune && event.Rune() == 'w' {
			u.openPendingReviews()
			return nil
		}
	case "pending-reviews":
		switch key {
		case tcell.KeyEnter:
			u.openSelectedReview()
		case tcell.KeyEscape:
			u.notice.SetText("")
			u.switchView()
		default:
			return event
		}
		return nil
	case "reviews":
		if key, handled := u.reviews.Capture(event); handled {
			return key
		}
	case "default-agent", "run-now", "schedule-conflict":
		return event
	case "directory":
		if key == tcell.KeyEscape {
			u.closeDirectory()
			u.refresh()
			return nil
		}
		return event
	case "dictation":
		switch key {
		case tcell.KeyEscape:
			u.finishVoiceInput("", nil)
		case tcell.KeyCtrlR:
			u.stopVoiceInput()
		default:
			return event
		}
		return nil
	case "task-form":
		if key == tcell.KeyCtrlR && u.voiceHelper != "" {
			u.openVoiceInput(u.taskForm.Form, u.taskForm.Prompt)
			return nil
		}
		return u.taskForm.HandleKey(event)
	case "schedule-form":
		if key == tcell.KeyCtrlR && u.voiceHelper != "" {
			u.openVoiceInput(u.scheduleForm.Form, u.scheduleForm.Prompt)
			return nil
		}
		return u.scheduleForm.HandleKey(event)
	case "chat":
		return u.chatKey(event)
	case "input":
		return u.inputKey(event)
	case "detail":
		if key == tcell.KeyRune && u.detail.HandleKey(event.Rune(), u.runDetailAction) {
			return nil
		}
		if key == tcell.KeyEscape {
			u.switchView()
			return nil
		}
		return event
	}
	if u.tab == automationTab && key == tcell.KeyRune && event.Rune() == 'h' {
		u.showHistory = !u.showHistory
		u.notice.SetText("")
		u.switchView()
		return nil
	}
	if handle := u.currentView().handleKey; handle != nil && handle(event) {
		return nil
	}
	switch key {
	case tcell.KeyCtrlG:
		u.pickDefaultAgent("")
	case tcell.KeyTab, tcell.KeyBacktab:
		step := 1
		if key == tcell.KeyBacktab {
			step = -1
		}
		u.tab = (u.tab + step + len(u.tabs)) % len(u.tabs)
		u.notice.SetText("")
		u.switchView()
	case tcell.KeyLeft, tcell.KeyRight:
		// レーンを持たない一覧でも左右キーはここで消費する。
		return nil
	case tcell.KeyRune:
		if event.Rune() == 'n' && u.tab != automationTab {
			u.newTaskForm()
			return nil
		}
		switch event.Rune() {
		case 'p':
			u.pickProject(u.workDir, true, func(dir string) {
				u.workDir = dir
				u.refresh()
			})
		case 'q', 'Q':
			u.app.Stop()
		case ':':
			u.editCommand("")
		case '?':
			u.help()
		default:
			u.editCommand(string(event.Rune()))
		}
	default:
		return event
	}
	return nil
}

package app

import (
	"slices"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/rivo/tview"
)

func (u *boardUI) pickDefaultAgent(dir string) {
	agents := board.Agents()
	labels := make([]string, len(agents))
	for i, agent := range agents {
		labels[i] = board.AgentLabel(agent)
	}
	title := "このワークスペースで新しいタスク・予定に使う既定の担当"
	current := u.board.state.EffectiveDefaultAgent()
	if dir != "" {
		title = "この作業先で新しいタスク・予定に使う担当\n" + tview.Escape(dir)
		labels = append(labels, "既定に戻す")
		agents = append(agents, "")
		current = u.board.state.ProjectAgents[dir]
	}
	dialog := tview.NewModal().
		SetText(title).
		AddButtons(labels).
		SetFocus(max(0, slices.Index(agents, current)))
	dialog.SetDoneFunc(func(index int, _ string) {
		u.pages.RemovePage("default-agent")
		u.switchView()
		if index < 0 {
			return
		}
		u.saveDefaultAgent(dir, agents[index])
	})
	u.pages.AddPage("default-agent", dialog, true, true)
	u.notice.SetText("")
	u.hint.SetText("←→ 担当を選択   Enter 保存   Esc 取消")
	u.app.SetFocus(dialog)
}

func (u *boardUI) saveDefaultAgent(dir, agent string) {
	err := u.store.Edit(func(b *board.State) error {
		switch {
		case dir == "":
			b.DefaultAgent = agent
		case agent == "":
			delete(b.ProjectAgents, dir)
		default:
			if b.ProjectAgents == nil {
				b.ProjectAgents = make(map[string]string)
			}
			b.ProjectAgents[dir] = agent
		}
		return nil
	})
	if err != nil {
		u.notice.SetText(err.Error())
		return
	}
	u.refresh()
	if agent == "" {
		u.notice.SetText("作業先の設定を解除しました。ワークスペースの既定の担当を使います")
		return
	}
	u.notice.SetText("既定の担当を " + board.AgentLabel(agent) + " に設定しました")
}

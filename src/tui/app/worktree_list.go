package app

import (
	"fmt"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/worker"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/worktree"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type worktreeRow struct {
	card                  board.Card
	state, action, detail string
}

func inspectWorktree(c board.Card) worktreeRow {
	row := worktreeRow{card: c}
	status, err := worktree.Inspect(c)
	switch {
	case err != nil:
		row.state, row.detail = "要確認", err.Error()
	case status.Missing:
		row.state = "削除済み"
		if c.Status != board.Running && c.Status != board.Starting {
			row.action = "復元"
		}
	case status.Changes != "":
		row.state, row.detail = "変更あり", status.Changes
	default:
		row.state = "変更なし"
		if c.Status == board.Done || c.Status == board.Canceled {
			row.action = "削除"
		}
	}
	return row
}

const worktreeHint = "↑↓ 選択  Enter 状態を確認・削除・復元  r 再読込  Esc 戻る"

func (u *boardUI) openWorktrees() {
	if !u.refresh() {
		return
	}
	var cards []board.Card
	for _, c := range u.board.state.Cards {
		if c.IsManual() && c.Worktree != nil {
			cards = append(cards, c)
		}
	}
	list := tview.NewList().SetWrapAround(false)
	list.SetBorder(true).SetTitle(" 専用 Worktree ・ 全プロジェクト ")
	if len(cards) > 0 {
		list.SetTitle(" 専用 Worktree ・ Git の状態を確認中… ")
	}
	u.pages.AddAndSwitchToPage("worktrees", list, true)
	u.app.SetFocus(list)
	u.hint.SetText(worktreeHint)
	u.showWorkDir()
	if len(cards) == 0 {
		u.notice.SetText("専用 Worktree を持つカードはありません")
	}
	var rows []worktreeRow
	list.SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		switch {
		case e.Key() == tcell.KeyEscape:
			u.pages.RemovePage("worktrees")
			u.notice.SetText("")
			u.switchView()
		case e.Key() == tcell.KeyRune && e.Rune() == 'r':
			u.notice.SetText("")
			u.openWorktrees()
		case e.Key() == tcell.KeyEnter:
			i := list.GetCurrentItem()
			if i >= 0 && i < len(rows) {
				u.confirmWorktree(list, rows[i])
			}
		default:
			return e
		}
		return nil
	})
	// Git の応答中も一覧を閉じられるようにし、確認が済んだ行から表示する。
	go func() {
		for i := len(cards) - 1; i >= 0; i-- {
			row := inspectWorktree(cards[i])
			closed := false
			u.app.QueueUpdateDraw(func() {
				if u.pages.GetPage("worktrees") != list {
					closed = true
					return
				}
				rows = append(rows, row)
				if len(rows) == len(cards) {
					list.SetTitle(" 専用 Worktree ・ 全プロジェクト ")
				}
				c := row.card
				label := fmt.Sprintf("#%d  %s  %s  %s", c.ID, c.Status, row.state, strings.Join(strings.Fields(c.Prompt), " "))
				list.AddItem(tview.Escape(label), tview.Escape(c.Worktree.Branch+"  "+c.Worktree.Root), 0, nil)
			})
			if closed {
				return
			}
		}
	}()
}

func (u *boardUI) confirmWorktree(list *tview.List, row worktreeRow) {
	c := row.card
	text := fmt.Sprintf("#%d  %s\n%s\n%s\n%s", c.ID, row.state, c.Dir, c.Worktree.Branch, c.Worktree.Root)
	buttons := []string{"戻る"}
	if row.action != "" {
		buttons = append(buttons, row.action)
		if row.action == "削除" {
			text += "\nブランチを残し、この Worktree を削除しますか？"
		} else {
			text += "\n元のブランチから同じ場所に復元しますか？"
		}
	} else if row.detail != "" {
		lines := strings.Split(row.detail, "\n")
		text += "\n" + strings.Join(lines[:min(5, len(lines))], "\n")
		if len(lines) > 5 {
			text += fmt.Sprintf("\nほか%d行", len(lines)-5)
		}
	} else {
		text += "\n削除できるのは完了・キャンセル済みのカードです。"
	}
	dialog := tview.NewModal().SetText(tview.Escape(text)).AddButtons(buttons)
	dialog.SetDoneFunc(func(index int, _ string) {
		u.pages.RemovePage("worktree-confirm")
		u.app.SetFocus(list)
		u.hint.SetText(worktreeHint)
		if index != 1 {
			return
		}
		u.notice.SetText("Worktree を" + row.action + "しています…")
		u.updatingWorktree = true
		go func() {
			err := worker.ManageWorktree(u.store, c, row.action == "復元")
			u.app.QueueUpdateDraw(func() {
				u.updatingWorktree = false
				if err != nil {
					u.notice.SetText(err.Error())
				} else {
					u.notice.SetText(fmt.Sprintf("#%d の Worktree を%sしました", c.ID, row.action))
				}
				u.openWorktrees()
			})
		}()
	})
	u.hint.SetText("←→ 選択  Enter 決定  Esc 戻る")
	u.pages.AddPage("worktree-confirm", dialog, true, true)
	u.app.SetFocus(dialog)
}

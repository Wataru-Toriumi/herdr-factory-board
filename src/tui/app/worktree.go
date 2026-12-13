package app

import (
	"fmt"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/worker"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/worktree"
)

func (u *boardUI) createWorktree(c board.Card) {
	base, err := worktree.Head(c.Dir)
	if err != nil {
		u.notice.SetText(err.Error())
		return
	}
	u.notice.SetText("Enter で専用の Worktree を作成します。未コミットの変更は含みません。Esc で取消")
	u.openInput(fmt.Sprintf("作成元 %.12s / 新規ブランチ > ", base), fmt.Sprintf("factoryboard/card-%d", c.ID), func(value string) {
		u.closeDetailInput()
		u.notice.SetText("専用の Worktree を作成しています…")
		u.hint.SetText("作成が完了するまでお待ちください")
		u.creatingWorktree = true
		go func() {
			err := worker.CreateWorktree(u.store, c, strings.TrimSpace(value), base)
			u.app.QueueUpdateDraw(func() {
				u.creatingWorktree = false
				u.detail.Render()
				u.finishDetailAction(err)
			})
		}()
	}, u.closeDetailInput)
}

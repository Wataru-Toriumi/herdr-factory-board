package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/command"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/application/worker"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/herdr"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/features/agentlist"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/features/detail"
)

func (u *boardUI) executeCard(action string, card board.Card) {
	if action != "start" {
		u.execute(fmt.Sprintf("%s %d", action, card.ID))
		return
	}
	u.notice.SetText("")
	err := worker.StartSelected(u.store, u.herdr, card)
	if u.refresh() && errors.Is(err, worker.ErrTaskChanged) {
		// 作業先が変わり、絞り込み中の一覧から消えた場合も最新の内容を表示する。
		if current, findErr := u.board.state.FindCard(card.ID); findErr == nil {
			u.openCardDetail(*current)
		}
	}
	if err != nil {
		u.notice.SetText(err.Error())
	}
}

func (u *boardUI) execute(line string) {
	cmd := command.Parse(line)
	u.notice.SetText("")
	run := func(dir string) { u.runCommand(cmd, dir) }
	switch cmd.Name {
	case "archive":
		if cmd.Arg != "" {
			u.notice.SetText("archive は引数なしで実行してください")
			return
		}
		const progress = "定期実行の履歴を退避中…"
		u.notice.SetText(progress)
		go func() {
			count, err := u.store.ArchiveRuns()
			u.app.QueueUpdateDraw(func() {
				if err != nil {
					u.notice.SetText(err.Error())
					return
				}
				u.refresh()
				if u.notice.GetText(false) == progress {
					u.notice.SetText(fmt.Sprintf("定期実行の履歴を%d件退避しました", count))
				}
			})
		}()
		return
	case "history":
		u.openArchive(cmd.Arg)
		return
	case "add":
		if cmd.Arg != "" {
			u.pickProject(u.workDir, false, run)
			return
		}
	case schedule.Daily, schedule.Every:
		u.selectScheduleProject(run)
		return
	}
	run(u.workDir)
}

func (u *boardUI) runCommand(cmd command.Command, dir string) error {
	c, err := cmd.Run(u.store, u.herdr, dir)
	if err == nil && cmd.Name == "dir" {
		u.workDir = filepath.Clean(cmd.Arg)
	}
	u.refresh()
	if err != nil {
		u.notice.SetText(err.Error())
	} else if cmd.Name == "add" && u.workDir != "" && dir != u.workDir {
		u.notice.SetText("チケットを追加しました。作業先: " + dir)
	} else if c != nil {
		if _, err := u.board.state.FindCard(c.ID); err != nil {
			u.openDetail(fmt.Sprintf("退避済み・定期 #%d", c.SourceScheduleID()), detail.CardText(*c), 0, nil)
		} else {
			u.openCardDetail(*c)
		}
	}
	return err
}

func (u *boardUI) focusAgent(row agentlist.Row) {
	u.notice.SetText("")
	var err error
	if row.CardID != 0 {
		err = worker.Focus(u.store, u.herdr, row.CardID)
	} else {
		err = herdr.FocusAgent(u.herdr, row.Pane)
	}
	if err != nil {
		u.notice.SetText(err.Error())
	}
}

func (u *boardUI) openArchive(arg string) {
	id, err := strconv.Atoi(arg)
	if err != nil || id < 1 {
		u.notice.SetText("history に予定番号を指定してください")
		return
	}
	runs, err := u.store.ArchivedRuns(id)
	if err != nil {
		u.notice.SetText(err.Error())
		return
	}
	if len(runs) == 0 {
		u.notice.SetText("この予定の退避済み履歴はありません")
		return
	}
	var text strings.Builder
	text.WriteString("結果を読むには一覧に戻り、result カード番号 を実行してください。\n")
	for _, c := range runs {
		fmt.Fprintf(&text, "\n#%d  %s  %s", c.ID, c.Status, c.Source)
	}
	u.openDetail(fmt.Sprintf("退避済み・定期 #%d", id), text.String(), 0, nil)
}

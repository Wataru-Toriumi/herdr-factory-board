package app

import "github.com/Wataru-Toriumi/herdr-factory-board/src/tui/features/taskboard"

func (u *boardUI) openTaskSearch() {
	u.notice.SetText("")
	closeSearch := func() {
		u.pages.RemovePage("task-search")
		u.search = nil
		u.app.EnablePaste(false)
		u.switchView()
	}
	u.search = taskboard.NewSearch(func(id int) {
		if !u.refresh() {
			return
		}
		row, ok := u.search.Results.Selected()
		if !ok || row.Card.ID != id {
			u.notice.SetText("検索結果が変わりました。選び直してください")
			return
		}
		closeSearch()
		u.openCardDetail(row.Card)
	}, closeSearch)
	render := func(string) { u.search.Render(u.board.state.Cards, u.projects, u.workDir) }
	u.search.Input.SetChangedFunc(render)
	render("")
	u.pages.AddAndSwitchToPage("task-search", u.search, true)
	u.hint.SetText("↑↓ 選択  Enter 詳細  Esc 検索を解除")
	u.app.EnablePaste(true).SetFocus(u.search.Input)
}

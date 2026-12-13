package app

func (u *boardUI) openPendingReviews() {
	u.notice.SetText("")
	if !u.refresh() {
		return
	}
	switch u.renderPendingReviews() {
	case 0:
		u.closeEmptyPendingReviews()
	case 1:
		row, _ := u.pendingReviews.Selected()
		u.openCardDetail(row.Card)
	default:
		u.pendingReviews.SetCurrentItem(0)
		u.pages.SwitchToPage("pending-reviews")
		u.showWorkDir()
		u.hint.SetText("↑↓ 選択  Enter 詳細  Esc 戻る")
		u.app.SetFocus(u.pendingReviews)
	}
}

func (u *boardUI) renderPendingReviews() int {
	u.pendingReviews.Render(u.board.state.Cards, u.projects)
	return u.pendingReviews.GetItemCount()
}

func (u *boardUI) closeEmptyPendingReviews() {
	u.switchView()
	u.notice.SetText("承認待ちのタスクはありません")
}

func (u *boardUI) openSelectedReview() {
	selected, ok := u.pendingReviews.Selected()
	if !ok {
		return
	}
	u.notice.SetText("")
	if !u.refresh() || u.activePage() != "pending-reviews" {
		return
	}
	// 選択したカードが直前に承認された場合、同じ行の別のカードを開かない。
	row, ok := u.pendingReviews.Selected()
	if !ok || row.Card.ID != selected.Card.ID {
		u.notice.SetText("承認待ちのタスクが更新されました。選び直してください")
		return
	}
	u.openCardDetail(row.Card)
}

package review

import (
	"slices"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/tui/widgets"
)

func (u *Tab) newRepositoryPicker() *widgets.RowList[string] {
	list := widgets.NewRowList[string]()
	list.ShowSecondaryText(false).SetTitle(" レビュー依頼のリポジトリ ")
	list.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		u.repository = list.Rows()[index]
		u.list.Render(u.prs, u.repository)
		u.closeRepositoryPicker()
	})
	return list
}

func (u *Tab) updateRepositories() {
	// 更新で依頼が0件になっても、選択中のリポジトリは候補に残す。
	names := []string{"", u.repository}
	for _, pr := range u.prs {
		names = append(names, pr.Repository.NameWithOwner)
	}
	slices.Sort(names)
	u.repositories.SetRows(slices.Compact(names), func(a, b string) bool { return a == b }, func(name string) (string, string) {
		if name == "" {
			return "すべてのリポジトリ", ""
		}
		return name, ""
	})
}

func (u *Tab) openRepositoryPicker() {
	u.updateRepositories()
	u.repositories.SetCurrentItem(slices.Index(u.repositories.Rows(), u.repository))
	u.SwitchToPage("repositories")
	u.app.SetFocus(u.repositories)
	u.hint.SetText("↑↓ リポジトリ選択  Enter 決定  Esc 取消")
}

func (u *Tab) closeRepositoryPicker() {
	u.SwitchToPage("reviews")
	u.app.SetFocus(u.list)
	u.hint.SetText(u.listHint)
	u.context.SetText(u.Context())
}

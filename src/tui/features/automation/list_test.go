package automation

import (
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
)

func TestScheduleListRefreshesLookupOutsideVisibleProject(t *testing.T) {
	list := NewList(ListActions{})
	api := schedule.Rule{ID: 1, Dir: "/api", Time: "09:00"}
	web := schedule.Rule{ID: 2, Dir: "/web", Time: "10:00"}
	list.Render([]schedule.Rule{api, web}, web.Dir, false, nil)

	api.Time = "11:00"
	list.Render([]schedule.Rule{api, web}, web.Dir, false, nil)
	if r, ok := list.ByID(api.ID); !ok || r.Time != api.Time {
		t.Fatalf("表示対象外の予定の更新が反映されていません: %+v", r)
	}
	if r, ok := list.Selected(); !ok || r.ID != web.ID || list.GetItemCount() != 1 {
		t.Fatalf("絞り込み後の一覧と選択: %d件, %+v", list.GetItemCount(), r)
	}
}

func TestScheduleSelectionAfterSelectedRuleDisappears(t *testing.T) {
	list := NewList(ListActions{})
	rules := []schedule.Rule{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}}
	list.Render(rules, "", false, nil)
	list.SetCurrentItem(2)

	list.Render([]schedule.Rule{rules[0], rules[1], rules[3]}, "", false, nil)
	if r, ok := list.Selected(); !ok || r.ID != 4 {
		t.Fatalf("選択した予定が消えた後の同じ行: %+v", r)
	}
	list.Render(rules[:2], "", false, nil)
	if r, ok := list.Selected(); !ok || r.ID != 2 {
		t.Fatalf("末尾の予定が消えた後の選択: %+v", r)
	}
	list.Render(nil, "", false, nil)
	if r, ok := list.Selected(); ok {
		t.Fatalf("空の一覧に選択が残っています: %+v", r)
	}
}

func TestNextRunRefreshesWhenWindowClosesWithoutRuleChanges(t *testing.T) {
	l := NewList(ListActions{})
	now := time.Date(2026, 12, 4, 17, 59, 0, 0, time.Local)
	rules := []schedule.Rule{
		{ID: 1, Time: "08:00"},
		{ID: 2, Time: "17:59", Window: schedule.Window{Days: "月火水木金", From: "09:00", Until: "18:00"}},
	}
	model := Build(rules, "", true, nil)
	l.renderAt(model, now)
	l.SetCurrentItem(1)
	if _, label := l.GetItemText(1); !strings.Contains(label, "次回 2026-12-04 17:59") {
		t.Fatalf("終了前の表示 = %s", label)
	}
	l.renderAt(model, now.Add(time.Minute))
	if _, label := l.GetItemText(1); !strings.Contains(label, "次回 2026-12-07 17:59") || l.GetCurrentItem() != 1 {
		t.Fatalf("終了後の表示 = %s, 選択行 = %d", label, l.GetCurrentItem())
	}
}

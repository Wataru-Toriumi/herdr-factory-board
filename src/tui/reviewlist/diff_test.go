package reviewlist

import (
	"testing"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
)

func TestDiffLineAnchors(t *testing.T) {
	diff := "diff --git a/old b/new\n--- a/old\n+++ b/with space\t\n@@ -5,2 +9,2 @@\n--- code\n+++ code\n context\n\\ No newline at end of file\n@@ -30 +40 @@\n-removed\n+added\n" +
		"diff --git a/deleted b/deleted\n--- \"a/\\346\\227\\245\"\n+++ /dev/null\n@@ -1 +0,0 @@\n-last\n" +
		"diff --git a/new b/new\n--- /dev/null\n+++ b/new\n@@ -0,0 +1 @@\n+first\n"
	want := map[int]github.DiffLine{
		4: {Path: "with space", Line: 5, Side: "LEFT"}, 5: {Path: "with space", Line: 9, Side: "RIGHT"},
		6: {Path: "with space", Line: 10, Side: "RIGHT"},
		9: {Path: "with space", Line: 30, Side: "LEFT"}, 10: {Path: "with space", Line: 40, Side: "RIGHT"},
		15: {Path: "日", Line: 1, Side: "LEFT"}, 20: {Path: "new", Line: 1, Side: "RIGHT"},
	}
	view := NewDiffView()
	view.Load(diff)
	for i := 0; i < view.Lines.GetItemCount(); i++ {
		view.Lines.SetCurrentItem(i)
		got, ok := view.Target()
		at, selectable := want[i]
		if got != at || ok != selectable {
			t.Errorf("差分の行 %d: %+v, %t（期待値 %+v）", i, got, ok, at)
		}
	}
}

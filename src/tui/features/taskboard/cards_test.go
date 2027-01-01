package taskboard

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func testScreen(t *testing.T, w, h int) tcell.SimulationScreen {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	s.SetSize(w, h)
	return s
}

func screenText(s tcell.Screen, first, end int) string {
	w, _ := s.Size()
	var buf strings.Builder
	for y := first; y < end; y++ {
		for x := 0; x < w; {
			r, comb, _, width := s.GetContent(x, y)
			buf.WriteRune(r)
			buf.WriteString(string(comb))
			x += max(1, width)
		}
		buf.WriteByte('\n')
	}
	return buf.String()
}

func TestLongCardTitleFitsLane(t *testing.T) {
	for _, width := range []int{39, 40, 80, 119, 140, 160} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			screen := testScreen(t, width, 16)
			v := NewView(Manual, nil, func(tview.Primitive) {})
			v.Resize(width)
			v.SetRect(0, 0, width, 16)
			v.Render([]board.Card{{ID: 123, Status: board.Todo, Prompt: strings.Repeat("あ", width), Dir: "/" + strings.Repeat("長", width)}}, nil, "")
			v.Draw(screen)
			firstWidth := width / v.GetItemCount()
			for _, y := range []int{3, 4} {
				last, _, _, _ := screen.GetContent(firstWidth-3, y)
				gutter, _, _, _ := screen.GetContent(firstWidth-1, y)
				if last != '…' || gutter != ' ' {
					t.Fatalf("行 %d の末尾と余白: %q %q", y, last, gutter)
				}
			}
			if !strings.Contains(screenText(screen, 2, 3), "#123") {
				t.Fatal("番号が読めません")
			}
		})
	}
}

func TestCardHighlightFollowsSelectionAndScroll(t *testing.T) {
	screen := testScreen(t, 40, 12)
	v := NewView(Manual, nil, func(tview.Primitive) {})
	v.Resize(40)
	v.SetRect(0, 0, 40, 12)
	v.Render([]board.Card{
		{ID: 1, Status: board.Todo, Prompt: "検索[red]"},
		{ID: 2, Status: board.Todo, Prompt: "表示を調整"},
		{ID: 3, Status: board.Todo, Prompt: "通知を追加"},
	}, nil, "")
	list := v.List(Todo)
	list.Focus(nil)
	v.Draw(screen)
	check := func(y int, label string, selected bool) {
		t.Helper()
		if !strings.Contains(screenText(screen, y+1, y+2), label) {
			t.Fatal(screenText(screen, 0, 12))
		}
		for line := 0; line < 3; line++ {
			mark, _, _, _ := screen.GetContent(0, y+line)
			r, _, style, _ := screen.GetContent(1, y+line)
			_, bg, attr := style.Decompose()
			if (mark == '▌') != selected || (bg == selectedSurface) != selected {
				t.Fatalf("選択表示: 行 %d、印 %c、背景 %v", y+line, mark, bg)
			}
			if (attr&tcell.AttrBold != 0) != (line == 1) || (line == 0 && r != '#') {
				t.Fatalf("文字または強調: 行 %d、文字 %c、属性 %v", y+line, r, attr)
			}
		}
	}
	check(2, "検索[red]", true)
	check(6, "表示", false)
	list.SetCurrentItem(2)
	v.Draw(screen)
	check(2, "表示", false)
	check(6, "通知", true)
	list.Blur()
	v.Draw(screen)
	check(6, "通知", false)
}

func TestCardStatusSurvivesClipping(t *testing.T) {
	cards := []board.Card{
		{ID: 123, Status: board.AwaitingDesignReview},
		{ID: 124, Status: board.AwaitingResultReview},
		{ID: 125, Status: board.Canceled},
		{ID: 126, Status: board.Failed, Phase: board.ImplementationPhase},
	}
	for i := range cards {
		cards[i].Dir = "/factory-board-long-name"
	}
	v := NewView(Manual, nil, func(tview.Primitive) {})
	v.Render(cards, []string{cards[0].Dir}, "")
	v.HandleKey(tcell.NewEventKey(tcell.KeyLeft, 0, 0))
	for _, width := range []int{119, 140, 160} {
		screen := testScreen(t, width, 18)
		v.Resize(width)
		v.SetRect(0, 0, width, 18)
		v.Draw(screen)
		text := screenText(screen, 2, 9)
		for _, want := range []string{"#123", "要承認", "#124", "要確認", "#125", "中止", "#126", "実装失敗"} {
			if !strings.Contains(text, want) {
				t.Fatalf("%d桁で%sがありません\n%s", width, want, text)
			}
		}
	}
}

func TestHistoryStartStates(t *testing.T) {
	v := NewView(RunHistory, nil, func(tview.Primitive) {})
	v.Render([]board.Card{
		{ID: 1, ScheduleID: 1, Status: board.Todo, Dir: "/factory-board"},
		{ID: 2, ScheduleID: 1, Status: board.Running, StartedAt: time.Now()},
		{ID: 3, ScheduleID: 1, Status: board.Starting},
	}, nil, "")
	for _, width := range []int{40, 80, 119} {
		screen := testScreen(t, width, 16)
		v.Resize(width)
		v.SetRect(0, 0, width, 16)
		v.Draw(screen)
		text := screenText(screen, 0, 16)
		for _, want := range []string{"起動待ち", "実行中", "起動中", "定期 #1"} {
			if !strings.Contains(text, want) {
				t.Fatalf("%d桁で%sがありません\n%s", width, want, text)
			}
		}
	}
}

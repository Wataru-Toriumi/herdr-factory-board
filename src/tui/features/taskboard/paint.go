package taskboard

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

// タスク本文や実行結果のタグは装飾として解釈しない。表示する範囲だけを
// 書記素単位で読み、全角文字や結合文字が隣の列にまたがらないようにする。
type area struct {
	screen              tcell.Screen
	x, y, width, height int
}

func (a area) line(y, x, width int, text string, style tcell.Style) {
	a.write(y, x, width, text, style, true)
}

func (a area) write(y, x, width int, text string, style tcell.Style, last bool) string {
	width = min(width, a.width-x)
	if width <= 0 || x < 0 || y < 0 || y >= a.height {
		return ""
	}
	g := uniseg.NewGraphemes(text)
	for col := 0; g.Next(); {
		start, end := g.Positions()
		rest := text[end:]
		chars := g.Runes()
		if chars[0] == '\n' || chars[0] == '\r' {
			if last && rest != "" {
				a.screen.SetContent(a.x+x+col, a.y+y, '…', nil, style)
			}
			return rest
		}
		n := g.Width()
		if chars[0] == '\t' {
			chars, n = []rune{' '}, 1
		}
		if n <= 0 {
			continue
		}
		if col+n > width || (last && col+n == width && rest != "") {
			if last {
				a.screen.SetContent(a.x+x+width-1, a.y+y, '…', nil, style)
			}
			return text[start:]
		}
		a.screen.SetContent(a.x+x+col, a.y+y, chars[0], chars[1:], style)
		col += n
		if col == width {
			return rest
		}
	}
	return ""
}

func (a area) paragraph(y, height int, text string, style tcell.Style) {
	text = strings.TrimSpace(text)
	for i := 0; i < height && text != ""; i++ {
		text = a.write(y+i, 0, a.width, text, style, i == height-1)
	}
}

func (a area) fill(y, height int, ch rune, style tcell.Style) {
	for row := max(0, y); row < min(a.height, y+height); row++ {
		for col := 0; col < a.width; col++ {
			a.screen.SetContent(a.x+col, a.y+row, ch, nil, style)
		}
	}
}

// 表示行数が変わっても選択位置を保ち、必要な分だけスクロールする。
func scrollOffset(first, current, total, visible int) int {
	return max(0, min(total-visible, current, max(first, current-visible+1)))
}

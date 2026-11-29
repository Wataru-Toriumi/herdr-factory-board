package reviewlist

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/infrastructure/github"
	"github.com/rivo/tview"
)

var hunkHeader = regexp.MustCompile(`^@@ -([0-9]+)(?:,[0-9]+)? \+([0-9]+)(?:,[0-9]+)? @@`)

type diffRow struct {
	text   string
	target github.DiffLine
}

// 削除行は旧ファイルの行番号、追加行と文脈行は新ファイルの行番号を使う。
func diffRows(diff string) []diffRow {
	var rows []diffRow
	var oldPath, path string
	var left, right int
	inHunk := false
	for diff != "" {
		line, rest, _ := strings.Cut(diff, "\n")
		diff = rest
		var target github.DiffLine
		color := ""
		switch {
		case strings.HasPrefix(line, "diff --git "):
			path, oldPath, inHunk = "", "", false
			color = "[yellow]"
		case !inHunk && strings.HasPrefix(line, "--- "):
			oldPath = diffPath(line[4:], "a/")
			color = "[lightcoral]"
		case !inHunk && strings.HasPrefix(line, "+++ "):
			path = diffPath(line[4:], "b/")
			if line[4:] == "/dev/null" {
				path = oldPath
			}
			color = "[lightgreen]"
		case strings.HasPrefix(line, "@@"):
			match := hunkHeader.FindStringSubmatch(line)
			inHunk = match != nil
			if inHunk {
				left, _ = strconv.Atoi(match[1])
				right, _ = strconv.Atoi(match[2])
			}
			color = "[aqua]"
		case inHunk && strings.HasPrefix(line, "-"):
			target = github.DiffLine{Path: path, Line: left, Side: "LEFT"}
			left++
			color = "[lightcoral]"
		case inHunk && strings.HasPrefix(line, "+"):
			target = github.DiffLine{Path: path, Line: right, Side: "RIGHT"}
			right++
			color = "[lightgreen]"
		case inHunk && strings.HasPrefix(line, " "):
			target = github.DiffLine{Path: path, Line: right, Side: "RIGHT"}
			right++
			left++
		}
		rows = append(rows, diffRow{color + tview.Escape(line), target})
	}
	return rows
}

// Git は特殊文字を含むパスを C 形式で引用する。通常の空白はパスの一部として残す。
func diffPath(header, prefix string) string {
	path := strings.TrimSuffix(header, "\t")
	if strings.HasPrefix(path, "\"") {
		var err error
		path, err = strconv.Unquote(path)
		if err != nil {
			return ""
		}
	}
	path, ok := strings.CutPrefix(path, prefix)
	if !ok {
		return ""
	}
	return path
}

package widgets

import (
	"fmt"
	"strings"

	"github.com/sixnineone/meui/graphics"
)

func (e *CodeEditor) selectionOnLine(i, length int) (int, int, bool) {
	sl, sc, el, ec, ok := e.selectionRange()
	if !ok || i < sl || i > el {
		return 0, 0, false
	}
	a, b := 0, length
	if i == sl {
		a = min(sc, length)
	}
	if i == el {
		b = min(ec, length)
	}
	if b < a {
		b = a
	}
	return a, b, true
}

func (e *CodeEditor) paintIndentGuides(canvas *graphics.Canvas, line string, y, textX, lh float32, f graphics.Font, ed *EditorTheme) {
	indent := len(e.leadingWhitespace(line))
	if indent < e.tabWidth() {
		return
	}
	p := graphics.NewPaint()
	color := ed.IndentGuide
	if color == 0 {
		color = ed.GutterBorder
	}
	p.SetColor(color)
	p.SetStrokeWidth(1)
	for col := e.tabWidth(); col <= indent; col += e.tabWidth() {
		x := textX + f.SimpleWidth(line[:col])
		canvas.DrawLine(x, y+2, x, y+lh-2, p)
	}
}

func (e *CodeEditor) paintLineDecorations(canvas *graphics.Canvas, rect graphics.Rect, i int, y, textX float32, f graphics.Font, lh float32, ed *EditorTheme) {
	line := e.lines[i]
	fill := func(a, b int, color graphics.Color) {
		if b <= a {
			return
		}
		x := textX + f.SimpleWidth(line[:a])
		w := f.SimpleWidth(line[a:b])
		if w < 1 {
			w = 1
		}
		p := graphics.NewPaint()
		p.SetColor(color)
		canvas.DrawRect(graphics.NewRect(x, y, w, lh), p)
	}

	// Current-word occurrences are the quietest layer.
	if word := e.CurrentWord(); len(word) > 1 {
		from := 0
		for {
			at := strings.Index(line[from:], word)
			if at < 0 {
				break
			}
			at += from
			fill(at, at+len(word), ed.CurrentWordBg)
			from = at + len(word)
		}
	}

	// Find hits.
	for k, r := range e.findRanges {
		if r.startLine != i {
			continue
		}
		color := ed.SearchMatchBg
		if k == e.findIndex {
			color = ed.SearchMatchCurrent
		}
		a := min(r.startCol, len(line))
		b := min(r.endCol, len(line))
		fill(a, b, color)
	}

	// Bracket pair under/next to the caret.
	if al, ac, bl, bc, ok := e.bracketPair(); ok {
		if i == al {
			a := min(ac, len(line))
			fill(a, a+1, ed.BracketMatchBg)
		}
		if i == bl {
			a := min(bc, len(line))
			fill(a, a+1, ed.BracketMatchBg)
		}
	}

	if a, b, ok := e.selectionOnLine(i, len(line)); ok {
		fill(a, b, ed.SelectionBg)
	}
	for _, c := range e.extraCursors {
		if !c.selActive {
			continue
		}
		start, end := c.anchorLine, c.line
		if start > end || (start == end && c.anchorCol > c.col) {
			start, end = end, start
			c.anchorCol, c.col = c.col, c.anchorCol
		}
		if i < start || i > end {
			continue
		}
		a, b := 0, len(line)
		if i == start {
			a = min(c.anchorCol, len(line))
		}
		if i == end {
			b = min(c.col, len(line))
		}
		if b < a {
			b = a
		}
		fill(a, b, ed.SelectionBg)
	}
}

func (e *CodeEditor) bracketPair() (int, int, int, int, bool) {
	if len(e.lines) == 0 {
		return 0, 0, 0, 0, false
	}
	cl, cc := e.cursorLine, e.cursorCol
	if cl < 0 || cl >= len(e.lines) {
		return 0, 0, 0, 0, false
	}
	line := e.lines[cl]
	pos := cc
	if pos >= len(line) || !isBracket(line[pos]) {
		if pos == 0 {
			return 0, 0, 0, 0, false
		}
		pos--
	}
	if pos < 0 || pos >= len(line) || !isBracket(line[pos]) {
		return 0, 0, 0, 0, false
	}
	ch := line[pos]
	open, close := ch == '(' || ch == '[' || ch == '{', ch == ')' || ch == ']' || ch == '}'
	if !open && !close {
		return 0, 0, 0, 0, false
	}
	match := map[byte]byte{'(': ')', '[': ']', '{': '}', ')': '(', ']': '[', '}': '{'}[ch]
	dir := 1
	if close {
		dir = -1
	}
	depth := 0
	l, c := cl, pos
	for {
		if dir > 0 {
			c++
			if c >= len(e.lines[l]) {
				l++
				c = 0
				if l >= len(e.lines) {
					break
				}
			}
		} else {
			c--
			if c < 0 {
				l--
				if l < 0 {
					break
				}
				c = len(e.lines[l]) - 1
			}
		}
		if l < 0 || l >= len(e.lines) || c < 0 || c >= len(e.lines[l]) {
			continue
		}
		b := e.lines[l][c]
		if b == ch {
			depth++
		}
		if b == match {
			if depth == 0 {
				return cl, pos, l, c, true
			}
			depth--
		}
	}
	return 0, 0, 0, 0, false
}

func isBracket(b byte) bool {
	return b == '(' || b == ')' || b == '[' || b == ']' || b == '{' || b == '}'
}

func (e *CodeEditor) paintFindBar(canvas *graphics.Canvas, rect graphics.Rect, f graphics.Font, lh float32, ed *EditorTheme) {
	if !e.findActive && !e.findGoto {
		return
	}
	width := rect.Width - 24
	if width > 460 {
		width = 460
	}
	if width < 180 {
		width = rect.Width - 8
	}
	x := rect.X + rect.Width - width - 8
	y := rect.Y + 6
	height := lh * 2
	if e.findGoto || !e.findReplace {
		height = lh + 8
	}
	bg := graphics.NewPaint()
	bg.SetColor(ed.GutterBackground)
	canvas.DrawRoundedRect(graphics.NewRect(x, y, width, height), 3, 3, bg)
	border := graphics.NewPaint()
	border.SetStyle(1)
	border.SetStrokeWidth(1)
	border.SetColor(ed.GutterBorder)
	canvas.DrawRoundedRect(graphics.NewRect(x, y, width, height), 3, 3, border)
	ink := graphics.NewPaint()
	ink.SetColor(ed.LineNumberActive)
	textY := y + (lh-f.LineHeight())/2 + f.Baseline()
	if e.findGoto {
		label := "Go to line: " + e.findGotoText + "  (Enter)"
		t := graphics.NewText(label, &graphics.TextDecoration{Font: f, OnBackgroundInk: ink.Color()})
		t.Draw(canvas, x+8, textY)
		return
	}
	field := "Find: " + e.findQuery
	if e.findField == 0 && e.findReplace {
		field += " |"
	}
	t := graphics.NewText(field, &graphics.TextDecoration{Font: f, OnBackgroundInk: ink.Color()})
	t.Draw(canvas, x+8, textY)
	status := fmt.Sprintf("%d matches", len(e.findRanges))
	if len(e.findRanges) == 0 && e.findQuery != "" {
		status = "no matches"
	}
	opts := ""
	if e.findCaseSensitive {
		opts += " Aa"
	}
	if e.findWholeWord {
		opts += " W"
	}
	if e.findRegex {
		opts += " .*"
	}
	status += opts
	st := graphics.NewText(status, &graphics.TextDecoration{Font: f, OnBackgroundInk: ed.GutterText})
	st.Draw(canvas, x+width-8-st.Width(), textY)
	if e.findReplace {
		field2 := "Replace: " + e.findReplacement
		if e.findField == 1 {
			field2 += " |"
		}
		t2 := graphics.NewText(field2, &graphics.TextDecoration{Font: f, OnBackgroundInk: ink.Color()})
		t2.Draw(canvas, x+8, textY+lh)
	}
}

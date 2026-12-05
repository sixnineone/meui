package widgets

import (
	"strings"
	"unicode/utf8"
)

// OnComposition applies an IME preedit. Each update restores the text from
// before the composition, then inserts the current preedit, so backspacing or
// replacing a candidate never leaves stale fragments in the document.
func (e *CodeEditor) OnComposition(text string, start, length int) bool {
	if !e.Enabled() || !e.Focused() || e.ReadOnly {
		return false
	}
	if !e.compBaseSet {
		e.pushUndo("compose")
		e.compBase = e.snapshot()
		e.compBaseSet = true
	}
	e.restoreCompositionBase()
	if text == "" {
		e.composing = false
		e.compBaseSet = false
		e.emitText()
		e.emitCursor()
		e.MarkForRedraw()
		return true
	}
	e.deleteSelectionRaw()
	e.compStart = e.CursorOffset()
	e.insertCompositionText(text)
	caret := start
	if caret < 0 {
		caret = 0
	}
	if caret > len(text) {
		caret = len(text)
	}
	line, col := e.offsetToLineCol(e.compStart + caret)
	e.cursorLine, e.cursorCol = line, col
	e.collapseSelection()
	e.composing = true
	e.ensureCursorVisible()
	e.emitText()
	e.emitCursor()
	e.MarkForRedraw()
	return true
}

func (e *CodeEditor) restoreCompositionBase() {
	b := e.compBase
	e.lines = append(e.lines[:0], b.lines...)
	e.cursorLine, e.cursorCol = b.line, b.col
	e.selAnchorLine, e.selAnchorCol, e.selActive = b.anchorLine, b.anchorCol, b.selActive
}

func (e *CodeEditor) insertCompositionText(text string) {
	parts := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(parts) == 1 {
		line := e.lines[e.cursorLine]
		col := min(e.cursorCol, len(line))
		e.lines[e.cursorLine] = line[:col] + text + line[col:]
		e.cursorCol = col + len(text)
		return
	}
	line := e.lines[e.cursorLine]
	col := min(e.cursorCol, len(line))
	left, right := line[:col], line[col:]
	e.lines[e.cursorLine] = left + parts[0]
	tail := append([]string{}, parts[1:]...)
	tail[len(tail)-1] += right
	e.lines = append(e.lines[:e.cursorLine+1], append(tail, e.lines[e.cursorLine+1:]...)...)
	e.cursorLine += len(parts) - 1
	e.cursorCol = len(parts[len(parts)-1])
}

// cancelComposition drops the preedit and restores the pre-composition text.
func (e *CodeEditor) cancelComposition() {
	if !e.compBaseSet {
		return
	}
	e.restoreCompositionBase()
	e.compBaseSet = false
	e.composing = false
	e.emitText()
	e.emitCursor()
	e.MarkForRedraw()
}

func (e *CodeEditor) OnBlur() {
	e.cancelComposition()
	e.BaseWidget.OnBlur()
}

func prevRuneCol(s string, col int) int {
	if col <= 0 {
		return 0
	}
	if col > len(s) {
		col = len(s)
	}
	_, size := utf8.DecodeLastRuneInString(s[:col])
	if size <= 0 {
		size = 1
	}
	return col - size
}

func nextRuneCol(s string, col int) int {
	if col >= len(s) {
		return len(s)
	}
	if col < 0 {
		col = 0
	}
	_, size := utf8.DecodeRuneInString(s[col:])
	if size <= 0 {
		size = 1
	}
	return col + size
}

func snapRuneCol(s string, col int) int {
	if col <= 0 {
		return 0
	}
	if col >= len(s) {
		return len(s)
	}
	for col > 0 && !utf8.RuneStart(s[col]) {
		col--
	}
	return col
}

func editorRuneAt(s string, col int) (rune, int) {
	if col < 0 || col >= len(s) {
		return 0, 0
	}
	return utf8.DecodeRuneInString(s[col:])
}

func (e *CodeEditor) isWordRuneAt(s string, col int) bool {
	r, _ := editorRuneAt(s, col)
	return e.isWordRune(r)
}

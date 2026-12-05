package widgets

import (
	"sort"
	"strings"

	"github.com/sixnineone/meui/platform"
)

// AddCursorBelow adds a secondary caret on the next line at the same column.
func (e *CodeEditor) AddCursorBelow() bool {
	line := e.cursorLine + 1
	if line >= len(e.lines) {
		return false
	}
	col := min(e.cursorCol, len(e.lines[line]))
	e.extraCursors = append(e.extraCursors, editorCursor{line: line, col: col, anchorLine: line, anchorCol: col})
	e.MarkForRedraw()
	e.emitCursor()
	return true
}

// AddNextOccurrence selects the word under the caret, then adds the next
// occurrence as a secondary selection on subsequent calls. Ctrl+D.
func (e *CodeEditor) AddNextOccurrence() bool {
	if !e.selActive {
		if e.CurrentWord() == "" {
			return false
		}
		start, end := e.wordRangeAtCursor()
		e.setSelection(e.cursorLine, start, true)
		e.cursorCol = end
		e.MarkForRedraw()
		e.emitCursor()
		return true
	}
	text := e.SelectedText()
	if text == "" || strings.Contains(text, "\n") {
		return false
	}
	startOffset := e.lineColToOffset(e.selAnchorLine, e.selAnchorCol)
	endOffset := e.CursorOffset()
	if startOffset > endOffset {
		startOffset, endOffset = endOffset, startOffset
	}
	plain := e.Text()
	from := endOffset
	at := strings.Index(plain[from:], text)
	if at < 0 {
		at = strings.Index(plain, text)
	} else {
		at += from
	}
	if at < 0 {
		return false
	}
	// Avoid adding the primary selection again.
	if at == startOffset {
		next := strings.Index(plain[at+len(text):], text)
		if next < 0 {
			return false
		}
		at += len(text) + next
	}
	sl, sc := e.offsetToLineCol(at)
	el, ec := e.offsetToLineCol(at + len(text))
	for _, c := range e.extraCursors {
		if c.anchorLine == sl && c.anchorCol == sc {
			return false
		}
	}
	e.extraCursors = append(e.extraCursors, editorCursor{
		line: el, col: ec, anchorLine: sl, anchorCol: sc, selActive: true,
	})
	e.MarkForRedraw()
	e.emitCursor()
	return true
}

func (e *CodeEditor) wordRangeAtCursor() (int, int) {
	line := e.lines[e.cursorLine]
	col := snapRuneCol(line, e.cursorCol)
	if col > 0 && (col >= len(line) || !e.isWordRuneAt(line, col)) {
		col = prevRuneCol(line, col)
	}
	if col < 0 || col >= len(line) || !e.isWordRuneAt(line, col) {
		return col, col
	}
	start, end := col, col
	for start > 0 {
		p := prevRuneCol(line, start)
		if !e.isWordRuneAt(line, p) {
			break
		}
		start = p
	}
	for end < len(line) {
		r, size := editorRuneAt(line, end)
		if !e.isWordRune(r) {
			break
		}
		end += size
	}
	return start, end
}

type multiRange struct {
	start, end    int
	anchor, caret int
}

func (e *CodeEditor) multiRanges() []multiRange {
	all := e.allCursors()
	out := make([]multiRange, 0, len(all))
	for _, c := range all {
		if c.line < 0 || c.line >= len(e.lines) {
			continue
		}
		caret := e.lineColToOffset(c.line, c.col)
		anchor := caret
		if c.selActive {
			anchor = e.lineColToOffset(c.anchorLine, c.anchorCol)
		}
		start, end := anchor, caret
		if start > end {
			start, end = end, start
		}
		out = append(out, multiRange{start: start, end: end, anchor: anchor, caret: caret})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].start < out[j].start })
	return out
}

// multiReplace applies text at every cursor/selection. It works on absolute
// offsets so edits on one line cannot shift another cursor's coordinates.
func (e *CodeEditor) multiReplace(repl string) bool {
	if e.ReadOnly || len(e.extraCursors) == 0 {
		return false
	}
	ranges := e.multiRanges()
	if len(ranges) < 2 {
		return false
	}
	e.pushUndo("multi")
	text := e.Text()
	var b strings.Builder
	pos := 0
	positions := make([]int, len(ranges))
	for i, r := range ranges {
		if r.start < pos {
			continue
		}
		b.WriteString(text[pos:r.start])
		b.WriteString(repl)
		positions[i] = b.Len()
		pos = r.end
	}
	b.WriteString(text[pos:])
	e.lines = strings.Split(b.String(), "\n")
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	pl, pc := e.offsetToLineCol(positions[0])
	e.cursorLine, e.cursorCol = pl, pc
	e.selAnchorLine, e.selAnchorCol = pl, pc
	e.selActive = false
	extras := make([]editorCursor, 0, len(ranges)-1)
	for i := 1; i < len(ranges); i++ {
		l, c := e.offsetToLineCol(positions[i])
		extras = append(extras, editorCursor{line: l, col: c, anchorLine: l, anchorCol: c})
	}
	e.extraCursors = extras
	e.emitText()
	e.emitCursor()
	e.ensureCursorVisible()
	e.MarkForRedraw()
	return true
}

func (e *CodeEditor) multiBackspace() bool {
	if e.ReadOnly || len(e.extraCursors) == 0 {
		return false
	}
	ranges := e.multiRanges()
	if len(ranges) < 2 {
		return false
	}
	e.pushUndo("multi-delete")
	text := e.Text()
	var b strings.Builder
	pos := 0
	positions := make([]int, len(ranges))
	for i, r := range ranges {
		start, end := r.start, r.end
		if start == end {
			if start > 0 {
				start--
			} else {
				positions[i] = pos
				continue
			}
		}
		if start < pos {
			continue
		}
		b.WriteString(text[pos:start])
		positions[i] = b.Len()
		pos = end
	}
	b.WriteString(text[pos:])
	e.lines = strings.Split(b.String(), "\n")
	pl, pc := e.offsetToLineCol(positions[0])
	e.cursorLine, e.cursorCol = pl, pc
	e.selAnchorLine, e.selAnchorCol, e.selActive = pl, pc, false
	extras := make([]editorCursor, 0, len(ranges)-1)
	for i := 1; i < len(ranges); i++ {
		l, c := e.offsetToLineCol(positions[i])
		extras = append(extras, editorCursor{line: l, col: c, anchorLine: l, anchorCol: c})
	}
	e.extraCursors = extras
	e.emitText()
	e.emitCursor()
	e.MarkForRedraw()
	return true
}

// SelectedTexts returns each selection, primary first.
func (e *CodeEditor) SelectedTexts() []string {
	out := []string{e.SelectedText()}
	for _, c := range e.extraCursors {
		if !c.selActive {
			continue
		}
		start := e.lineColToOffset(c.anchorLine, c.anchorCol)
		end := e.lineColToOffset(c.line, c.col)
		if start > end {
			start, end = end, start
		}
		out = append(out, e.textInRange(start, end))
	}
	return out
}

func (e *CodeEditor) textInRange(start, end int) string {
	text := e.Text()
	start = max(0, min(start, len(text)))
	end = max(start, min(end, len(text)))
	return text[start:end]
}

func (e *CodeEditor) copyMultiple() bool {
	if len(e.extraCursors) == 0 {
		return e.Copy()
	}
	texts := e.SelectedTexts()
	platform.GlobalClipboard.SetText(strings.Join(texts, "\n"))
	return true
}

var _ = platform.KeyD

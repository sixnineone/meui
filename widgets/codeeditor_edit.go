package widgets

import (
	"strings"
	"time"
	"unicode"

	"github.com/sixnineone/meui/platform"
)

type editorSnapshot struct {
	lines                 []string
	line, col             int
	anchorLine, anchorCol int
	selActive             bool
	extra                 []editorCursor
}

type editorRange struct {
	startLine, startCol int
	endLine, endCol     int
}

type editorCursor struct {
	line, col             int
	anchorLine, anchorCol int
	selActive             bool
}

func (e *CodeEditor) snapshot() editorSnapshot {
	lines := make([]string, len(e.lines))
	copy(lines, e.lines)
	return editorSnapshot{
		lines: lines, line: e.cursorLine, col: e.cursorCol,
		anchorLine: e.selAnchorLine, anchorCol: e.selAnchorCol, selActive: e.selActive,
		extra: append([]editorCursor(nil), e.extraCursors...),
	}
}

func (e *CodeEditor) restore(s editorSnapshot) {
	e.lines = make([]string, len(s.lines))
	copy(e.lines, s.lines)
	e.cursorLine, e.cursorCol = s.line, s.col
	e.selAnchorLine, e.selAnchorCol, e.selActive = s.anchorLine, s.anchorCol, s.selActive
	e.extraCursors = append(e.extraCursors[:0], s.extra...)
	e.MarkForRedraw()
	e.emitText()
	e.emitCursor()
}

func (e *CodeEditor) pushUndo(kind string) {
	now := time.Now()
	if kind == e.lastEditKind && now.Sub(e.lastEditAt) < 700*time.Millisecond && len(e.undoStack) > 0 {
		e.lastEditAt = now
		e.redoStack = e.redoStack[:0]
		return
	}
	e.undoStack = append(e.undoStack, e.snapshot())
	if len(e.undoStack) > 200 {
		e.undoStack = e.undoStack[1:]
	}
	e.redoStack = e.redoStack[:0]
	e.lastEditKind, e.lastEditAt = kind, now
}

func (e *CodeEditor) resetHistory() {
	e.undoStack = e.undoStack[:0]
	e.redoStack = e.redoStack[:0]
	e.lastEditKind = ""
}

func (e *CodeEditor) Undo() bool {
	if len(e.undoStack) == 0 {
		return false
	}
	e.redoStack = append(e.redoStack, e.snapshot())
	s := e.undoStack[len(e.undoStack)-1]
	e.undoStack = e.undoStack[:len(e.undoStack)-1]
	e.restore(s)
	e.lastEditKind = ""
	return true
}

func (e *CodeEditor) Redo() bool {
	if len(e.redoStack) == 0 {
		return false
	}
	e.undoStack = append(e.undoStack, e.snapshot())
	s := e.redoStack[len(e.redoStack)-1]
	e.redoStack = e.redoStack[:len(e.redoStack)-1]
	e.restore(s)
	e.lastEditKind = ""
	return true
}

func (e *CodeEditor) setSelection(anchorLine, anchorCol int, active bool) {
	e.selAnchorLine, e.selAnchorCol, e.selActive = anchorLine, anchorCol, active
}

func (e *CodeEditor) collapseSelection() {
	e.selAnchorLine, e.selAnchorCol = e.cursorLine, e.cursorCol
	e.selActive = false
}

func (e *CodeEditor) clearExtraCursors() { e.extraCursors = e.extraCursors[:0] }

func (e *CodeEditor) allCursors() []editorCursor {
	out := make([]editorCursor, 0, len(e.extraCursors)+1)
	out = append(out, editorCursor{line: e.cursorLine, col: e.cursorCol, anchorLine: e.selAnchorLine, anchorCol: e.selAnchorCol, selActive: e.selActive})
	out = append(out, e.extraCursors...)
	return out
}

func (e *CodeEditor) selectionRange() (sl, sc, el, ec int, ok bool) {
	if !e.selActive {
		return 0, 0, 0, 0, false
	}
	a := e.lineColToOffset(e.selAnchorLine, e.selAnchorCol)
	b := e.CursorOffset()
	if a == b {
		return 0, 0, 0, 0, false
	}
	if a > b {
		a, b = b, a
	}
	sl, sc = e.offsetToLineCol(a)
	el, ec = e.offsetToLineCol(b)
	return sl, sc, el, ec, true
}

// SelectedText returns the text currently selected, or "".
func (e *CodeEditor) SelectedText() string {
	sl, sc, el, ec, ok := e.selectionRange()
	if !ok {
		return ""
	}
	if sl == el {
		return e.lines[sl][sc:ec]
	}
	var b strings.Builder
	b.WriteString(e.lines[sl][sc:])
	for i := sl + 1; i < el; i++ {
		b.WriteByte('\n')
		b.WriteString(e.lines[i])
	}
	b.WriteByte('\n')
	b.WriteString(e.lines[el][:ec])
	return b.String()
}

func (e *CodeEditor) deleteSelectionRaw() bool {
	sl, sc, el, ec, ok := e.selectionRange()
	if !ok {
		return false
	}
	left := e.lines[sl][:sc]
	right := e.lines[el][ec:]
	e.lines[sl] = left + right
	e.lines = append(e.lines[:sl+1], e.lines[el+1:]...)
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	e.cursorLine, e.cursorCol = sl, sc
	e.collapseSelection()
	return true
}

func (e *CodeEditor) deleteSelection() bool {
	if !e.selActive {
		return false
	}
	e.pushUndo("delete")
	e.deleteSelectionRaw()
	e.emitText()
	e.emitCursor()
	e.MarkForRedraw()
	return true
}

func (e *CodeEditor) Copy() bool {
	text := e.SelectedText()
	if text == "" {
		return false
	}
	platform.GlobalClipboard.SetText(text)
	return true
}

func (e *CodeEditor) Cut() bool {
	text := e.SelectedText()
	if text == "" || e.ReadOnly {
		return false
	}
	platform.GlobalClipboard.SetText(text)
	e.pushUndo("cut")
	e.deleteSelectionRaw()
	e.emitText()
	e.emitCursor()
	e.MarkForRedraw()
	return true
}

func (e *CodeEditor) Paste() bool {
	text := platform.GlobalClipboard.GetText()
	if text == "" || e.ReadOnly {
		return false
	}
	e.pushUndo("paste")
	e.deleteSelectionRaw()
	parts := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(parts) == 1 {
		line := e.lines[e.cursorLine]
		col := min(e.cursorCol, len(line))
		e.lines[e.cursorLine] = line[:col] + text + line[col:]
		e.cursorCol = col + len(text)
	} else {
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
	e.collapseSelection()
	e.emitText()
	e.emitCursor()
	e.ensureCursorVisible()
	e.MarkForRedraw()
	return true
}

func (e *CodeEditor) SelectAll() {
	if len(e.lines) == 0 {
		return
	}
	e.setSelection(0, 0, true)
	e.cursorLine = len(e.lines) - 1
	e.cursorCol = len(e.lines[e.cursorLine])
	e.MarkForRedraw()
	e.emitCursor()
}

func (e *CodeEditor) moveCursor(line, col int, extend bool) {
	if extend && !e.selActive {
		e.selAnchorLine, e.selAnchorCol = e.cursorLine, e.cursorCol
		e.selActive = true
	}
	if !extend {
		e.collapseSelection()
		e.clearExtraCursors()
		e.lastEditKind = ""
	}
	if line < 0 {
		line = 0
	}
	if line >= len(e.lines) {
		line = len(e.lines) - 1
	}
	if col < 0 {
		col = 0
	}
	if col > len(e.lines[line]) {
		col = len(e.lines[line])
	}
	e.cursorLine, e.cursorCol = line, col
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
}

func (e *CodeEditor) isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func (e *CodeEditor) wordLeft() (int, int) {
	line, col := e.cursorLine, e.cursorCol
	if col == 0 {
		if line == 0 {
			return 0, 0
		}
		line--
		return line, len(e.lines[line])
	}
	rs := []rune(e.lines[line][:col])
	for len(rs) > 0 && !e.isWordRune(rs[len(rs)-1]) {
		rs = rs[:len(rs)-1]
	}
	for len(rs) > 0 && e.isWordRune(rs[len(rs)-1]) {
		rs = rs[:len(rs)-1]
	}
	return line, len(string(rs))
}

func (e *CodeEditor) wordRight() (int, int) {
	line, col := e.cursorLine, e.cursorCol
	text := e.lines[line]
	if col >= len(text) {
		if line >= len(e.lines)-1 {
			return line, len(text)
		}
		return line + 1, 0
	}
	rs := []rune(text[col:])
	n := 0
	for n < len(rs) && !e.isWordRune(rs[n]) {
		n++
	}
	for n < len(rs) && e.isWordRune(rs[n]) {
		n++
	}
	return line, col + len(string(rs[:n]))
}

func (e *CodeEditor) indentWidth() int { return e.tabWidth() }

func (e *CodeEditor) leadingWhitespace(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return s[:i]
}

func (e *CodeEditor) autoIndent() string {
	indent := e.leadingWhitespace(e.lines[e.cursorLine])
	trim := strings.TrimSpace(e.lines[e.cursorLine])
	if strings.HasSuffix(trim, "{") || strings.HasSuffix(trim, "[") || strings.HasSuffix(trim, "(") || strings.HasSuffix(trim, ":") {
		indent += strings.Repeat(" ", e.indentWidth())
	}
	return indent
}

func (e *CodeEditor) indentSelection(shift bool) {
	width := e.indentWidth()
	if shift {
		width = -width
	}
	sl, _, el, _, ok := e.selectionRange()
	if !ok {
		sl, el = e.cursorLine, e.cursorLine
	}
	e.pushUndo("indent")
	for i := sl; i <= el && i < len(e.lines); i++ {
		line := e.lines[i]
		if shift {
			remove := 0
			for remove < len(line) && remove < e.indentWidth() && line[remove] == ' ' {
				remove++
			}
			if remove == 0 && len(line) > 0 && line[0] == '\t' {
				remove = 1
			}
			e.lines[i] = line[remove:]
			if i == e.cursorLine {
				e.cursorCol = max(0, e.cursorCol-remove)
			}
			if e.selActive && i == e.selAnchorLine {
				e.selAnchorCol = max(0, e.selAnchorCol-remove)
			}
		} else {
			e.lines[i] = strings.Repeat(" ", e.indentWidth()) + line
			if i == e.cursorLine {
				e.cursorCol += e.indentWidth()
			}
			if e.selActive && i == e.selAnchorLine {
				e.selAnchorCol += e.indentWidth()
			}
		}
	}
	e.emitText()
	e.MarkForRedraw()
}

func (e *CodeEditor) selectedLineSpan() (int, int, bool) {
	sl, _, el, _, ok := e.selectionRange()
	if !ok {
		return e.cursorLine, e.cursorLine, false
	}
	return sl, el, true
}

// GoToLine moves the cursor to a 1-based line and centers it in view.
func (e *CodeEditor) GoToLine(n int) bool {
	if n < 1 || n > len(e.lines) {
		return false
	}
	e.moveCursor(n-1, 0, false)
	_, lh, _ := e.metrics()
	if e.host != nil {
		e.host.SetOffsets(0, float32(n-1)*lh)
	}
	e.MarkForRedraw()
	return true
}

// CurrentWord returns the identifier under the cursor.
func (e *CodeEditor) CurrentWord() string {
	if e.cursorLine < 0 || e.cursorLine >= len(e.lines) {
		return ""
	}
	line := e.lines[e.cursorLine]
	col := snapRuneCol(line, e.cursorCol)
	if col > 0 && (col == len(line) || !e.isWordRuneAt(line, col)) {
		col = prevRuneCol(line, col)
	}
	if col < 0 || col >= len(line) || !e.isWordRuneAt(line, col) {
		return ""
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
	return line[start:end]
}

// SetLine replaces one logical line and notifies listeners. It is used by
// hosts that edit structured source (for example a Markdown task checkbox).
func (e *CodeEditor) SetLine(line int, text string) bool {
	if e.ReadOnly || line < 0 || line >= len(e.lines) || e.lines[line] == text {
		return false
	}
	e.pushUndo("set-line")
	e.lines[line] = text
	e.cursorLine = min(e.cursorLine, len(e.lines)-1)
	e.cursorCol = min(e.cursorCol, len(e.lines[e.cursorLine]))
	e.emitText()
	e.emitCursor()
	e.MarkForRedraw()
	return true
}

package widgets

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/sixnineone/meui/platform"
)

// OpenFind opens the built-in find bar, optionally in replace mode.
func (e *CodeEditor) OpenFind(replace bool) {
	e.findActive = true
	e.findGoto = false
	e.findReplace = replace
	e.findField = 0
	e.findRanges = nil
	e.findIndex = -1
	e.refreshFind()
	e.MarkForRedraw()
}

// OpenGoto opens the go-to-line prompt.
func (e *CodeEditor) OpenGoto() {
	e.findGoto = true
	e.findActive = false
	e.findGotoText = ""
	e.findRanges = nil
	e.findIndex = -1
	e.MarkForRedraw()
}

// CloseFind closes any find/replace/go-to overlay.
func (e *CodeEditor) CloseFind() {
	e.findActive = false
	e.findGoto = false
	e.findRanges = nil
	e.findIndex = -1
	e.MarkForRedraw()
}

// FindActive reports whether the find bar is open.
func (e *CodeEditor) FindActive() bool { return e.findActive }

// SetFindCaseSensitive changes match casing for subsequent searches.
func (e *CodeEditor) SetFindCaseSensitive(on bool) {
	e.findCaseSensitive = on
	e.refreshFind()
}

// SetFindQuery sets the query and highlights all matches.
func (e *CodeEditor) SetFindQuery(q string) {
	e.findQuery = q
	e.refreshFind()
	e.MarkForRedraw()
}

// FindMatchCount returns the number of matches for the current query.
func (e *CodeEditor) FindMatchCount() int { return len(e.findRanges) }

// FindNext moves to the next match, wrapping at the end.
func (e *CodeEditor) FindNext() bool {
	if len(e.findRanges) == 0 {
		e.refreshFind()
	}
	if len(e.findRanges) == 0 {
		return false
	}
	off := e.CursorOffset()
	next := 0
	for i, r := range e.findRanges {
		if e.lineColToOffset(r.startLine, r.startCol) > off {
			next = i
			break
		}
		next = (i + 1) % len(e.findRanges)
	}
	e.findIndex = next
	r := e.findRanges[next]
	e.setSelection(r.startLine, r.startCol, true)
	e.cursorLine, e.cursorCol = r.endLine, r.endCol
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
	return true
}

// FindPrev moves to the previous match.
func (e *CodeEditor) FindPrev() bool {
	if len(e.findRanges) == 0 {
		e.refreshFind()
	}
	if len(e.findRanges) == 0 {
		return false
	}
	off := e.CursorOffset()
	prev := len(e.findRanges) - 1
	for i := len(e.findRanges) - 1; i >= 0; i-- {
		if e.lineColToOffset(e.findRanges[i].startLine, e.findRanges[i].startCol) < off {
			prev = i
			break
		}
	}
	e.findIndex = prev
	r := e.findRanges[prev]
	e.setSelection(r.startLine, r.startCol, true)
	e.cursorLine, e.cursorCol = r.endLine, r.endCol
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
	return true
}

// ReplaceCurrent replaces the selected match and advances.
func (e *CodeEditor) ReplaceCurrent() bool {
	if e.ReadOnly || !e.findActive || !e.findReplace {
		return false
	}
	sl, sc, el, ec, ok := e.selectionRange()
	if !ok {
		return e.FindNext()
	}
	e.pushUndo("replace")
	left := e.lines[sl][:sc]
	right := e.lines[el][ec:]
	repl := strings.ReplaceAll(e.findReplacement, "\r\n", "\n")
	parts := strings.Split(repl, "\n")
	e.lines[sl] = left + parts[0]
	if len(parts) > 1 {
		tail := append([]string{}, parts[1:]...)
		tail[len(tail)-1] += right
		e.lines = append(e.lines[:sl+1], append(tail, e.lines[el+1:]...)...)
	} else {
		e.lines[sl] += right
		e.lines = append(e.lines[:sl+1], e.lines[el+1:]...)
	}
	e.cursorLine, e.cursorCol = sl, len(left)+len(parts[0])
	e.collapseSelection()
	e.refreshFind()
	e.emitText()
	e.emitCursor()
	e.MarkForRedraw()
	e.FindNext()
	return true
}

// ReplaceAll replaces every match of query with replacement and returns the count.
func (e *CodeEditor) ReplaceAll(query, replacement string) int {
	if e.ReadOnly || query == "" {
		return 0
	}
	e.pushUndo("replace-all")
	count := 0
	if e.findRegex {
		flags := ""
		if !e.findCaseSensitive {
			flags = "(?i)"
		}
		re, err := regexp.Compile(flags + query)
		if err != nil {
			return 0
		}
		for i, line := range e.lines {
			e.lines[i] = re.ReplaceAllString(line, replacement)
			count += len(re.FindAllString(line, -1))
		}
		if count > 0 {
			e.refreshFind()
			e.emitText()
			e.MarkForRedraw()
		}
		return count
	}
	if !e.findCaseSensitive {
		re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(query))
		if err != nil {
			return 0
		}
		for i, line := range e.lines {
			e.lines[i] = re.ReplaceAllString(line, replacement)
			count += len(re.FindAllString(line, -1))
		}
		if count > 0 {
			e.refreshFind()
			e.emitText()
			e.MarkForRedraw()
		}
		return count
	}
	needle := query
	for i, line := range e.lines {
		var b strings.Builder
		search := line
		if !e.findCaseSensitive {
			search = strings.ToLower(line)
		}
		from := 0
		for {
			j := strings.Index(search[from:], needle)
			if j < 0 {
				b.WriteString(line[from:])
				break
			}
			j += from
			b.WriteString(line[from:j])
			b.WriteString(replacement)
			from = j + len(query)
			count++
			if from > len(line) {
				break
			}
		}
		e.lines[i] = b.String()
	}
	if count > 0 {
		e.cursorLine, e.cursorCol = 0, 0
		e.collapseSelection()
		e.refreshFind()
		e.emitText()
		e.emitCursor()
		e.MarkForRedraw()
	}
	return count
}

func (e *CodeEditor) refreshFind() {
	e.findRanges = nil
	e.findIndex = -1
	if e.findQuery == "" {
		return
	}
	if e.findRegex {
		e.findRanges = regexFindRanges(e.lines, e.findQuery, e.findCaseSensitive)
		return
	}
	if !e.findCaseSensitive {
		// Lowercasing can change byte lengths (e.g. some Unicode folds), so
		// match through a quoted regexp instead of slicing the lowered text.
		all := regexFindRanges(e.lines, regexp.QuoteMeta(e.findQuery), false)
		for _, r := range all {
			line := e.lines[r.startLine]
			if !e.findWholeWord || isWordBoundary(line, r.startCol, r.endCol) {
				e.findRanges = append(e.findRanges, r)
			}
		}
		return
	}
	needle := e.findQuery
	for li, line := range e.lines {
		from := 0
		for {
			at := strings.Index(line[from:], needle)
			if at < 0 {
				break
			}
			at += from
			end := at + len(needle)
			if !e.findWholeWord || isWordBoundary(line, at, end) {
				e.findRanges = append(e.findRanges, editorRange{startLine: li, startCol: at, endLine: li, endCol: end})
			}
			from = end
		}
	}
}

func (e *CodeEditor) editFindField(backspace bool, r rune) {
	field := &e.findQuery
	if e.findReplace && e.findField == 1 {
		field = &e.findReplacement
	}
	rs := []rune(*field)
	if backspace {
		if len(rs) > 0 {
			*field = string(rs[:len(rs)-1])
		}
	} else if r >= 32 {
		*field += string(r)
	}
	e.refreshFind()
	e.MarkForRedraw()
}

func (e *CodeEditor) handleFindKey(key platform.KeyCode, mod platform.Modifiers) bool {
	if key == platform.KeyEscape {
		e.CloseFind()
		return true
	}
	if e.findGoto {
		if key == platform.KeyReturn || key == platform.KeyNumPadEnter {
			n, err := strconv.Atoi(e.findGotoText)
			e.CloseFind()
			if err == nil {
				e.GoToLine(n)
			}
			return true
		}
		if key == platform.KeyBackspace {
			rs := []rune(e.findGotoText)
			if len(rs) > 0 {
				e.findGotoText = string(rs[:len(rs)-1])
			}
			e.MarkForRedraw()
			return true
		}
		return true
	}
	switch key {
	case platform.KeyTab:
		if e.findReplace {
			if mod.ShiftDown() {
				e.findField = (e.findField + 1) % 2
			} else {
				e.findField = (e.findField + 1) % 2
			}
			e.MarkForRedraw()
		}
		return true
	case platform.KeyReturn, platform.KeyNumPadEnter:
		if mod.ControlDown() && e.findReplace {
			e.ReplaceAll(e.findQuery, e.findReplacement)
			return true
		}
		if e.findReplace && e.findField == 1 {
			e.ReplaceCurrent()
		} else if mod.ShiftDown() {
			e.FindPrev()
		} else {
			e.FindNext()
		}
		return true
	case platform.KeyBackspace:
		e.editFindField(true, 0)
		return true
	case platform.KeyUp:
		e.FindPrev()
		return true
	case platform.KeyDown:
		e.FindNext()
		return true
	}
	return false
}

func (e *CodeEditor) handleFindChar(r rune) bool {
	if e.findGoto {
		if r >= '0' && r <= '9' {
			e.findGotoText += string(r)
			e.MarkForRedraw()
		}
		return true
	}
	if e.findActive {
		e.editFindField(false, r)
		return true
	}
	return false
}

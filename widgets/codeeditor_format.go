package widgets

import "strings"

// WrapSelection wraps the current selection (or inserts a pair at the caret).
func (e *CodeEditor) WrapSelection(before, after string) bool {
	if e.ReadOnly {
		return false
	}
	e.pushUndo("wrap")
	if e.selActive {
		text := e.SelectedText()
		sl, sc, el, ec, ok := e.selectionRange()
		if !ok {
			return false
		}
		left := e.lines[sl][:sc]
		right := e.lines[el][ec:]
		e.lines[sl] = left + before
		e.lines = append(e.lines[:sl+1], e.lines[el+1:]...)
		parts := strings.Split(text, "\n")
		e.lines[sl] += parts[0]
		if len(parts) > 1 {
			tail := append([]string{}, parts[1:]...)
			tail[len(tail)-1] += after + right
			e.lines = append(e.lines[:sl+1], append(tail, e.lines[sl+1:]...)...)
		} else {
			e.lines[sl] += after + right
		}
		e.cursorLine = sl + len(parts) - 1
		e.cursorCol = len(parts[len(parts)-1]) + len(before)
		e.selAnchorLine = sl
		e.selAnchorCol = len(left) + len(before)
		e.selActive = true
	} else {
		line := e.lines[e.cursorLine]
		col := min(e.cursorCol, len(line))
		e.lines[e.cursorLine] = line[:col] + before + after + line[col:]
		e.cursorCol = col + len(before)
		e.selAnchorLine, e.selAnchorCol = e.cursorLine, e.cursorCol
		e.selActive = false
	}
	e.emitText()
	e.emitCursor()
	e.ensureCursorVisible()
	e.MarkForRedraw()
	return true
}

// ToggleLinePrefix adds or removes a line prefix on the current/selected lines.
func (e *CodeEditor) ToggleLinePrefix(prefix string) bool {
	if e.ReadOnly || prefix == "" {
		return false
	}
	sl, _, el, _, ok := e.selectionRange()
	if !ok {
		sl, el = e.cursorLine, e.cursorLine
	}
	e.pushUndo("prefix")
	all := true
	for i := sl; i <= el; i++ {
		if strings.TrimSpace(e.lines[i]) == "" {
			continue
		}
		if !strings.HasPrefix(strings.TrimLeft(e.lines[i], " \t"), prefix) {
			all = false
			break
		}
	}
	for i := sl; i <= el; i++ {
		if strings.TrimSpace(e.lines[i]) == "" {
			continue
		}
		if all {
			indent := len(e.leadingWhitespace(e.lines[i]))
			e.lines[i] = e.lines[i][:indent] + strings.TrimPrefix(e.lines[i][indent:], prefix)
			if i == e.cursorLine {
				e.cursorCol = max(indent, e.cursorCol-len(prefix))
			}
		} else {
			e.lines[i] = prefix + e.lines[i]
			if i == e.cursorLine {
				e.cursorCol += len(prefix)
			}
		}
	}
	e.emitText()
	e.emitCursor()
	e.MarkForRedraw()
	return true
}

// InsertAtCursor inserts plain text at the primary caret.
func (e *CodeEditor) InsertAtCursor(text string) bool {
	if text == "" || e.ReadOnly {
		return false
	}
	e.insert(text)
	return true
}

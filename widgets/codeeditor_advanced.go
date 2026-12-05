package widgets

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/sixnineone/meui/platform"
)

func (e *CodeEditor) lineCommentPrefix() string {
	switch strings.ToLower(e.Language) {
	case "go", "c", "cpp", "c++", "java", "javascript", "js", "typescript", "ts", "rust", "swift", "kotlin", "csharp", "cs":
		return "// "
	case "python", "py", "ruby", "shell", "bash", "sh", "yaml", "yml", "toml", "makefile":
		return "# "
	case "sql":
		return "-- "
	case "lua":
		return "-- "
	}
	return "// "
}

// ToggleComment comments or uncomments the selected lines (or the current line).
func (e *CodeEditor) ToggleComment() {
	if e.ReadOnly {
		return
	}
	prefix := e.lineCommentPrefix()
	sl, _, el, _, ok := e.selectionRange()
	if !ok {
		sl, el = e.cursorLine, e.cursorLine
	}
	e.pushUndo("comment")
	allCommented := true
	for i := sl; i <= el; i++ {
		if strings.TrimSpace(e.lines[i]) == "" {
			continue
		}
		if !strings.HasPrefix(strings.TrimLeft(e.lines[i], " \t"), strings.TrimRight(prefix, " ")) {
			allCommented = false
			break
		}
	}
	for i := sl; i <= el; i++ {
		if strings.TrimSpace(e.lines[i]) == "" {
			continue
		}
		if allCommented {
			line := e.lines[i]
			indent := len(e.leadingWhitespace(line))
			body := line[indent:]
			body = strings.TrimPrefix(body, strings.TrimRight(prefix, " "))
			if strings.HasPrefix(body, " ") {
				body = body[1:]
			}
			e.lines[i] = line[:indent] + body
			if i == e.cursorLine {
				e.cursorCol = max(indent, e.cursorCol-len(prefix))
			}
		} else {
			indent := len(e.leadingWhitespace(e.lines[i]))
			e.lines[i] = e.lines[i][:indent] + prefix + e.lines[i][indent:]
			if i == e.cursorLine {
				e.cursorCol += len(prefix)
			}
		}
	}
	e.emitText()
	e.MarkForRedraw()
}

// InsertLineBelow starts a new line without moving the current text.
func (e *CodeEditor) InsertLineBelow() {
	if e.ReadOnly {
		return
	}
	e.pushUndo("newline")
	indent := e.leadingWhitespace(e.lines[e.cursorLine])
	e.lines = append(e.lines, "")
	copy(e.lines[e.cursorLine+2:], e.lines[e.cursorLine+1:])
	e.lines[e.cursorLine+1] = indent
	e.cursorLine++
	e.cursorCol = len(indent)
	e.collapseSelection()
	e.emitText()
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
}

// DuplicateLines duplicates the current line or selected block.
func (e *CodeEditor) DuplicateLines() {
	if e.ReadOnly {
		return
	}
	sl, _, el, _, ok := e.selectionRange()
	if !ok {
		sl, el = e.cursorLine, e.cursorLine
	}
	e.pushUndo("duplicate")
	block := append([]string{}, e.lines[sl:el+1]...)
	tail := append([]string{}, e.lines[el+1:]...)
	e.lines = append(e.lines[:el+1], append(block, tail...)...)
	e.cursorLine = el + len(block)
	e.cursorCol = min(e.cursorCol, len(e.lines[e.cursorLine]))
	e.collapseSelection()
	e.emitText()
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
}

// DeleteLines removes the current line or selected block.
func (e *CodeEditor) DeleteLines() {
	if e.ReadOnly {
		return
	}
	sl, _, el, _, ok := e.selectionRange()
	if !ok {
		sl, el = e.cursorLine, e.cursorLine
	}
	e.pushUndo("delete-lines")
	e.lines = append(e.lines[:sl], e.lines[el+1:]...)
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	e.cursorLine = min(sl, len(e.lines)-1)
	e.cursorCol = min(e.cursorCol, len(e.lines[e.cursorLine]))
	e.collapseSelection()
	e.emitText()
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
}

// MoveLines moves the selected/current block up or down.
func (e *CodeEditor) MoveLines(up bool) {
	if e.ReadOnly {
		return
	}
	sl, _, el, _, ok := e.selectionRange()
	if !ok {
		sl, el = e.cursorLine, e.cursorLine
	}
	if up && sl == 0 {
		return
	}
	if !up && el == len(e.lines)-1 {
		return
	}
	e.pushUndo("move-lines")
	if up {
		prev := e.lines[sl-1]
		copy(e.lines[sl:el+1], e.lines[sl-1:el])
		e.lines[sl-1] = prev
		e.cursorLine--
		e.selAnchorLine--
	} else {
		next := e.lines[el+1]
		copy(e.lines[sl+1:el+2], e.lines[sl:el+1])
		e.lines[el+1] = next
		e.cursorLine++
		e.selAnchorLine++
	}
	e.emitText()
	e.MarkForRedraw()
	e.emitCursor()
}

func (e *CodeEditor) autoPair(r rune) bool {
	if e.ReadOnly {
		return false
	}
	pairs := map[rune]string{'(': ")", '[': "]", '{': "}", '"': "\"", '\'': "'", '`': "`"}
	close, isOpen := pairs[r]
	line := e.lines[e.cursorLine]
	if isOpen {
		if e.selActive {
			if sl, sc, el, ec, ok := e.selectionRange(); ok {
				text := e.SelectedText()
				e.pushUndo("wrap")
				left := e.lines[sl][:sc]
				right := e.lines[el][ec:]
				e.lines[sl] = left + string(r)
				e.lines = append(e.lines[:sl+1], e.lines[el+1:]...)
				parts := strings.Split(text, "\n")
				e.lines[sl] += parts[0]
				if len(parts) > 1 {
					tail := append([]string{}, parts[1:]...)
					tail[len(tail)-1] += close + right
					e.lines = append(e.lines[:sl+1], append(tail, e.lines[sl+1:]...)...)
				} else {
					e.lines[sl] += close + right
				}
				e.cursorLine, e.cursorCol = sl, len(left)+1+len(parts[len(parts)-1])
				e.collapseSelection()
				e.emitText()
				e.MarkForRedraw()
				e.emitCursor()
				return true
			}
		}
		// Don't close inside a word or when the next character is alphanumeric.
		next := byte(0)
		if e.cursorCol < len(line) {
			next = line[e.cursorCol]
		}
		if r != '"' && r != '\'' && r != '`' && next != 0 && (unicode.IsLetter(rune(next)) || unicode.IsDigit(rune(next))) {
			return false
		}
		e.pushUndo("type")
		e.lines[e.cursorLine] = line[:e.cursorCol] + string(r) + close + line[e.cursorCol:]
		e.cursorCol++
		e.collapseSelection()
		e.emitText()
		e.MarkForRedraw()
		e.emitCursor()
		return true
	}
	// Typing an existing closing character steps over it.
	if e.cursorCol < len(line) && rune(line[e.cursorCol]) == r {
		e.moveCursor(e.cursorLine, e.cursorCol+1, false)
		return true
	}
	return false
}

func (e *CodeEditor) isPair(a, b byte) bool {
	return (a == '(' && b == ')') || (a == '[' && b == ']') || (a == '{' && b == '}') ||
		a == '"' && b == '"' || a == '\'' && b == '\'' || a == '`' && b == '`'
}

func (e *CodeEditor) backspacePair() bool {
	if e.cursorCol <= 0 || e.cursorCol >= len(e.lines[e.cursorLine]) {
		return false
	}
	line := e.lines[e.cursorLine]
	if !e.isPair(line[e.cursorCol-1], line[e.cursorCol]) {
		return false
	}
	e.pushUndo("delete")
	e.lines[e.cursorLine] = line[:e.cursorCol-1] + line[e.cursorCol+1:]
	e.cursorCol--
	e.collapseSelection()
	e.emitText()
	e.MarkForRedraw()
	e.emitCursor()
	return true
}

func (e *CodeEditor) toggleFindOption(option string) {
	switch option {
	case "case":
		e.findCaseSensitive = !e.findCaseSensitive
	case "word":
		e.findWholeWord = !e.findWholeWord
	case "regex":
		e.findRegex = !e.findRegex
	}
	e.refreshFind()
	e.MarkForRedraw()
}

// FindOptions exposes the current option state for tests and callers.
func (e *CodeEditor) FindOptions() (caseSensitive, wholeWord, regex bool) {
	return e.findCaseSensitive, e.findWholeWord, e.findRegex
}

func findWordAt(line string, at, end int) bool {
	if at > 0 && unicode.IsLetter(rune(line[at-1])) {
		return false
	}
	if end < len(line) && unicode.IsLetter(rune(line[end])) {
		return false
	}
	return true
}

// regexFindRanges is kept here so the find bar can switch engines without a
// second scan path in the UI.
func regexFindRanges(lines []string, pattern string, caseSensitive bool) []editorRange {
	flags := ""
	if !caseSensitive {
		flags = "(?i)"
	}
	re, err := regexp.Compile(flags + pattern)
	if err != nil {
		return nil
	}
	var out []editorRange
	for li, line := range lines {
		for _, loc := range re.FindAllStringIndex(line, -1) {
			out = append(out, editorRange{startLine: li, startCol: loc[0], endLine: li, endCol: loc[1]})
		}
	}
	return out
}

func isWordBoundary(s string, at, end int) bool {
	if at > 0 && isWordChar(rune(s[at-1])) {
		return false
	}
	if end < len(s) && isWordChar(rune(s[end])) {
		return false
	}
	return true
}

func isWordChar(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

var _ = platform.KeySlash

func ensureCursor(e *CodeEditor) {
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
}

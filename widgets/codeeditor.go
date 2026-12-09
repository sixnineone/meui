package widgets

// A lean, synchronous code editor. The old implementation carried folding,
// minimaps, completion popups, inline widgets and several timers; merely
// switching tabs kept those timers repainting the window. This one stores
// lines, paints the visible viewport, and only tokenizes the lines it draws.

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/pathop"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// CodeEditor is a plain text editor with a gutter and lightweight syntax
// colouring. It has no animation timers: an idle editor costs no frames.
type Diagnostic struct {
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	EndLine  int    `json:"endLine"`
	EndCol   int    `json:"endCol"`
	Severity int    `json:"severity"`
	Message  string `json:"message"`
	Source   string `json:"source"`
}

type CompletionItem struct {
	Label      string
	Kind       int
	Detail     string
	InsertText string
}

type ParameterHint struct {
	Label         string
	Documentation string
	ActiveParam   int
	StartLine     int
	StartCol      int
	EndLine       int
	EndCol        int
}

type CodeEditor struct {
	meui.BaseWidget
	*EditorTheme

	Language        string
	FilePath        string
	ReadOnly        bool
	WordWrap        bool
	ShowLineNumbers bool
	ShowMinimap     bool
	FontSize        float32
	SyntaxTheme     *SyntaxTheme

	OnTextChanged   func(string)
	OnCursorChanged func(line, col int)
	OnSave          func(string)
	OnScroll        func(fraction float32)

	lines         []string
	cursorLine    int
	cursorCol     int
	selAnchorLine int
	selAnchorCol  int
	selActive     bool
	dragging      bool
	extraCursors  []editorCursor
	minimapDrag   bool
	foldRanges    []foldRange
	folded        map[int]bool
	foldDirty     bool

	undoStack    []editorSnapshot
	redoStack    []editorSnapshot
	lastEditKind string
	lastEditAt   time.Time

	paletteActive   bool
	paletteQuery    string
	paletteIndex    int
	paletteCommands []paletteCommand

	composing   bool
	compBase    editorSnapshot
	compBaseSet bool
	compStart   int

	findActive        bool
	findReplace       bool
	findGoto          bool
	findQuery         string
	findReplacement   string
	findGotoText      string
	findField         int
	findRanges        []editorRange
	findIndex         int
	findCaseSensitive bool
	findWholeWord     bool
	findRegex         bool

	bracketA, bracketB int

	font    graphics.Font
	lineH   float32
	gutterW float32
	host    *ScrollbarHost
}

func NewCodeEditor() *CodeEditor {
	e := &CodeEditor{
		BaseWidget:      *meui.NewBaseWidget(),
		EditorTheme:     GlobalEditorTheme,
		Language:        "text",
		ShowLineNumbers: true,
		FontSize:        13,
		SyntaxTheme:     GlobalSyntaxTheme,
		lines:           []string{""},
	}
	e.SetTabIndex(0)
	e.host = NewScrollbarHost()
	e.host.ShowH = false
	e.host.SetOwner(e)
	e.host.SetOnChange(func() {
		e.MarkForRedraw()
		if e.OnScroll != nil {
			e.OnScroll(e.ScrollProgress())
		}
	})
	return e
}

// ScrollProgress is the vertical scroll position in [0,1].
func (e *CodeEditor) ScrollProgress() float32 {
	if e.host == nil {
		return 0
	}
	_, maxY := e.host.ScrollMax()
	if maxY <= 0 {
		return 0
	}
	_, y := e.host.Offsets()
	return y / maxY
}

// SetScrollProgress scrolls to a fraction of the vertical range.
func (e *CodeEditor) SetScrollProgress(f float32) {
	if e.host == nil {
		return
	}
	_, maxY := e.host.ScrollMax()
	if maxY <= 0 {
		return
	}
	e.host.SetOffsets(0, f*maxY)
	e.MarkForRedraw()
}

// ScrollOffset exposes the vertical scrollbar position for tests and hosts.
func (e *CodeEditor) ScrollOffset() float32 {
	if e.host == nil {
		return 0
	}
	_, y := e.host.Offsets()
	return y
}

func (e *CodeEditor) SetText(text string) *CodeEditor {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	e.lines = strings.Split(text, "\n")
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	// Tabs have no glyph in the editor face and render as tofu. Expand them
	// at load time so painting, cursor motion and hit-testing all use the same
	// character columns. Four-space tab stops are the editor default.
	for i := range e.lines {
		e.lines[i] = expandEditorTabs(e.lines[i], e.tabWidth())
	}
	e.cursorLine, e.cursorCol = 0, 0
	e.collapseSelection()
	e.clearExtraCursors()
	e.resetHistory()
	e.findRanges = nil
	e.findIndex = -1
	if e.host != nil {
		e.host.SetOffsets(0, 0)
	}
	e.MarkForRedraw()
	e.emitText()
	e.emitCursor()
	return e
}

func (e *CodeEditor) Text() string { return strings.Join(e.lines, "\n") }

func (e *CodeEditor) tabWidth() int {
	if e.EditorTheme != nil && e.EditorTheme.TabWidth > 0 {
		return e.EditorTheme.TabWidth
	}
	return 4
}

func expandEditorTabs(line string, width int) string {
	if width < 1 {
		width = 4
	}
	if !strings.ContainsRune(line, '\t') {
		return line
	}
	var b strings.Builder
	col := 0
	for _, r := range line {
		if r == '\t' {
			n := width - col%width
			b.WriteString(strings.Repeat(" ", n))
			col += n
			continue
		}
		b.WriteRune(r)
		col++
	}
	return b.String()
}

func (e *CodeEditor) SetLanguage(lang string) *CodeEditor {
	e.Language = strings.ToLower(lang)
	e.MarkForRedraw()
	return e
}

func (e *CodeEditor) SetSyntaxTheme(st *SyntaxTheme) *CodeEditor {
	e.SyntaxTheme = st
	e.MarkForRedraw()
	return e
}

func (e *CodeEditor) SetFilePath(path string) {
	e.FilePath = path
	if data, err := readTextResource(path); err == nil {
		e.SetText(string(data))
	}
	e.SetLanguage(strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), "."))
}

func (e *CodeEditor) LineCount() int { return len(e.lines) }

func (e *CodeEditor) GetLine(line int) string {
	if line < 0 || line >= len(e.lines) {
		return ""
	}
	return e.lines[line]
}

func (e *CodeEditor) offsetToLineCol(offset int) (int, int) {
	if offset < 0 {
		offset = 0
	}
	for i := range e.lines {
		n := len(e.lines[i])
		if offset <= n {
			return i, offset
		}
		offset -= n + 1
	}
	return len(e.lines) - 1, len(e.lines[len(e.lines)-1])
}

func (e *CodeEditor) lineColToOffset(line, col int) int {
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
	n := col
	for i := 0; i < line; i++ {
		n += len(e.lines[i]) + 1
	}
	return n
}

func (e *CodeEditor) CursorOffset() int {
	n := 0
	for i := 0; i < e.cursorLine && i < len(e.lines); i++ {
		n += len(e.lines[i]) + 1
	}
	return n + e.cursorCol
}

func (e *CodeEditor) SetCursor(line, col int) {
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
	col = snapRuneCol(e.lines[line], col)
	e.cursorLine, e.cursorCol = line, col
	e.collapseSelection()
	e.clearExtraCursors()
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
}

func (e *CodeEditor) resolveFont() graphics.Font {
	if e.EditorTheme != nil && e.EditorTheme.Font != nil {
		return e.EditorTheme.Font
	}
	if theme.DefaultTheme != nil && theme.DefaultTheme.BaseFont != nil {
		return theme.DefaultTheme.BaseFont
	}
	return graphics.SystemFont
}

func (e *CodeEditor) metrics() (graphics.Font, float32, float32) {
	f := e.resolveFont()
	if e.FontSize > 0 && f.Size() != e.FontSize {
		if face := f.Face(); face != nil {
			f = face.Font(e.FontSize)
		}
	}
	lh := f.LineHeight() * 1.35
	if lh < f.LineHeight()+2 {
		lh = f.LineHeight() + 2
	}
	gutter := float32(0)
	if e.ShowLineNumbers {
		gutter = f.SimpleWidth(fmt.Sprintf("%d", len(e.lines))) + 20
		if gutter < 36 {
			gutter = 36
		}
	}
	return f, lh, gutter
}

func (e *CodeEditor) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !e.Visible() || rect.Width <= 2 || rect.Height <= 2 {
		return
	}
	if e.WordWrap {
		e.paintWrapped(canvas, rect)
		return
	}
	f, lh, gutter := e.metrics()
	e.font, e.lineH, e.gutterW = f, lh, gutter
	ed := e.EditorTheme
	if ed == nil {
		ed = DefaultEditorTheme()
	}
	if e.host == nil {
		e.host = NewScrollbarHost()
		e.host.ShowH = false
		e.host.SetOwner(e)
	}
	e.host.ScrollAmount = lh * 3
	total := float32(len(e.lines)) * lh
	vis := e.visibleLines()
	total = float32(len(vis)) * lh
	e.host.SetExtents(rect.Width, total, rect.Width, rect.Height)
	e.host.LayoutBars(rect.Width, rect.Height)
	_, sy := e.host.Offsets()
	barW := float32(0)
	if e.host.VisibleV() {
		barW = e.host.BarSize
	}
	mapW := float32(0)
	if e.ShowMinimap {
		mapW = 64
		if rect.Width < 240 {
			mapW = 0
		}
	}
	contentW := rect.Width - barW - mapW
	if contentW < 1 {
		contentW = rect.Width
	}

	bg := graphics.NewPaint()
	bg.SetColor(ed.Background)
	canvas.DrawRect(rect, bg)
	canvas.Save()
	canvas.ClipRect(graphics.NewRect(rect.X, rect.Y, contentW, rect.Height), pathop.Intersect, false)

	if gutter > 0 {
		gp := graphics.NewPaint()
		gp.SetColor(ed.GutterBackground)
		canvas.DrawRect(graphics.NewRect(rect.X, rect.Y, gutter, rect.Height), gp)
		border := graphics.NewPaint()
		border.SetColor(ed.GutterBorder)
		canvas.DrawLine(rect.X+gutter-1, rect.Y, rect.X+gutter-1, rect.Y+rect.Height, border)
	}

	start := int(sy / lh)
	if start < 0 {
		start = 0
	}
	if start > len(vis)-1 {
		start = max(0, len(vis)-1)
	}
	offset := sy - float32(start)*lh
	visible := int(rect.Height/lh) + 2
	textX := rect.X + gutter + 8
	cursorRow := e.visibleRowOf(e.cursorLine)
	for ri := start; ri < len(vis) && ri < start+visible; ri++ {
		i := vis[ri]
		y := rect.Y + float32(ri-start)*lh - offset
		e.paintFoldMarker(canvas, i, y, lh, gutter, ed)
		if i == e.cursorLine && e.Focused() {
			cp := graphics.NewPaint()
			cp.SetColor(ed.CurrentLine)
			canvas.DrawRect(graphics.NewRect(rect.X+gutter, y, contentW-gutter, lh), cp)
		}
		e.paintIndentGuides(canvas, e.lines[i], y, textX, lh, f, ed)
		e.paintLineDecorations(canvas, rect, i, y, textX, f, lh, ed)
		if gutter > 0 {
			num := fmt.Sprintf("%d", i+1)
			np := graphics.NewPaint()
			if i == e.cursorLine {
				np.SetColor(ed.LineNumberActive)
			} else {
				np.SetColor(ed.GutterText)
			}
			nt := graphics.NewText(num, &graphics.TextDecoration{Font: f, OnBackgroundInk: np.Color()})
			nt.Draw(canvas, rect.X+gutter-8-nt.Width(), y+(lh-f.LineHeight())/2+f.Baseline())
		}
		e.paintRuns(canvas, e.lines[i], textX, y+(lh-f.LineHeight())/2+f.Baseline(), f, ed)
	}

	if e.Focused() {
		carets := []editorCursor{{line: e.cursorLine, col: e.cursorCol}}
		carets = append(carets, e.extraCursors...)
		for _, c := range carets {
			row := e.visibleRowOf(c.line)
			if row < start || row >= start+visible {
				continue
			}
			x := textX + f.SimpleWidth(e.linePrefix(c.line, c.col))
			y := rect.Y + float32(row)*lh - sy
			cur := graphics.NewPaint()
			cur.SetColor(ed.Cursor)
			canvas.DrawRect(graphics.NewRect(x, y+2, 1.5, lh-4), cur)
		}
	}
	_ = cursorRow
	canvas.Restore()
	if e.ShowMinimap && mapW > 0 {
		e.paintMinimap(canvas, rect, contentW, mapW, ed, sy, lh)
	}
	e.paintFindBar(canvas, rect, f, lh, ed)
	e.paintPalette(canvas, rect, f, lh, ed)
	e.host.PaintBars(canvas)
}

func (e *CodeEditor) paintRuns(canvas *graphics.Canvas, line string, x, baseline float32, f graphics.Font, ed *EditorTheme) {
	for _, run := range e.highlight(line) {
		p := graphics.NewPaint()
		p.SetColor(run.style.Color)
		t := graphics.NewText(run.text, &graphics.TextDecoration{Font: f, OnBackgroundInk: p.Color()})
		t.Draw(canvas, x, baseline)
		x += f.SimpleWidth(run.text)
	}
}

type editorRun struct {
	text  string
	style SyntaxTokenStyle
}

func (e *CodeEditor) highlight(line string) []editorRun {
	return highlightLine(line, e.Language, e.SyntaxTheme)
}

func highlightLine(line, language string, syntax *SyntaxTheme) []editorRun {
	st := syntax
	if st == nil {
		st = DefaultSyntaxTheme()
	}
	def := st.Default
	var out []editorRun
	add := func(s string, style SyntaxTokenStyle) {
		if s == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].style == style {
			out[n-1].text += s
			return
		}
		out = append(out, editorRun{s, style})
	}
	isMarkdown := language == "markdown" || language == "md"
	i := 0
	for i < len(line) {
		// Markdown structural markers at the start of a line.
		if isMarkdown && i == 0 {
			if strings.HasPrefix(line, "#") {
				return []editorRun{{line, st.MarkdownHeading}}
			}
			if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
				add(line[:2], st.MarkdownList)
				i = 2
				continue
			}
		}
		if strings.HasPrefix(line[i:], "//") || (isMarkdown && i == 0 && strings.HasPrefix(line, "# ")) {
			add(line[i:], st.Comment)
			break
		}
		if line[i] == '"' || line[i] == '\'' || line[i] == '`' {
			q := line[i]
			j := i + 1
			for j < len(line) {
				if line[j] == '\\' {
					j += 2
					continue
				}
				if line[j] == q {
					j++
					break
				}
				j++
			}
			if j > len(line) {
				j = len(line)
			}
			add(line[i:j], st.String)
			i = j
			continue
		}
		if isLetter(line[i]) {
			j := i + 1
			for j < len(line) && (isLetter(line[j]) || isDigit(line[j]) || line[j] == '_') {
				j++
			}
			word := line[i:j]
			style := def
			if isKeyword(word) {
				style = st.Keyword
			} else if isTypeWord(word) {
				style = st.Type
			}
			add(word, style)
			i = j
			continue
		}
		if isDigit(line[i]) {
			j := i + 1
			for j < len(line) && (isDigit(line[j]) || line[j] == '.' || line[j] == 'x' || (line[j] >= 'a' && line[j] <= 'f')) {
				j++
			}
			add(line[i:j], st.Number)
			i = j
			continue
		}
		j := i + 1
		for j < len(line) && !isLetter(line[j]) && !isDigit(line[j]) && line[j] != '"' && line[j] != '\'' && line[j] != '`' && !strings.HasPrefix(line[j:], "//") {
			j++
		}
		add(line[i:j], def)
		i = j
	}
	if len(out) == 0 {
		out = []editorRun{{"", def}}
	}
	return out
}

func isLetter(b byte) bool { return b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b == '_' }
func isDigit(b byte) bool  { return b >= '0' && b <= '9' }

func isKeyword(w string) bool {
	switch w {
	case "func", "return", "if", "else", "for", "range", "switch", "case", "default", "break", "continue", "var", "let", "const", "type", "struct", "interface", "map", "chan", "go", "defer", "package", "import", "select", "nil", "true", "false":
		return true
	}
	return false
}

func isTypeWord(w string) bool {
	switch w {
	case "string", "int", "int64", "uint", "uint64", "float32", "float64", "bool", "byte", "rune", "error", "any":
		return true
	}
	return false
}

func (e *CodeEditor) linePrefix(line, col int) string {
	if line < 0 || line >= len(e.lines) || col <= 0 {
		return ""
	}
	if col > len(e.lines[line]) {
		col = len(e.lines[line])
	}
	return e.lines[line][:col]
}

func (e *CodeEditor) ensureCursorVisible() {
	if e.ensureWrappedCursorVisible() {
		return
	}
	if e.hiddenLine(e.cursorLine) {
		for start, on := range e.folded {
			if !on {
				continue
			}
			if r, ok := e.foldAt(start); ok && e.cursorLine > r.start && e.cursorLine <= r.end {
				e.folded[start] = false
			}
		}
	}
	if e.host == nil {
		return
	}
	_, lh, _ := e.metrics()
	h := e.FrameRect().Height
	if h <= 0 || lh <= 0 {
		return
	}
	_, sy := e.host.Offsets()
	top := float32(e.cursorLine) * lh
	bottom := top + lh
	if top < sy {
		sy = top
	}
	if bottom > sy+h {
		sy = bottom - h
	}
	if sy < 0 {
		sy = 0
	}
	e.host.SetOffsets(0, sy)
}

func (e *CodeEditor) emitText() {
	e.foldDirty = true
	if e.OnTextChanged != nil {
		e.OnTextChanged(e.Text())
	}
}

func (e *CodeEditor) emitCursor() {
	if e.OnCursorChanged != nil {
		e.OnCursorChanged(e.cursorLine, e.cursorCol)
	}
}

func (e *CodeEditor) insert(s string) {
	if e.ReadOnly {
		return
	}
	e.pushUndo("type")
	e.deleteSelectionRaw()
	line := e.lines[e.cursorLine]
	if e.cursorCol > len(line) {
		e.cursorCol = len(line)
	}
	e.lines[e.cursorLine] = line[:e.cursorCol] + s + line[e.cursorCol:]
	e.cursorCol += len(s)
	e.collapseSelection()
	e.MarkForRedraw()
	e.emitText()
	e.emitCursor()
}

func (e *CodeEditor) newline() {
	if e.ReadOnly {
		return
	}
	e.pushUndo("newline")
	e.deleteSelectionRaw()
	line := e.lines[e.cursorLine]
	col := min(e.cursorCol, len(line))
	left, right := line[:col], line[col:]
	indent := e.autoIndent()
	e.lines[e.cursorLine] = left
	e.lines = append(e.lines, "")
	copy(e.lines[e.cursorLine+2:], e.lines[e.cursorLine+1:])
	e.lines[e.cursorLine+1] = indent + right
	e.cursorLine++
	e.cursorCol = len(indent)
	e.collapseSelection()
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitText()
	e.emitCursor()
}

func (e *CodeEditor) backspace() {
	if e.ReadOnly {
		return
	}
	if len(e.extraCursors) > 0 {
		e.multiBackspace()
		return
	}
	if e.backspacePair() {
		ensureCursor(e)
		return
	}
	if e.selActive {
		e.deleteSelection()
		e.ensureCursorVisible()
		return
	}
	e.pushUndo("delete")
	if e.cursorCol > 0 {
		line := e.lines[e.cursorLine]
		start := prevRuneCol(line, e.cursorCol)
		e.lines[e.cursorLine] = line[:start] + line[e.cursorCol:]
		e.cursorCol = start
	} else if e.cursorLine > 0 {
		prev := e.lines[e.cursorLine-1]
		cur := e.lines[e.cursorLine]
		e.lines[e.cursorLine-1] = prev + cur
		e.lines = append(e.lines[:e.cursorLine], e.lines[e.cursorLine+1:]...)
		e.cursorLine--
		e.cursorCol = len(prev)
	}
	e.MarkForRedraw()
	e.emitText()
	e.emitCursor()
}

// OnCharacter is the Window's printable-text entry point (OnChar is the
// editor's own lower-level handler used by tests and key repeat).
func (e *CodeEditor) OnCharacter(r rune) {
	if e.paletteChar(r) {
		return
	}
	if e.handleFindChar(r) {
		return
	}
	if len(e.extraCursors) > 0 {
		e.multiReplace(string(r))
		return
	}
	if e.autoPair(r) {
		return
	}
	e.OnChar(r)
}

func (e *CodeEditor) OnChar(r rune) bool {
	if !e.Focused() {
		return false
	}
	if r == '\n' {
		if len(e.extraCursors) > 0 {
			e.multiReplace("\n")
			return true
		}
		e.newline()
		return true
	}
	if r < 32 {
		return false
	}
	e.insert(string(r))
	return true
}

func (e *CodeEditor) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	if !e.Enabled() {
		return false
	}
	if e.paletteActive {
		if e.paletteKey(key, mod) {
			return true
		}
	}
	if e.findActive || e.findGoto {
		if e.handleFindKey(key, mod) {
			return true
		}
	}
	ctrl := mod.ControlDown()
	shift := mod.ShiftDown()
	if ctrl {
		switch key {
		case platform.KeyA:
			e.SelectAll()
			return true
		case platform.KeyC:
			return e.copyMultiple()
		case platform.KeyX:
			return e.Cut()
		case platform.KeyV:
			return e.Paste()
		case platform.KeyZ:
			if shift {
				return e.Redo()
			}
			return e.Undo()
		case platform.KeyY:
			return e.Redo()
		case platform.KeyS:
			if e.OnSave != nil {
				e.OnSave(e.Text())
			}
			return true
		case platform.KeyF:
			e.OpenFind(false)
			return true
		case platform.KeyP:
			if shift {
				e.OpenCommandPalette()
				return true
			}
		case platform.KeyH:
			e.OpenFind(true)
			return true
		case platform.KeyG:
			e.OpenGoto()
			return true
		case platform.KeySlash:
			e.ToggleComment()
			return true
		case platform.KeyD:
			if shift {
				e.DuplicateLines()
				return true
			}
			e.AddNextOccurrence()
			return true
		case platform.KeyDown:
			if mod.AltDown() {
				e.AddCursorBelow()
				return true
			}
		case platform.KeyK:
			if shift {
				e.DeleteLines()
				return true
			}
		case platform.KeyReturn, platform.KeyNumPadEnter:
			e.InsertLineBelow()
			return true
		case platform.KeyHome:
			e.moveCursor(0, 0, shift)
			return true
		case platform.KeyEnd:
			e.moveCursor(len(e.lines)-1, len(e.lines[len(e.lines)-1]), shift)
			return true
		case platform.KeyLeft:
			l, c := e.wordLeft()
			e.moveCursor(l, c, shift)
			return true
		case platform.KeyRight:
			l, c := e.wordRight()
			e.moveCursor(l, c, shift)
			return true
		}
	}

	if mod.AltDown() || mod.OptionDown() {
		if key == platform.KeyUp {
			e.MoveLines(true)
			return true
		}
		if key == platform.KeyDown {
			e.MoveLines(false)
			return true
		}
		if e.findActive {
			switch key {
			case platform.KeyC:
				e.toggleFindOption("case")
				return true
			case platform.KeyW:
				e.toggleFindOption("word")
				return true
			case platform.KeyR:
				e.toggleFindOption("regex")
				return true
			}
		}
	}
	line := e.lines[e.cursorLine]
	switch key {
	case platform.KeyUp:
		if e.cursorLine > 0 {
			e.moveCursor(e.cursorLine-1, e.cursorCol, shift)
		}
	case platform.KeyDown:
		if e.cursorLine < len(e.lines)-1 {
			e.moveCursor(e.cursorLine+1, e.cursorCol, shift)
		}
	case platform.KeyLeft:
		if e.cursorCol > 0 {
			e.moveCursor(e.cursorLine, prevRuneCol(line, e.cursorCol), shift)
		} else if e.cursorLine > 0 {
			e.moveCursor(e.cursorLine-1, len(e.lines[e.cursorLine-1]), shift)
		}
	case platform.KeyRight:
		if e.cursorCol < len(line) {
			e.moveCursor(e.cursorLine, nextRuneCol(line, e.cursorCol), shift)
		} else if e.cursorLine < len(e.lines)-1 {
			e.moveCursor(e.cursorLine+1, 0, shift)
		}
	case platform.KeyHome:
		col := 0
		if leading := len(e.leadingWhitespace(line)); e.cursorCol > leading {
			col = leading
		}
		e.moveCursor(e.cursorLine, col, shift)
	case platform.KeyEnd:
		e.moveCursor(e.cursorLine, len(line), shift)
	case platform.KeyPageUp:
		_, lh, _ := e.metrics()
		step := max(1, int(e.FrameRect().Height/lh)-2)
		e.moveCursor(max(0, e.cursorLine-step), e.cursorCol, shift)
	case platform.KeyPageDown:
		_, lh, _ := e.metrics()
		step := max(1, int(e.FrameRect().Height/lh)-2)
		e.moveCursor(min(len(e.lines)-1, e.cursorLine+step), e.cursorCol, shift)
	case platform.KeyBackspace:
		e.backspace()
	case platform.KeyDelete:
		if !e.ReadOnly {
			if e.selActive {
				e.deleteSelection()
				break
			}
			e.pushUndo("delete")
			if e.cursorCol < len(e.lines[e.cursorLine]) {
				l := e.lines[e.cursorLine]
				e.lines[e.cursorLine] = l[:e.cursorCol] + l[nextRuneCol(l, e.cursorCol):]
			} else if e.cursorLine < len(e.lines)-1 {
				e.lines[e.cursorLine] += e.lines[e.cursorLine+1]
				e.lines = append(e.lines[:e.cursorLine+1], e.lines[e.cursorLine+2:]...)
			}
			e.emitText()
		}
	case platform.KeyReturn, platform.KeyNumPadEnter:
		e.newline()
	case platform.KeyTab:
		if e.selActive || shift {
			e.indentSelection(shift)
		} else {
			n := e.indentWidth() - e.cursorCol%e.indentWidth()
			e.insert(strings.Repeat(" ", n))
		}
	case platform.KeyEscape:
		if e.findActive || e.findGoto {
			e.CloseFind()
			return true
		}
		if len(e.extraCursors) > 0 {
			e.clearExtraCursors()
			e.MarkForRedraw()
			return true
		}
		return false
	default:
		return false
	}
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
	return true
}

func (e *CodeEditor) lineColAt(x, y float32) (int, int) {
	if e.WordWrap {
		return e.wrappedLineColAt(x, y)
	}
	f, lh, gutter := e.metrics()
	_, sy := float32(0), float32(0)
	if e.host != nil {
		_, sy = e.host.Offsets()
	}
	vis := e.visibleLines()
	row := int((y + sy) / lh)
	if row < 0 {
		row = 0
	}
	if row >= len(vis) {
		row = len(vis) - 1
	}
	if row < 0 {
		return 0, 0
	}
	line := vis[row]
	col := 0
	if x > gutter+8 {
		target := x - gutter - 8
		for col < len(e.lines[line]) {
			next := nextRuneCol(e.lines[line], col)
			w := f.SimpleWidth(e.lines[line][:next])
			if w >= target {
				break
			}
			col = next
		}
	}
	return line, col
}

func (e *CodeEditor) OnMouseDown(x, y float32, button int) bool {
	if !e.Enabled() || button != 0 {
		return false
	}
	r := e.FrameRect()
	if e.host != nil && e.host.HandleMouseDown(r.Width, r.Height, x, y, button) {
		e.MarkForRedraw()
		return true
	}
	if e.ShowMinimap && r.Width >= 240 {
		mapX := r.Width - mapWFor(r.Width)
		if x >= mapX {
			e.minimapDrag = true
			e.scrollToMinimap(y, r.Height)
			return true
		}
	}
	e.SetFocused(true)
	e.clearExtraCursors()
	e.paletteActive = false
	line, col := e.lineColAt(x, y)
	if x < e.gutterW {
		if e.ToggleFold(line) {
			return true
		}
	}
	e.cursorLine, e.cursorCol = line, col
	e.setSelection(line, col, false)
	e.dragging = true
	e.lastEditKind = ""
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitCursor()
	return true
}

func (e *CodeEditor) OnMouseUp(x, y float32, button int) bool {
	e.dragging = false
	e.minimapDrag = false
	if e.host != nil {
		e.host.HandleMouseUp(x, y, button)
		e.MarkForRedraw()
	}
	return false
}

func (e *CodeEditor) OnMouseMove(x, y float32) {
	if e.minimapDrag {
		e.scrollToMinimap(y, e.FrameRect().Height)
		return
	}
	if e.dragging {
		line, col := e.lineColAt(x, y)
		if line != e.cursorLine || col != e.cursorCol {
			e.cursorLine, e.cursorCol = line, col
			e.selActive = e.cursorLine != e.selAnchorLine || e.cursorCol != e.selAnchorCol
			e.ensureCursorVisible()
			e.MarkForRedraw()
			e.emitCursor()
		}
	}
	if e.host != nil {
		e.host.UpdateHover(x, y)
		e.host.HandleMouseMove(x, y)
	}
}

func (e *CodeEditor) OnMouseWheel(x, y, dx, dy float32) bool {
	if !e.Enabled() || dy == 0 {
		return false
	}
	if e.host == nil || !e.host.HandleWheel(dx, dy) {
		return false
	}
	e.MarkForRedraw()
	return true
}

func (e *CodeEditor) Focusable() bool { return e.Enabled() }

func (e *CodeEditor) SetBoundProperty(name string, value interface{}) {
	switch name {
	case "text":
		if s, ok := value.(string); ok {
			e.SetText(s)
		}
	case "filePath":
		if s, ok := value.(string); ok {
			e.SetFilePath(s)
		}
	case "showMinimap":
		if b, ok := value.(bool); ok {
			e.ShowMinimap = b
			e.MarkForRedraw()
		}
	case "wordWrap":
		if b, ok := value.(bool); ok {
			e.SetWordWrap(b)
		}
	case "language":
		if s, ok := value.(string); ok {
			e.SetLanguage(s)
		}
	case "readOnly":
		if b, ok := value.(bool); ok {
			e.ReadOnly = b
		}
	case "fontSize":
		if f, ok := value.(float64); ok {
			e.FontSize = float32(f)
			e.MarkForRedraw()
		}
	case "showLineNumbers":
		if b, ok := value.(bool); ok {
			e.ShowLineNumbers = b
			e.MarkForRedraw()
		}
	}
}

func (e *CodeEditor) AccessibilityNode() platform.AccessibilityNode {
	n := e.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "textbox"
	}
	if n.Value == "" {
		n.Value = e.Text()
	}
	n.Focusable = true
	return n
}

func (e *CodeEditor) Dispose() {
	e.OnTextChanged = nil
	e.OnCursorChanged = nil
	e.BaseWidget.Dispose()
}

// WantsTextInput tells the platform this focused editor needs the soft keyboard.
func (e *CodeEditor) WantsTextInput() bool { return e.Enabled() && !e.ReadOnly }

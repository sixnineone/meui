package widgets

// A lean, synchronous code editor. The old implementation carried folding,
// minimaps, completion popups, inline widgets and several timers; merely
// switching tabs kept those timers repainting the window. This one stores
// lines, paints the visible viewport, and only tokenizes the lines it draws.

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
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
	FontSize        float32
	SyntaxTheme     *SyntaxTheme

	OnTextChanged   func(string)
	OnCursorChanged func(line, col int)
	OnSave          func(string)

	lines      []string
	cursorLine int
	cursorCol  int
	scrollLine int
	font       graphics.Font
	lineH      float32
	gutterW    float32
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
	return e
}

func (e *CodeEditor) SetText(text string) *CodeEditor {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	e.lines = strings.Split(text, "\n")
	if len(e.lines) == 0 {
		e.lines = []string{""}
	}
	e.cursorLine, e.cursorCol, e.scrollLine = 0, 0, 0
	e.MarkForRedraw()
	e.emitText()
	e.emitCursor()
	return e
}

func (e *CodeEditor) Text() string { return strings.Join(e.lines, "\n") }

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
	e.cursorLine, e.cursorCol = line, col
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
	f, lh, gutter := e.metrics()
	e.font, e.lineH, e.gutterW = f, lh, gutter
	ed := e.EditorTheme
	if ed == nil {
		ed = DefaultEditorTheme()
	}

	bg := graphics.NewPaint()
	bg.SetColor(ed.Background)
	canvas.DrawRect(rect, bg)
	if gutter > 0 {
		gp := graphics.NewPaint()
		gp.SetColor(ed.GutterBackground)
		canvas.DrawRect(graphics.NewRect(rect.X, rect.Y, gutter, rect.Height), gp)
		border := graphics.NewPaint()
		border.SetColor(ed.GutterBorder)
		canvas.DrawLine(rect.X+gutter-1, rect.Y, rect.X+gutter-1, rect.Y+rect.Height, border)
	}

	visible := int(rect.Height/lh) + 2
	start := e.scrollLine
	if start < 0 {
		start = 0
	}
	if start > len(e.lines)-1 {
		start = max(0, len(e.lines)-1)
	}
	textX := rect.X + gutter + 8
	for i := start; i < len(e.lines) && i < start+visible; i++ {
		y := rect.Y + float32(i-start)*lh
		if i == e.cursorLine && e.Focused() {
			cp := graphics.NewPaint()
			cp.SetColor(ed.CurrentLine)
			canvas.DrawRect(graphics.NewRect(rect.X+gutter, y, rect.Width-gutter, lh), cp)
		}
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
		x := textX + f.SimpleWidth(e.linePrefix(e.cursorLine, e.cursorCol))
		y := rect.Y + float32(e.cursorLine-start)*lh
		cur := graphics.NewPaint()
		cur.SetColor(ed.Cursor)
		canvas.DrawRect(graphics.NewRect(x, y+2, 1.5, lh-4), cur)
	}

	// Thin scroll indicator; no scrollbar object or timer is needed.
	total := float32(len(e.lines)) * lh
	if total > rect.Height && total > 0 {
		track := graphics.NewPaint()
		track.SetColor(ed.GutterBorder)
		canvas.DrawRect(graphics.NewRect(rect.X+rect.Width-3, rect.Y, 3, rect.Height), track)
		frac := float32(e.scrollLine) * lh / total
		thumbH := rect.Height * rect.Height / total
		if thumbH < 18 {
			thumbH = 18
		}
		if thumbH > rect.Height {
			thumbH = rect.Height
		}
		thumb := graphics.NewPaint()
		thumb.SetColor(ed.GutterText)
		canvas.DrawRect(graphics.NewRect(rect.X+rect.Width-5, rect.Y+frac*rect.Height, 5, thumbH), thumb)
	}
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
	st := e.SyntaxTheme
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
	isMarkdown := e.Language == "markdown" || e.Language == "md"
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
	_, lh, _ := e.metrics()
	h := e.FrameRect().Height
	if h <= 0 || lh <= 0 {
		return
	}
	visible := int(h/lh) - 1
	if visible < 1 {
		visible = 1
	}
	if e.cursorLine < e.scrollLine {
		e.scrollLine = e.cursorLine
	}
	if e.cursorLine >= e.scrollLine+visible {
		e.scrollLine = e.cursorLine - visible + 1
	}
	if e.scrollLine < 0 {
		e.scrollLine = 0
	}
}

func (e *CodeEditor) emitText() {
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
	line := e.lines[e.cursorLine]
	if e.cursorCol > len(line) {
		e.cursorCol = len(line)
	}
	e.lines[e.cursorLine] = line[:e.cursorCol] + s + line[e.cursorCol:]
	e.cursorCol += len(s)
	e.MarkForRedraw()
	e.emitText()
	e.emitCursor()
}

func (e *CodeEditor) newline() {
	if e.ReadOnly {
		return
	}
	line := e.lines[e.cursorLine]
	col := min(e.cursorCol, len(line))
	left, right := line[:col], line[col:]
	e.lines[e.cursorLine] = left
	e.lines = append(e.lines, "")
	copy(e.lines[e.cursorLine+2:], e.lines[e.cursorLine+1:])
	e.lines[e.cursorLine+1] = right
	e.cursorLine++
	e.cursorCol = 0
	e.ensureCursorVisible()
	e.MarkForRedraw()
	e.emitText()
	e.emitCursor()
}

func (e *CodeEditor) backspace() {
	if e.ReadOnly {
		return
	}
	if e.cursorCol > 0 {
		line := e.lines[e.cursorLine]
		e.lines[e.cursorLine] = line[:e.cursorCol-1] + line[e.cursorCol:]
		e.cursorCol--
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

func (e *CodeEditor) OnChar(r rune) bool {
	if !e.Focused() {
		return false
	}
	if r == '\n' {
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
	line := e.lines[e.cursorLine]
	switch key {
	case platform.KeyUp:
		if e.cursorLine > 0 {
			e.cursorLine--
			if e.cursorCol > len(e.lines[e.cursorLine]) {
				e.cursorCol = len(e.lines[e.cursorLine])
			}
		} else {
			e.scrollLine = max(0, e.scrollLine-1)
		}
	case platform.KeyDown:
		if e.cursorLine < len(e.lines)-1 {
			e.cursorLine++
			if e.cursorCol > len(e.lines[e.cursorLine]) {
				e.cursorCol = len(e.lines[e.cursorLine])
			}
		} else {
			e.scrollLine = min(max(0, len(e.lines)-1), e.scrollLine+1)
		}
	case platform.KeyLeft:
		if e.cursorCol > 0 {
			e.cursorCol--
		} else if e.cursorLine > 0 {
			e.cursorLine--
			e.cursorCol = len(e.lines[e.cursorLine])
		}
	case platform.KeyRight:
		if e.cursorCol < len(line) {
			e.cursorCol++
		} else if e.cursorLine < len(e.lines)-1 {
			e.cursorLine++
			e.cursorCol = 0
		}
	case platform.KeyHome:
		e.cursorCol = 0
	case platform.KeyEnd:
		e.cursorCol = len(e.lines[e.cursorLine])
	case platform.KeyPageUp:
		_, lh, _ := e.metrics()
		step := max(1, int(e.FrameRect().Height/lh)-2)
		e.cursorLine = max(0, e.cursorLine-step)
		e.cursorCol = min(e.cursorCol, len(e.lines[e.cursorLine]))
	case platform.KeyPageDown:
		_, lh, _ := e.metrics()
		step := max(1, int(e.FrameRect().Height/lh)-2)
		e.cursorLine = min(len(e.lines)-1, e.cursorLine+step)
		e.cursorCol = min(e.cursorCol, len(e.lines[e.cursorLine]))
	case platform.KeyBackspace:
		e.backspace()
	case platform.KeyDelete:
		if !e.ReadOnly {
			if e.cursorCol < len(e.lines[e.cursorLine]) {
				l := e.lines[e.cursorLine]
				e.lines[e.cursorLine] = l[:e.cursorCol] + l[e.cursorCol+1:]
			} else if e.cursorLine < len(e.lines)-1 {
				e.lines[e.cursorLine] += e.lines[e.cursorLine+1]
				e.lines = append(e.lines[:e.cursorLine+1], e.lines[e.cursorLine+2:]...)
			}
			e.emitText()
		}
	case platform.KeyReturn, platform.KeyNumPadEnter:
		e.newline()
	case platform.KeyTab:
		e.insert("    ")
	case platform.KeyS:
		if mod.ControlDown() && e.OnSave != nil {
			e.OnSave(e.Text())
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

func (e *CodeEditor) OnMouseDown(x, y float32, button int) bool {
	if !e.Enabled() || button != 0 {
		return false
	}
	e.SetFocused(true)
	f, lh, gutter := e.metrics()
	line := e.scrollLine + int((y)/lh)
	if line < 0 {
		line = 0
	}
	if line >= len(e.lines) {
		line = len(e.lines) - 1
	}
	col := 0
	if x > gutter+8 {
		// Walk until the pointer falls inside the next rune.
		target := x - gutter - 8
		for col < len(e.lines[line]) {
			w := f.SimpleWidth(e.lines[line][:col+1])
			if w >= target {
				break
			}
			col++
		}
	}
	e.cursorLine, e.cursorCol = line, col
	e.MarkForRedraw()
	e.emitCursor()
	return true
}

func (e *CodeEditor) OnMouseWheel(x, y, dx, dy float32) bool {
	if !e.Enabled() || dy == 0 {
		return false
	}
	_, lh, _ := e.metrics()
	step := max(1, int(e.FrameRect().Height/lh)-2)
	if dy < 0 {
		e.scrollLine = min(max(0, len(e.lines)-1), e.scrollLine+step)
	} else {
		e.scrollLine = max(0, e.scrollLine-step)
	}
	e.ensureCursorVisible()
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
	case "wordWrap":
		if b, ok := value.(bool); ok {
			e.WordWrap = b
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

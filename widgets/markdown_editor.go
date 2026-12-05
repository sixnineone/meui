package widgets

// A lean two-pane markdown editor: the new CodeEditor as source, the new
// MarkdownView as preview, and the existing SplitView only for layout. No
// syncing timers, parse trees or embedded widgets are involved.

import (
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

type MarkdownEditorMode int

const (
	MarkdownSplit MarkdownEditorMode = iota
	MarkdownSourceOnly
	MarkdownPreviewOnly
)

type MarkdownEditor struct {
	meui.BaseContainer
	split   *SplitView
	source  *CodeEditor
	preview *MarkdownView
	outline *MarkdownOutline

	outlineVisible bool

	mode       MarkdownEditorMode
	splitRatio float32
	syncing    bool
	scrollSync bool

	OnTextChanged func(string)
}

func NewMarkdownEditor() *MarkdownEditor {
	m := &MarkdownEditor{
		BaseContainer: meui.BaseContainer{BaseWidget: *meui.NewBaseWidget()},
		splitRatio:    0.5,
	}
	m.source = NewCodeEditor()
	m.source.SetLanguage("markdown")
	m.source.OnTextChanged = func(text string) {
		if m.syncing {
			return
		}
		m.syncing = true
		m.preview.SetText(text)
		m.refreshOutline()
		m.syncing = false
		m.MarkForRedraw()
		if m.OnTextChanged != nil {
			m.OnTextChanged(text)
		}
	}
	m.preview = NewMarkdownView()
	m.source.OnScroll = func(f float32) {
		if m.scrollSync {
			return
		}
		m.scrollSync = true
		m.preview.SetScrollProgress(f)
		m.scrollSync = false
	}
	m.preview.OnScroll = func(f float32) {
		if m.scrollSync {
			return
		}
		m.scrollSync = true
		m.source.SetScrollProgress(f)
		m.scrollSync = false
	}
	m.outline = NewMarkdownOutline()
	m.outline.OnSelect = func(line int) {
		m.source.GoToLine(line + 1)
	}
	m.preview.OnTaskToggle = func(sourceLine int, done bool) {
		if sourceLine < 0 || sourceLine >= m.source.LineCount() {
			return
		}
		line := m.source.GetLine(sourceLine)
		marker := "[ ]"
		if done {
			marker = "[x]"
		}
		if idx := strings.Index(line, "[ ]"); idx >= 0 {
			line = line[:idx] + marker + line[idx+3:]
		} else if idx := strings.Index(strings.ToLower(line), "[x]"); idx >= 0 {
			line = line[:idx] + marker + line[idx+3:]
		}
		m.source.SetLine(sourceLine, line)
	}
	m.split = NewSplitView()
	m.split.SetPanels(m.source, m.preview)
	m.split.SetHandleSize(5)
	m.AddChild(m.split)
	m.AddChild(m.outline)
	m.applyMode()
	return m
}

func (m *MarkdownEditor) Source() *CodeEditor    { return m.source }
func (m *MarkdownEditor) Preview() *MarkdownView { return m.preview }
func (m *MarkdownEditor) Split() *SplitView      { return m.split }

func (m *MarkdownEditor) SetFrameRect(r graphics.Rect) {
	m.BaseWidget.SetFrameRect(r)
	m.layout()
}

func (m *MarkdownEditor) layout() {
	if m.split == nil {
		return
	}
	r := m.FrameRect()
	// Children use MarkdownEditor-local frames. Passing the parent-relative
	// FrameRect shifted every pane a second time.
	if m.outlineVisible && r.Width > 320 {
		m.outline.SetVisible(true)
		m.outline.SetFrameRect(graphics.NewRect(0, 0, 180, r.Height))
		m.split.SetFrameRect(graphics.NewRect(180, 0, r.Width-180, r.Height))
	} else {
		m.outline.SetVisible(false)
		m.split.SetFrameRect(graphics.NewRect(0, 0, r.Width, r.Height))
	}
	m.split.ValidateLayout()
	m.refreshOutline()
}

// SetOutlineVisible shows or hides the heading navigator.
func (m *MarkdownEditor) SetOutlineVisible(on bool) *MarkdownEditor {
	m.outlineVisible = on
	m.SetNeedsLayout()
	m.MarkForRedraw()
	return m
}

func (m *MarkdownEditor) OutlineVisible() bool { return m.outlineVisible }

func (m *MarkdownEditor) Outline() *MarkdownOutline { return m.outline }

func (m *MarkdownEditor) refreshOutline() {
	if m.preview == nil || m.outline == nil {
		return
	}
	w := m.preview.FrameRect().Width
	if w <= 0 {
		w = m.FrameRect().Width
	}
	if w <= 0 {
		return
	}
	m.preview.rebuild(w)
	m.outline.SetHeadings(m.preview.Headings())
}

func (m *MarkdownEditor) Paint(canvas *graphics.Canvas, r graphics.Rect) {
	if !m.Visible() {
		return
	}
	if m.NeedsLayout() {
		m.layout()
		m.ClearNeedsLayout()
	}
	if m.outlineVisible && m.outline != nil {
		or := m.outline.FrameRect()
		canvas.Save()
		canvas.Translate(or.X, or.Y)
		m.outline.Paint(canvas, graphics.NewRect(0, 0, or.Width, or.Height))
		canvas.Restore()
	}
	if m.split != nil {
		sr := m.split.FrameRect()
		canvas.Save()
		canvas.Translate(sr.X, sr.Y)
		m.split.Paint(canvas, graphics.NewRect(0, 0, sr.Width, sr.Height))
		canvas.Restore()
	}
}

func (m *MarkdownEditor) SetText(text string) *MarkdownEditor {
	m.syncing = true
	m.source.SetText(text)
	m.preview.SetText(text)
	m.syncing = false
	m.MarkForRedraw()
	return m
}

func (m *MarkdownEditor) Text() string { return m.source.Text() }

func (m *MarkdownEditor) SetMode(mode MarkdownEditorMode) *MarkdownEditor {
	m.mode = mode
	m.applyMode()
	m.MarkForRedraw()
	return m
}

func (m *MarkdownEditor) Mode() MarkdownEditorMode { return m.mode }

func (m *MarkdownEditor) applyMode() {
	if m.split == nil {
		return
	}
	src, prev := true, true
	switch m.mode {
	case MarkdownSourceOnly:
		prev = false
	case MarkdownPreviewOnly:
		src = false
	}
	m.source.SetVisible(src)
	m.preview.SetVisible(prev)
	if m.source != nil && m.preview != nil {
		if src && prev {
			m.split.SetSplitPosition(m.splitRatio)
		} else if src {
			m.split.SetSplitPosition(1)
		} else {
			m.split.SetSplitPosition(0)
		}
	}
	m.SetNeedsLayout()
}

func (m *MarkdownEditor) SetReadOnly(readOnly bool) *MarkdownEditor {
	m.source.ReadOnly = readOnly
	m.source.MarkForRedraw()
	return m
}

func (m *MarkdownEditor) IsReadOnly() bool { return m.source.ReadOnly }

func (m *MarkdownEditor) SetSplitRatio(ratio float32) *MarkdownEditor {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	m.splitRatio = ratio
	m.split.SetSplitPosition(ratio)
	m.MarkForRedraw()
	return m
}

func (m *MarkdownEditor) SplitRatio() float32 { return m.splitRatio }

func (m *MarkdownEditor) SetFilePath(path string) {
	m.source.SetFilePath(path)
	m.preview.SetText(m.source.Text())
}

func (m *MarkdownEditor) SetBoundProperty(name string, value interface{}) {
	switch name {
	case "text":
		if s, ok := value.(string); ok {
			m.SetText(s)
		}
	case "readOnly":
		if b, ok := value.(bool); ok {
			m.SetReadOnly(b)
		}
	case "mode":
		s, ok := value.(string)
		if !ok {
			return
		}
		switch s {
		case "source":
			m.SetMode(MarkdownSourceOnly)
		case "preview":
			m.SetMode(MarkdownPreviewOnly)
		default:
			m.SetMode(MarkdownSplit)
		}
	case "splitRatio":
		switch v := value.(type) {
		case float64:
			m.SetSplitRatio(float32(v))
		case float32:
			m.SetSplitRatio(v)
		case int:
			m.SetSplitRatio(float32(v))
		}
	}
}

// PanelAt makes the editor a real container for hit-testing/focus; without it
// the Window stopped at MarkdownEditor and neither pane could be clicked or
// scrolled.
func (m *MarkdownEditor) PanelAt(x, y float32) meui.Widget {
	if m == nil || m.split == nil {
		return nil
	}
	if m.outlineVisible && m.outline != nil {
		of := m.outline.FrameRect()
		if x >= of.X && x <= of.X+of.Width && y >= of.Y && y <= of.Y+of.Height {
			return m.outline
		}
	}
	sf := m.split.FrameRect()
	return m.split.PanelAt(x-sf.X, y-sf.Y)
}

func (m *MarkdownEditor) ValidateLayout() {
	if m == nil {
		return
	}
	m.layout()
	m.ClearNeedsLayout()
	if m.split != nil {
		m.split.ValidateLayout()
	}
}

func (m *MarkdownEditor) CursorAt(x, y float32) *platform.Cursor {
	if m == nil || m.split == nil {
		return nil
	}
	return m.split.CursorAt(x, y)
}

func (m *MarkdownEditor) OnMouseDown(x, y float32, button int) bool {
	if m == nil || m.split == nil {
		return false
	}
	if m.outlineVisible && m.outline != nil {
		of := m.outline.FrameRect()
		if x >= of.X && x <= of.X+of.Width && y >= of.Y && y <= of.Y+of.Height {
			return m.outline.OnMouseDown(x-of.X, y-of.Y, button)
		}
	}
	sf := m.split.FrameRect()
	return m.split.OnMouseDown(x-sf.X, y-sf.Y, button)
}

func (m *MarkdownEditor) OnMouseUp(x, y float32, button int) bool {
	if m == nil || m.split == nil {
		return false
	}
	return m.split.OnMouseUp(x, y, button)
}

func (m *MarkdownEditor) OnMouseMove(x, y float32) {
	if m != nil && m.split != nil {
		m.split.OnMouseMove(x, y)
	}
}

func (m *MarkdownEditor) OnMouseWheel(x, y, dx, dy float32) bool {
	if m == nil || m.split == nil {
		return false
	}
	if m.outlineVisible && m.outline != nil {
		of := m.outline.FrameRect()
		if x >= of.X && x <= of.X+of.Width && y >= of.Y && y <= of.Y+of.Height {
			return m.outline.OnMouseWheel(x-of.X, y-of.Y, dx, dy)
		}
	}
	sf := m.split.FrameRect()
	x, y = x-sf.X, y-sf.Y
	hit := m.split.PanelAt(x, y)
	w, ok := hit.(interface {
		OnMouseWheel(float32, float32, float32, float32) bool
	})
	if !ok || hit == meui.Widget(m.split) {
		return false
	}
	f := hit.FrameRect()
	return w.OnMouseWheel(x-f.X, y-f.Y, dx, dy)
}

var _ meui.Widget = (*MarkdownEditor)(nil)

// WordCount and formatting helpers let a host toolbar drive the source pane
// without reaching into its internals.

func (m *MarkdownEditor) WordCount() int {
	if m == nil || m.preview == nil {
		return 0
	}
	return m.preview.WordCount()
}

func (m *MarkdownEditor) Bold() bool     { return m.source.WrapSelection("**", "**") }
func (m *MarkdownEditor) Italic() bool   { return m.source.WrapSelection("*", "*") }
func (m *MarkdownEditor) CodeSpan() bool { return m.source.WrapSelection("`", "`") }
func (m *MarkdownEditor) Link(url string) bool {
	if url == "" {
		url = "https://example.com"
	}
	return m.source.WrapSelection("[", "]("+url+")")
}
func (m *MarkdownEditor) Heading(level int) bool {
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	return m.source.ToggleLinePrefix(strings.Repeat("#", level) + " ")
}
func (m *MarkdownEditor) BulletList() bool { return m.source.ToggleLinePrefix("- ") }
func (m *MarkdownEditor) TaskList() bool   { return m.source.ToggleLinePrefix("- [ ] ") }

package widgets

// A lean two-pane markdown editor: the new CodeEditor as source, the new
// MarkdownView as preview, and the existing SplitView only for layout. No
// syncing timers, parse trees or embedded widgets are involved.

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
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

	mode       MarkdownEditorMode
	splitRatio float32
	syncing    bool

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
		m.syncing = false
		m.MarkForRedraw()
		if m.OnTextChanged != nil {
			m.OnTextChanged(text)
		}
	}
	m.preview = NewMarkdownView()
	m.split = NewSplitView()
	m.split.SetPanels(m.source, m.preview)
	m.split.SetHandleSize(5)
	m.AddChild(m.split)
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
	m.split.SetFrameRect(r)
	m.split.ValidateLayout()
}

func (m *MarkdownEditor) Paint(canvas *graphics.Canvas, r graphics.Rect) {
	if !m.Visible() {
		return
	}
	if m.NeedsLayout() {
		m.layout()
		m.ClearNeedsLayout()
	}
	if m.split != nil {
		m.split.Paint(canvas, r)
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

var _ meui.Widget = (*MarkdownEditor)(nil)

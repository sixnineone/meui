package widgets

import (
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// MultiSelectComboBox is a checkable dropdown. When open it paints its menu
// below the field inside its own frame, so give it room (PreferredHeight).
type MultiSelectComboBox struct {
	meui.BaseWidget
	Options  []string
	Selected []bool
	Open     bool
	OnChange func(selected []string)
	hover    int
}

func NewMultiSelectComboBox(options ...string) *MultiSelectComboBox {
	m := &MultiSelectComboBox{BaseWidget: *meui.NewBaseWidget(), Options: append([]string(nil), options...), Selected: make([]bool, len(options)), hover: -1}
	m.SetTabIndex(0)
	return m
}

func (m *MultiSelectComboBox) PreferredHeight() float32 {
	if m.Open {
		return 34 + float32(len(m.Options))*24 + 6
	}
	return 34
}

func (m *MultiSelectComboBox) SetOptions(options ...string) *MultiSelectComboBox {
	m.Options = append(m.Options[:0], options...)
	m.Selected = make([]bool, len(options))
	m.MarkForRedraw()
	return m
}

func (m *MultiSelectComboBox) SelectedValues() []string {
	var out []string
	for i, on := range m.Selected {
		if on && i < len(m.Options) {
			out = append(out, m.Options[i])
		}
	}
	return out
}

func (m *MultiSelectComboBox) SetSelected(values ...string) *MultiSelectComboBox {
	m.Selected = make([]bool, len(m.Options))
	for _, v := range values {
		for i, opt := range m.Options {
			if strings.EqualFold(v, opt) {
				m.Selected[i] = true
			}
		}
	}
	m.MarkForRedraw()
	return m
}

func (m *MultiSelectComboBox) summary() string {
	vals := m.SelectedValues()
	if len(vals) == 0 {
		return "Select…"
	}
	return strings.Join(vals, ", ")
}

func (m *MultiSelectComboBox) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !m.Visible() {
		return
	}
	th := theme.DefaultTheme
	f := catalogFont(th.FontSizeSmall, false)
	field := graphics.NewRect(rect.X, rect.Y, rect.Width, 34)
	catalogFill(canvas, field, 4, th.SurfaceVariant)
	catalogStroke(canvas, field, 4, th.BorderSubtle, 1)
	catalogText(canvas, catalogEllipsis(f, m.summary(), field.Width-32), field.X+8, field.Y+(field.Height-f.LineHeight())/2+f.Baseline(), f, th.TextPrimary)
	catalogText(canvas, "⌄", field.X+field.Width-20, field.Y+8, f, th.TextSecondary)
	if m.Open {
		h := float32(len(m.Options))*24 + 4
		menu := graphics.NewRect(field.X, field.Y+36, field.Width, h)
		catalogFill(canvas, menu, 4, th.Surface)
		catalogStroke(canvas, menu, 4, th.BorderStrong, 1)
		for i, opt := range m.Options {
			r := graphics.NewRect(menu.X, menu.Y+2+float32(i)*24, menu.Width, 24)
			if i == m.hover {
				catalogFill(canvas, r, 0, th.Hovered)
			}
			box := graphics.NewRect(r.X+8, r.Y+5, 14, 14)
			catalogStroke(canvas, box, 2, th.BorderStrong, 1)
			if i < len(m.Selected) && m.Selected[i] {
				catalogFill(canvas, graphics.NewRect(box.X+3, box.Y+3, 8, 8), 1, th.Primary)
			}
			catalogText(canvas, catalogEllipsis(f, opt, r.Width-40), r.X+30, r.Y+(24-f.LineHeight())/2+f.Baseline(), f, th.TextPrimary)
		}
	}
	if m.Focused() {
		catalogStroke(canvas, field, 4, th.BorderFocused, 1)
	}
}

func (m *MultiSelectComboBox) OnMouseDown(x, y float32, button int) bool {
	if !m.Enabled() || button != 0 {
		return false
	}
	r := localFrame(m)
	if !m.Open {
		fr := m.FrameRect()
		m.Open = true
		m.SetFocused(true)
		m.SetFrameRect(graphics.NewRect(fr.X, fr.Y, fr.Width, m.PreferredHeight()))
		m.raise()
		m.MarkForRedraw()
		return true
	}
	if y >= r.Y+36 {
		i := int((y - r.Y - 38) / 24)
		if i >= 0 && i < len(m.Options) {
			m.Selected[i] = !m.Selected[i]
			m.MarkForRedraw()
			if m.OnChange != nil {
				m.OnChange(m.SelectedValues())
			}
			return true
		}
	}
	fr := m.FrameRect()
	m.Open = false
	m.SetFrameRect(graphics.NewRect(fr.X, fr.Y, fr.Width, 34))
	m.MarkForRedraw()
	return true
}

func (m *MultiSelectComboBox) OnMouseMove(x, y float32) {
	if !m.Open {
		return
	}
	i := int((y - localFrame(m).Y - 38) / 24)
	if i < 0 || i >= len(m.Options) {
		i = -1
	}
	if i != m.hover {
		m.hover = i
		m.MarkForRedraw()
	}
}

func (m *MultiSelectComboBox) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeySpace, platform.KeyReturn, platform.KeyDown:
		fr := m.FrameRect()
		m.Open = !m.Open
		if m.Open {
			m.SetFrameRect(graphics.NewRect(fr.X, fr.Y, fr.Width, m.PreferredHeight()))
			m.raise()
		} else {
			m.SetFrameRect(graphics.NewRect(fr.X, fr.Y, fr.Width, 34))
		}
		m.MarkForRedraw()
		return true
	case platform.KeyEscape:
		fr := m.FrameRect()
		m.Open = false
		m.SetFrameRect(graphics.NewRect(fr.X, fr.Y, fr.Width, 34))
		m.MarkForRedraw()
		return true
	}
	return false
}

func (m *MultiSelectComboBox) Focusable() bool { return m.Enabled() }

func (m *MultiSelectComboBox) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "combobox", Label: m.summary(), Value: strings.Join(m.SelectedValues(), ", "), Bounds: m.FrameRect(), Focusable: true, Clickable: true}
}

// raise makes an open dropdown paint and hit-test above its siblings. The
// widget stays in the same parent; only its child order changes.
func (m *MultiSelectComboBox) raise() {
	parent := m.Parent()
	c, ok := parent.(interface {
		Children() []meui.Widget
		AddChild(meui.Widget)
		RemoveChild(int)
	})
	if !ok {
		return
	}
	for i, ch := range c.Children() {
		if ch == m {
			c.RemoveChild(i)
			c.AddChild(m)
			return
		}
	}
}

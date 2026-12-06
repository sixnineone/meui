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
	Options           []string
	Selected          []bool
	Open              bool
	OnChange          func(selected []string)
	hover             int
	popupLayer        *meui.Layer
	popupDismissLayer *meui.Layer
	popupWidget       *multiSelectPopup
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
	if m.Open && m.popupWidget == nil {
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
		if m.openPopup() {
			return true
		}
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
	if m.popupWidget != nil {
		m.closePopup()
		return true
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
		if m.Open {
			overlay := m.popupWidget != nil
			m.closePopup()
			if !overlay {
				fr := m.FrameRect()
				m.SetFrameRect(graphics.NewRect(fr.X, fr.Y, fr.Width, 34))
			}
			return true
		}
		if !m.openPopup() {
			fr := m.FrameRect()
			m.Open = true
			m.SetFrameRect(graphics.NewRect(fr.X, fr.Y, fr.Width, m.PreferredHeight()))
			m.raise()
		}
		m.MarkForRedraw()
		return true
	case platform.KeyEscape:
		overlay := m.popupWidget != nil
		m.closePopup()
		if !overlay {
			fr := m.FrameRect()
			m.SetFrameRect(graphics.NewRect(fr.X, fr.Y, fr.Width, 34))
		}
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

// popupMenu and dismissBackdrop are real window layers, so the dropdown paints
// above every sibling and outside clicks close it.
type multiSelectPopup struct {
	meui.BaseWidget
	owner *MultiSelectComboBox
}

func (p *multiSelectPopup) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	p.owner.paintMenu(canvas, rect)
}

func (p *multiSelectPopup) OnMouseDown(x, y float32, button int) bool {
	if button != 0 {
		return false
	}
	i := int((y - 2) / 24)
	if i >= 0 && i < len(p.owner.Options) {
		p.owner.Selected[i] = !p.owner.Selected[i]
		if p.owner.OnChange != nil {
			p.owner.OnChange(p.owner.SelectedValues())
		}
		p.owner.MarkForRedraw()
		p.MarkForRedraw()
	}
	return true
}

func (p *multiSelectPopup) OnMouseMove(x, y float32) {
	i := int((y - 2) / 24)
	if i < 0 || i >= len(p.owner.Options) {
		i = -1
	}
	if i != p.owner.hover {
		p.owner.hover = i
		p.MarkForRedraw()
	}
}

func (p *multiSelectPopup) Focusable() bool { return true }

type multiSelectDismiss struct {
	meui.BaseWidget
	owner *MultiSelectComboBox
}

func (d *multiSelectDismiss) Paint(canvas *graphics.Canvas, rect graphics.Rect) {}
func (d *multiSelectDismiss) OnMouseDown(x, y float32, button int) bool {
	d.owner.closePopup()
	return true
}

func (d *multiSelectDismiss) OnMouseWheel(x, y, dx, dy float32) bool {
	d.owner.closePopup()
	return true
}

func (m *MultiSelectComboBox) findWindow() *meui.Window {
	for p := m.Parent(); p != nil; {
		if w, ok := p.(*meui.Window); ok {
			return w
		}
		pp, ok := p.(interface{ Parent() meui.Widget })
		if !ok {
			break
		}
		p = pp.Parent()
	}
	return nil
}

func (m *MultiSelectComboBox) openPopup() bool {
	w := m.findWindow()
	if w == nil || w.LayerManager == nil {
		return false
	}
	m.closePopup()
	pt := m.PointToRoot(0, m.FrameRect().Height+2)
	h := float32(len(m.Options))*24 + 6
	popup := &multiSelectPopup{BaseWidget: *meui.NewBaseWidget(), owner: m}
	popup.SetFrameRect(graphics.NewRect(pt.X, pt.Y, m.FrameRect().Width, h))
	dismiss := &multiSelectDismiss{BaseWidget: *meui.NewBaseWidget(), owner: m}
	dismiss.SetFrameRect(graphics.NewRect(0, 0, w.FrameRect().Width, w.FrameRect().Height))
	m.popupDismissLayer = w.LayerManager.AddLayer(8999, dismiss)
	m.popupDismissLayer.SetFrameRect(dismiss.FrameRect())
	m.popupLayer = w.LayerManager.AddLayer(9000, popup)
	m.popupLayer.SetFrameRect(popup.FrameRect())
	m.popupWidget = popup
	m.Open = true
	m.SetFocused(true)
	m.MarkForRedraw()
	return true
}

func (m *MultiSelectComboBox) closePopup() {
	w := m.findWindow()
	if w != nil && w.LayerManager != nil {
		if m.popupLayer != nil {
			w.LayerManager.RemoveLayer(m.popupLayer)
		}
		if m.popupDismissLayer != nil {
			w.LayerManager.RemoveLayer(m.popupDismissLayer)
		}
	}
	m.popupLayer = nil
	m.popupDismissLayer = nil
	m.popupWidget = nil
	m.Open = false
	m.hover = -1
	m.MarkForRedraw()
}

func (m *MultiSelectComboBox) paintMenu(canvas *graphics.Canvas, rect graphics.Rect) {
	th := theme.DefaultTheme
	f := catalogFont(th.FontSizeSmall, false)
	catalogFill(canvas, rect, 4, th.Surface)
	catalogStroke(canvas, rect, 4, th.BorderStrong, 1)
	for i, opt := range m.Options {
		r := graphics.NewRect(rect.X, rect.Y+2+float32(i)*24, rect.Width, 24)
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

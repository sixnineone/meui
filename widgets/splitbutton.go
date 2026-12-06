package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// SplitButton is a primary action with a separate dropdown affordance. When
// Items are supplied the arrow opens a real overlay menu; otherwise OnDropdown
// lets the host supply its own menu.
type SplitButton struct {
	meui.BaseWidget
	Text              string
	Items             []string
	OnClick           func()
	OnSelect          func(index int)
	OnDropdown        func()
	hover             int // -1 none, 0 main, 1 arrow
	pressed           int
	popupLayer        *meui.Layer
	popupDismissLayer *meui.Layer
	popupWidget       *splitPopup
}

func NewSplitButton() *SplitButton {
	s := &SplitButton{BaseWidget: *meui.NewBaseWidget(), hover: -1, pressed: -1}
	s.SetTabIndex(0)
	return s
}

func (s *SplitButton) SetText(text string) *SplitButton {
	s.Text = text
	s.MarkForRedraw()
	return s
}

func (s *SplitButton) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !s.Visible() {
		return
	}
	th := theme.DefaultTheme
	bg := th.Primary
	if !s.Enabled() {
		bg = th.DisabledBg
	} else if s.pressed >= 0 {
		bg = th.Secondary
	} else if s.hover >= 0 {
		bg = th.Secondary
	}
	catalogFill(canvas, rect, 5, bg)
	arrowW := float32(30)
	divX := rect.X + rect.Width - arrowW
	p := graphics.NewPaint()
	p.SetColor(0x55FFFFFF)
	canvas.DrawLine(divX, rect.Y+6, divX, rect.Y+rect.Height-6, p)
	f := catalogFont(th.FontSizeSmall, true)
	ink := th.OnAccent
	if ink == 0 {
		ink = 0xFFFFFFFF
	}
	if !s.Enabled() {
		ink = th.DisabledText
	}
	text := catalogEllipsis(f, s.Text, rect.Width-arrowW-16)
	catalogText(canvas, text, rect.X+10, rect.Y+(rect.Height-f.LineHeight())/2+f.Baseline(), f, ink)
	ax := divX + arrowW/2
	ay := rect.Y + rect.Height/2
	ap := graphics.NewPaint()
	ap.SetColor(ink)
	ap.SetStyle(1)
	ap.SetStrokeWidth(1.5)
	canvas.DrawLine(ax-4, ay-2, ax, ay+2, ap)
	canvas.DrawLine(ax, ay+2, ax+4, ay-2, ap)
	if s.Focused() {
		catalogStroke(canvas, rect, 5, th.BorderFocused, 1)
	}
}

func (s *SplitButton) zone(x float32) int {
	r := localFrame(s)
	if x >= r.X+r.Width-30 {
		return 1
	}
	if x >= r.X && x <= r.X+r.Width {
		return 0
	}
	return -1
}

func (s *SplitButton) OnMouseDown(x, y float32, button int) bool {
	if !s.Enabled() || button != 0 {
		return false
	}
	z := s.zone(x)
	if z < 0 {
		return false
	}
	s.SetFocused(true)
	s.pressed = z
	s.MarkForRedraw()
	return true
}

func (s *SplitButton) OnMouseUp(x, y float32, button int) bool {
	z := s.pressed
	s.pressed = -1
	s.MarkForRedraw()
	if z < 0 || !s.Enabled() {
		return false
	}
	if z == 1 {
		if len(s.Items) > 0 {
			s.openPopup()
		} else if s.OnDropdown != nil {
			s.OnDropdown()
		}
	} else if s.OnClick != nil {
		s.OnClick()
	} else if len(s.Items) > 0 {
		s.openPopup()
	}
	return true
}

func (s *SplitButton) OnMouseMove(x, y float32) {
	z := s.zone(x)
	if z != s.hover {
		s.hover = z
		s.MarkForRedraw()
	}
}

func (s *SplitButton) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeyReturn, platform.KeySpace:
		if s.OnClick != nil {
			s.OnClick()
		} else if len(s.Items) > 0 {
			s.openPopup()
		}
		return true
	case platform.KeyDown:
		if len(s.Items) > 0 {
			s.openPopup()
		} else if s.OnDropdown != nil {
			s.OnDropdown()
		}
		return true
	}
	return false
}

func (s *SplitButton) Focusable() bool { return s.Enabled() }

func (s *SplitButton) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "button", Label: s.Text, Bounds: s.FrameRect(), Focusable: true, Clickable: true, Hint: "Enter activates; Down opens the menu"}
}

// MenuButton is a SplitButton whose primary half is the current action and
// whose arrow opens the host's menu. It exists so toolbars can name the
// dropdown form explicitly.
type MenuButton struct{ *SplitButton }

func NewMenuButton(text string) *MenuButton {
	s := NewSplitButton()
	s.Text = text
	return &MenuButton{SplitButton: s}
}

type splitPopup struct {
	meui.BaseWidget
	owner *SplitButton
	hover int
}

func (p *splitPopup) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	th := theme.DefaultTheme
	f := catalogFont(th.FontSizeSmall, false)
	catalogFill(canvas, rect, 4, th.Surface)
	catalogStroke(canvas, rect, 4, th.BorderStrong, 1)
	for i, item := range p.owner.Items {
		r := graphics.NewRect(rect.X, rect.Y+2+float32(i)*28, rect.Width, 28)
		if i == p.hover {
			catalogFill(canvas, r, 3, th.Hovered)
		}
		catalogText(canvas, catalogEllipsis(f, item, r.Width-20), r.X+10, r.Y+(28-f.LineHeight())/2+f.Baseline(), f, th.TextPrimary)
	}
}

func (p *splitPopup) OnMouseMove(x, y float32) {
	i := int((y - 2) / 28)
	if i < 0 || i >= len(p.owner.Items) {
		i = -1
	}
	if i != p.hover {
		p.hover = i
		p.MarkForRedraw()
	}
}

func (p *splitPopup) OnMouseDown(x, y float32, button int) bool {
	if button != 0 {
		return false
	}
	i := int((y - 2) / 28)
	if i >= 0 && i < len(p.owner.Items) {
		p.owner.closePopup()
		if p.owner.OnSelect != nil {
			p.owner.OnSelect(i)
		}
	}
	return true
}

func (p *splitPopup) Focusable() bool { return true }

type splitDismiss struct {
	meui.BaseWidget
	owner *SplitButton
}

func (d *splitDismiss) Paint(canvas *graphics.Canvas, rect graphics.Rect) {}
func (d *splitDismiss) OnMouseDown(x, y float32, button int) bool {
	d.owner.closePopup()
	return true
}
func (d *splitDismiss) OnMouseWheel(x, y, dx, dy float32) bool {
	d.owner.closePopup()
	return true
}

func (s *SplitButton) findWindow() *meui.Window {
	for p := s.Parent(); p != nil; {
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

func (s *SplitButton) openPopup() {
	w := s.findWindow()
	if w == nil || w.LayerManager == nil {
		return
	}
	s.closePopup()
	pt := s.PointToRoot(0, s.FrameRect().Height+2)
	h := float32(len(s.Items))*28 + 6
	popup := &splitPopup{BaseWidget: *meui.NewBaseWidget(), owner: s, hover: -1}
	popup.SetFrameRect(graphics.NewRect(pt.X, pt.Y, s.FrameRect().Width, h))
	dismiss := &splitDismiss{BaseWidget: *meui.NewBaseWidget(), owner: s}
	dismiss.SetFrameRect(graphics.NewRect(0, 0, w.FrameRect().Width, w.FrameRect().Height))
	s.popupDismissLayer = w.LayerManager.AddLayer(8999, dismiss)
	s.popupDismissLayer.SetFrameRect(dismiss.FrameRect())
	s.popupLayer = w.LayerManager.AddLayer(9000, popup)
	s.popupLayer.SetFrameRect(popup.FrameRect())
	s.popupWidget = popup
}

func (s *SplitButton) closePopup() {
	w := s.findWindow()
	if w != nil && w.LayerManager != nil {
		if s.popupLayer != nil {
			w.LayerManager.RemoveLayer(s.popupLayer)
		}
		if s.popupDismissLayer != nil {
			w.LayerManager.RemoveLayer(s.popupDismissLayer)
		}
	}
	s.popupLayer = nil
	s.popupDismissLayer = nil
	s.popupWidget = nil
}

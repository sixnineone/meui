package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// SplitButton is a primary action with a separate dropdown affordance. The
// dropdown menu itself belongs to the host (OnDropdown); this keeps the widget
// free of a popup layer and usable in toolbars.
type SplitButton struct {
	meui.BaseWidget
	Text       string
	OnClick    func()
	OnDropdown func()
	hover      int // -1 none, 0 main, 1 arrow
	pressed    int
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
		if s.OnDropdown != nil {
			s.OnDropdown()
		}
	} else if s.OnClick != nil {
		s.OnClick()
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
		}
		return true
	case platform.KeyDown:
		if s.OnDropdown != nil {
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

package widgets

import (
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

type SegmentedControl struct {
	meui.BaseWidget
	Items    []string
	Selected int
	OnChange func(index int)
	hover    int
}

func NewSegmentedControl() *SegmentedControl {
	s := &SegmentedControl{BaseWidget: *meui.NewBaseWidget(), hover: -1}
	s.SetTabIndex(0)
	return s
}

func (s *SegmentedControl) SetItems(items ...string) *SegmentedControl {
	s.Items = append(s.Items[:0], items...)
	if s.Selected >= len(s.Items) {
		s.Selected = len(s.Items) - 1
	}
	s.hover = -1
	s.MarkForRedraw()
	return s
}

func (s *SegmentedControl) SetSelected(i int) *SegmentedControl {
	if i >= 0 && i < len(s.Items) && i != s.Selected {
		s.Selected = i
		s.MarkForRedraw()
		if s.OnChange != nil {
			s.OnChange(i)
		}
	}
	return s
}

func (s *SegmentedControl) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !s.Visible() || len(s.Items) == 0 {
		return
	}
	th := theme.DefaultTheme
	catalogFill(canvas, rect, 6, th.SurfaceVariant)
	catalogStroke(canvas, rect, 6, th.BorderSubtle, 1)
	f := catalogFont(th.FontSizeSmall, true)
	segW := rect.Width / float32(len(s.Items))
	for i, item := range s.Items {
		r := graphics.NewRect(rect.X+float32(i)*segW+2, rect.Y+2, segW-4, rect.Height-4)
		if i == s.Selected {
			catalogFill(canvas, r, 4, th.Primary)
		} else if i == s.hover {
			catalogFill(canvas, r, 4, th.Hovered)
		}
		text := catalogEllipsis(f, item, r.Width-12)
		tw := f.SimpleWidth(text)
		ink := th.TextSecondary
		if i == s.Selected {
			ink = th.OnAccent
			if ink == 0 {
				ink = 0xFFFFFFFF
			}
		}
		catalogText(canvas, text, r.X+(r.Width-tw)/2, r.Y+(r.Height-f.LineHeight())/2+f.Baseline(), f, ink)
	}
	if s.Focused() {
		catalogStroke(canvas, rect, 6, th.BorderFocused, 1)
	}
}

func (s *SegmentedControl) indexAt(x float32) int {
	if len(s.Items) == 0 {
		return -1
	}
	r := s.FrameRect()
	i := int((x - r.X) / (r.Width / float32(len(s.Items))))
	if i < 0 {
		i = 0
	}
	if i >= len(s.Items) {
		i = len(s.Items) - 1
	}
	return i
}

func (s *SegmentedControl) OnMouseDown(x, y float32, button int) bool {
	if !s.Enabled() || button != 0 {
		return false
	}
	s.SetFocused(true)
	s.SetSelected(s.indexAt(x))
	s.MarkForRedraw()
	return true
}

func (s *SegmentedControl) OnMouseMove(x, y float32) {
	i := s.indexAt(x)
	if i != s.hover {
		s.hover = i
		s.MarkForRedraw()
	}
}

func (s *SegmentedControl) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeyLeft, platform.KeyUp:
		s.SetSelected(max(0, s.Selected-1))
		return true
	case platform.KeyRight, platform.KeyDown:
		s.SetSelected(min(len(s.Items)-1, s.Selected+1))
		return true
	case platform.KeyHome:
		s.SetSelected(0)
		return true
	case platform.KeyEnd:
		s.SetSelected(len(s.Items) - 1)
		return true
	}
	return false
}

func (s *SegmentedControl) Focusable() bool { return s.Enabled() }

func (s *SegmentedControl) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "tablist", Label: strings.Join(s.Items, ", "), Bounds: s.FrameRect(), Focusable: true, Clickable: true}
}

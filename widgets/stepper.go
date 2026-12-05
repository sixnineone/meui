package widgets

import (
	"fmt"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// Stepper is the navigation half of a wizard: numbered steps with completed,
// current and pending states. The host swaps page content in OnChange.
type Stepper struct {
	meui.BaseWidget
	Steps    []string
	Current  int
	OnChange func(index int)
	hover    int
}

func NewStepper(steps ...string) *Stepper {
	s := &Stepper{BaseWidget: *meui.NewBaseWidget(), Steps: append([]string(nil), steps...), hover: -1}
	s.SetTabIndex(0)
	return s
}

func (s *Stepper) SetSteps(steps ...string) *Stepper {
	s.Steps = append(s.Steps[:0], steps...)
	if s.Current >= len(s.Steps) {
		s.Current = len(s.Steps) - 1
	}
	s.MarkForRedraw()
	return s
}

func (s *Stepper) SetCurrent(i int) *Stepper {
	if len(s.Steps) == 0 {
		return s
	}
	i = max(0, min(i, len(s.Steps)-1))
	if i != s.Current {
		s.Current = i
		s.MarkForRedraw()
		if s.OnChange != nil {
			s.OnChange(i)
		}
	}
	return s
}

func (s *Stepper) Next() *Stepper { return s.SetCurrent(s.Current + 1) }
func (s *Stepper) Back() *Stepper { return s.SetCurrent(s.Current - 1) }

func (s *Stepper) stepX(i int, rect graphics.Rect) float32 {
	if len(s.Steps) <= 1 {
		return rect.X + rect.Width/2
	}
	return rect.X + 22 + float32(i)*(rect.Width-44)/float32(len(s.Steps)-1)
}

func (s *Stepper) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !s.Visible() || len(s.Steps) == 0 {
		return
	}
	th := theme.DefaultTheme
	f := catalogFont(th.FontSizeSmall, true)
	cy := rect.Y + rect.Height/2 - 6
	if len(s.Steps) > 1 {
		for i := 0; i < len(s.Steps)-1; i++ {
			x1, x2 := s.stepX(i, rect), s.stepX(i+1, rect)
			c := th.BorderSubtle
			if i < s.Current {
				c = th.Primary
			}
			p := graphics.NewPaint()
			p.SetColor(c)
			p.SetStrokeWidth(2)
			canvas.DrawLine(x1+10, cy, x2-10, cy, p)
		}
	}
	for i, step := range s.Steps {
		x := s.stepX(i, rect)
		fill := th.SurfaceVariant
		ink := th.TextSecondary
		if i < s.Current {
			fill = th.Primary
			ink = th.OnAccent
		} else if i == s.Current {
			fill = th.Primary
			ink = th.OnAccent
		}
		if ink == 0 {
			ink = 0xFFFFFFFF
		}
		catalogFill(canvas, graphics.NewRect(x-9, cy-9, 18, 18), 9, fill)
		num := fmt.Sprintf("%d", i+1)
		nw := f.SimpleWidth(num)
		catalogText(canvas, num, x-nw/2, cy-f.LineHeight()/2+f.Baseline(), f, ink)
		label := catalogEllipsis(f, step, 90)
		lw := f.SimpleWidth(label)
		catalogText(canvas, label, x-lw/2, cy+14+f.Baseline(), f, th.TextSecondary)
	}
	if s.Focused() {
		catalogStroke(canvas, rect, 4, th.BorderFocused, 1)
	}
}

func (s *Stepper) OnMouseDown(x, y float32, button int) bool {
	if !s.Enabled() || button != 0 {
		return false
	}
	for i := range s.Steps {
		if absf(x-s.stepX(i, localFrame(s))) < 24 {
			s.SetFocused(true)
			s.SetCurrent(i)
			return true
		}
	}
	return false
}

func (s *Stepper) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	switch key {
	case platform.KeyLeft:
		s.Back()
		return true
	case platform.KeyRight:
		s.Next()
		return true
	case platform.KeyHome:
		s.SetCurrent(0)
		return true
	case platform.KeyEnd:
		s.SetCurrent(len(s.Steps) - 1)
		return true
	}
	return false
}

func (s *Stepper) Focusable() bool { return s.Enabled() }

func (s *Stepper) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "progressbar", Label: fmt.Sprintf("Step %d of %d", s.Current+1, len(s.Steps)), Bounds: s.FrameRect(), Focusable: true}
}

package widgets

import (
	"fmt"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

type RangeSlider struct {
	meui.BaseWidget
	Min, Max  float32
	Low, High float32
	Step      float32
	OnChange  func(low, high float32)
	active    int
}

func NewRangeSlider() *RangeSlider {
	r := &RangeSlider{BaseWidget: *meui.NewBaseWidget(), Min: 0, Max: 100, Low: 20, High: 80, Step: 1, active: -1}
	r.SetTabIndex(0)
	return r
}

func (r *RangeSlider) SetRange(minV, maxV, low, high float32) *RangeSlider {
	r.Min, r.Max = minV, maxV
	r.Low, r.High = low, high
	r.clamp()
	r.MarkForRedraw()
	return r
}

func (r *RangeSlider) clamp() {
	if r.Max <= r.Min {
		r.Max = r.Min + 1
	}
	if r.Step <= 0 {
		r.Step = 1
	}
	r.Low = max(r.Min, min(r.Low, r.Max))
	r.High = max(r.Low, min(r.High, r.Max))
}

func (r *RangeSlider) thumbX(v float32, rect graphics.Rect) float32 {
	return rect.X + 10 + (v-r.Min)/(r.Max-r.Min)*(rect.Width-20)
}

func (r *RangeSlider) valueAt(x float32, rect graphics.Rect) float32 {
	v := r.Min + (x-rect.X-10)/(rect.Width-20)*(r.Max-r.Min)
	if r.Step > 0 {
		v = r.Min + float32(int((v-r.Min)/r.Step+0.5))*r.Step
	}
	return max(r.Min, min(v, r.Max))
}

func (r *RangeSlider) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !r.Visible() {
		return
	}
	th := theme.DefaultTheme
	cy := rect.Y + rect.Height/2
	catalogFill(canvas, graphics.NewRect(rect.X+10, cy-2, rect.Width-20, 4), 2, th.BorderSubtle)
	x1, x2 := r.thumbX(r.Low, rect), r.thumbX(r.High, rect)
	catalogFill(canvas, graphics.NewRect(x1, cy-2, maxf2(1, x2-x1), 4), 2, th.Primary)
	for i, x := range []float32{x1, x2} {
		fill := th.Surface
		if i == r.active || r.Focused() {
			fill = th.Primary
		}
		catalogFill(canvas, graphics.NewRect(x-7, cy-7, 14, 14), 7, fill)
		catalogStroke(canvas, graphics.NewRect(x-7, cy-7, 14, 14), 7, th.Primary, 1.5)
	}
	f := catalogFont(th.FontSizeSmall, false)
	label := fmt.Sprintf("%g – %g", r.Low, r.High)
	tw := f.SimpleWidth(label)
	catalogText(canvas, label, rect.X+(rect.Width-tw)/2, rect.Y-2, f, th.TextSecondary)
}

func maxf2(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func (r *RangeSlider) OnMouseDown(x, y float32, button int) bool {
	if !r.Enabled() || button != 0 {
		return false
	}
	r.SetFocused(true)
	rect := localFrame(r)
	if absf(x-r.thumbX(r.Low, rect)) <= absf(x-r.thumbX(r.High, rect)) {
		r.active = 0
	} else {
		r.active = 1
	}
	r.dragTo(x)
	return true
}

func (r *RangeSlider) OnMouseMove(x, y float32) {
	if r.active >= 0 {
		r.dragTo(x)
	}
}

func (r *RangeSlider) OnMouseUp(x, y float32, button int) bool {
	r.active = -1
	r.MarkForRedraw()
	return false
}

func (r *RangeSlider) dragTo(x float32) {
	v := r.valueAt(x, localFrame(r))
	if r.active == 0 && v <= r.High {
		r.Low = v
	} else if r.active == 1 && v >= r.Low {
		r.High = v
	}
	r.clamp()
	if r.OnChange != nil {
		r.OnChange(r.Low, r.High)
	}
	r.MarkForRedraw()
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func (r *RangeSlider) OnKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	step := r.Step
	if mod.ShiftDown() {
		step *= 10
	}
	switch key {
	case platform.KeyLeft:
		if r.active == 1 {
			r.High = max(r.Low, r.High-step)
		} else {
			r.Low = max(r.Min, r.Low-step)
		}
	case platform.KeyRight:
		if r.active == 0 {
			r.Low = min(r.High, r.Low+step)
		} else {
			r.High = min(r.Max, r.High+step)
		}
	case platform.KeyHome:
		if r.active == 1 {
			r.High = r.Low
		} else {
			r.Low = r.Min
		}
	case platform.KeyEnd:
		if r.active == 0 {
			r.Low = r.High
		} else {
			r.High = r.Max
		}
	default:
		return false
	}
	if r.OnChange != nil {
		r.OnChange(r.Low, r.High)
	}
	r.MarkForRedraw()
	return true
}

func (r *RangeSlider) Focusable() bool { return r.Enabled() }

func (r *RangeSlider) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "slider", Label: fmt.Sprintf("%g to %g", r.Low, r.High), Bounds: r.FrameRect(), Focusable: true, Clickable: true}
}

// WantsDrag keeps range-thumb drags out of the enclosing scroll gesture.
func (r *RangeSlider) WantsDrag(x, y float32) bool {
	return r.Enabled() && r.ContainsPoint(x, y)
}

// CancelPress ends a dragged range thumb.
func (r *RangeSlider) CancelPress() {
	if r.active >= 0 {
		r.active = -1
		r.MarkForRedraw()
	}
}

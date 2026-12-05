package widgets

import (
	"fmt"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

type ValidationSummary struct {
	meui.BaseWidget
	Errors   []string
	OnSelect func(index int)
}

func NewValidationSummary() *ValidationSummary {
	v := &ValidationSummary{BaseWidget: *meui.NewBaseWidget()}
	v.SetTabIndex(0)
	return v
}

func (v *ValidationSummary) SetErrors(errors ...string) *ValidationSummary {
	v.Errors = append(v.Errors[:0], errors...)
	v.MarkForRedraw()
	return v
}

func (v *ValidationSummary) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !v.Visible() || len(v.Errors) == 0 {
		return
	}
	th := theme.DefaultTheme
	f := catalogFont(th.FontSizeSmall, false)
	bf := catalogFont(th.FontSizeSmall, true)
	catalogFill(canvas, rect, 4, th.SurfaceVariant)
	catalogFill(canvas, graphics.NewRect(rect.X, rect.Y, 4, rect.Height), 2, th.Error)
	catalogText(canvas, fmt.Sprintf("%d issues", len(v.Errors)), rect.X+12, rect.Y+8+bf.Baseline(), bf, th.Error)
	for i, err := range v.Errors {
		y := rect.Y + 26 + float32(i)*20
		if y+20 > rect.Y+rect.Height {
			break
		}
		catalogText(canvas, catalogEllipsis(f, "• "+err, rect.Width-24), rect.X+14, y+f.Baseline(), f, th.TextPrimary)
	}
}

func (v *ValidationSummary) OnMouseDown(x, y float32, button int) bool {
	if !v.Enabled() || button != 0 {
		return false
	}
	lf := localFrame(v)
	i := int((y - lf.Y - 26) / 20)
	if i >= 0 && i < len(v.Errors) {
		if v.OnSelect != nil {
			v.OnSelect(i)
		}
		return true
	}
	return false
}

func (v *ValidationSummary) Focusable() bool { return v.Enabled() }

func (v *ValidationSummary) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "alert", Label: fmt.Sprintf("%d validation issues", len(v.Errors)), Bounds: v.FrameRect(), Focusable: true}
}

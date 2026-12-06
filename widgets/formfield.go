package widgets

import (
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

// FormFieldGroup wraps one input with a label, help text and error line.
type FormFieldGroup struct {
	meui.BaseContainer
	Label    string
	Help     string
	Error    string
	Required bool
	content  meui.Widget
}

func NewFormFieldGroup(label string) *FormFieldGroup {
	f := &FormFieldGroup{BaseContainer: meui.BaseContainer{BaseWidget: *meui.NewBaseWidget()}, Label: label}
	return f
}

func (f *FormFieldGroup) SetContent(w meui.Widget) *FormFieldGroup {
	if f.content != nil {
		for i, ch := range f.Children() {
			if ch == f.content {
				f.RemoveChild(i)
				break
			}
		}
	}
	f.content = w
	if w != nil {
		f.AddChild(w)
	}
	f.layoutContent()
	return f
}

func (f *FormFieldGroup) Content() meui.Widget { return f.content }

func (f *FormFieldGroup) SetFrameRect(r graphics.Rect) {
	f.BaseContainer.SetFrameRect(r)
	f.layoutContent()
}

func (f *FormFieldGroup) layoutContent() {
	if f.content == nil {
		return
	}
	r := f.FrameRect()
	f.content.SetFrameRect(graphics.NewRect(0, 22, r.Width, 32))
}

func (f *FormFieldGroup) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !f.Visible() {
		return
	}
	th := theme.DefaultTheme
	lf := catalogFont(th.FontSizeSmall, true)
	label := f.Label
	if f.Required {
		label += " *"
	}
	catalogText(canvas, label, rect.X, rect.Y+lf.Baseline(), lf, th.TextPrimary)
	f.PaintChildren(canvas)
	hf := catalogFont(th.FontSizeSmall, false)
	if f.Error != "" {
		catalogText(canvas, catalogEllipsis(hf, f.Error, rect.Width), rect.X, rect.Y+58+hf.Baseline(), hf, th.Error)
	} else if f.Help != "" {
		catalogText(canvas, catalogEllipsis(hf, f.Help, rect.Width), rect.X, rect.Y+58+hf.Baseline(), hf, th.TextSecondary)
	}
}

func (f *FormFieldGroup) Validate() bool {
	if f.Required && f.content != nil {
		if tb, ok := f.content.(*TextField); ok && strings.TrimSpace(tb.Text) == "" {
			f.Error = f.Label + " is required"
			f.MarkForRedraw()
			return false
		}
	}
	f.Error = ""
	f.MarkForRedraw()
	return true
}

func (f *FormFieldGroup) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "group", Label: f.Label, Hint: f.Help, Bounds: f.FrameRect(), Focusable: false}
}

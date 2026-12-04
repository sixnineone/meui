package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func (t *ToolBar) AccessibilityNode() platform.AccessibilityNode {
	n := t.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "toolbar"
	}
	return n
}

// AccessibilityVirtualChildren exposes toolbar buttons. ToolBar paints widgets
// it owns without adding them to the widget tree, so without this a screen
// reader sees an empty strip.
func (t *ToolBar) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if t == nil || len(t.toolsets) == 0 {
		return nil
	}
	if t.Width() > 0 && t.Height() > 0 {
		t.positionWidgets()
	}
	frame := t.FrameRect()
	var out []meui.AccessibilityVirtualChild
	for si := range t.toolsets {
		for _, w := range t.toolsets[si].Widgets {
			if w == nil {
				continue
			}
			button, ok := w.(*Button)
			if !ok {
				continue
			}
			cn := button.AccessibilityNode()
			cr := w.FrameRect()
			cn.Bounds = graphics.NewRect(frame.X+cr.X, frame.Y+cr.Y, cr.Width, cr.Height)
			if cn.Label == "" {
				cn.Label = button.Text
			}
			cn.Clickable = true
			cn.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
			out = append(out, meui.AccessibilityVirtualChild{Node: cn, Perform: func(action platform.AccessibilityAction) bool {
				if action != platform.AccessibilityActivate {
					return false
				}
				if button.OnClicked == nil {
					return false
				}
				button.OnClicked()
				return true
			}})
		}
	}
	return out
}

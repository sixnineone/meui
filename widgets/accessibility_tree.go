package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func (t *Tree) AccessibilityNode() platform.AccessibilityNode {
	n := t.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "tree"
	}
	n.Actions = append(n.Actions, platform.AccessibilityScroll)
	return n
}

// AccessibilityVirtualChildren publishes the flattened visible rows. It is
// capped so a deeply expanded tree cannot make one accessibility publish
// quadratic; the cap is above any realistic screen-reader viewport.
func (t *Tree) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if t == nil || len(t.flatNodes) == 0 {
		return nil
	}
	frame := t.FrameRect()
	start := 0
	if t.ItemHeight > 0 && t.ScrollOffset > 0 {
		start = int(t.ScrollOffset / t.ItemHeight)
	}
	if start < 0 {
		start = 0
	}
	visible := int(frame.Height/t.ItemHeight) + 1
	if visible < 1 {
		visible = 1
	}
	end := start + visible
	if end > len(t.flatNodes) {
		end = len(t.flatNodes)
	}
	out := make([]meui.AccessibilityVirtualChild, 0, end-start)
	for i := start; i < end; i++ {
		index := i
		node := t.flatNodes[i]
		y := frame.Y + float32(i)*t.ItemHeight - t.ScrollOffset
		x := frame.X + 4 + float32(node.Depth)*16
		an := platform.AccessibilityNode{
			Label: node.Label, Role: "treeitem",
			Bounds:    graphics.NewRect(x, y, frame.Width-8, t.ItemHeight),
			Clickable: true, Selected: i == t.SelectedIndex,
			Expanded: 0,
			Actions:  []platform.AccessibilityAction{platform.AccessibilityActivate},
		}
		if len(node.Children) > 0 {
			if node.Expanded {
				an.Expanded = 1
			} else {
				an.Expanded = -1
			}
		}
		if node.Checkable {
			if node.Checked {
				an.Checked = 1
			} else {
				an.Checked = -1
			}
		}
		out = append(out, meui.AccessibilityVirtualChild{Node: an, Perform: func(action platform.AccessibilityAction) bool {
			if action != platform.AccessibilityActivate {
				return false
			}
			t.SelectedIndex = index
			t.cache.Invalidate()
			t.MarkForRedraw()
			if t.OnItemSelected != nil {
				t.OnItemSelected(index, t.flatNodes[index])
			}
			return true
		}})
	}
	return out
}

func (t *Tree) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if t == nil || !t.Enabled() || action != platform.AccessibilityScroll {
		return false
	}
	t.ScrollOffset += t.ItemHeight * 5
	t.MarkForRedraw()
	return true
}

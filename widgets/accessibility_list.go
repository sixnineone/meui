package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func (l *ListView) AccessibilityNode() platform.AccessibilityNode {
	n := l.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "list"
	}
	n.Actions = append(n.Actions, platform.AccessibilityScroll)
	return n
}

// AccessibilityVirtualChildren exposes visible rows. Publishing only the
// visible range keeps the tree bounded for long lists; scrolling changes the
// range on the next publish.
func (l *ListView) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if l == nil || len(l.Items) == 0 {
		return nil
	}
	start, end := l.visibleItemRange(l.FrameRect())
	if start < 0 {
		start = 0
	}
	if end > len(l.Items) {
		end = len(l.Items)
	}
	frame := l.FrameRect()
	out := make([]meui.AccessibilityVirtualChild, 0, end-start)
	for i := start; i < end; i++ {
		index := i
		y := frame.Y + float32(i)*l.ItemHeight - l.ScrollOffset
		selected := i == l.SelectedIndex || l.selectedIndices[i]
		checked := int8(0)
		if l.CheckableItems {
			if l.ItemChecked[i] {
				checked = 1
			} else {
				checked = -1
			}
		}
		out = append(out, meui.AccessibilityVirtualChild{
			Node: platform.AccessibilityNode{
				Label:     l.Items[i],
				Role:      "option",
				Bounds:    graphics.NewRect(frame.X, y, frame.Width, l.ItemHeight),
				Clickable: true,
				Selected:  selected,
				Checked:   checked,
				Actions:   []platform.AccessibilityAction{platform.AccessibilityActivate},
			},
			Perform: func(action platform.AccessibilityAction) bool {
				if action != platform.AccessibilityActivate {
					return false
				}
				l.SetSelectedIndex(index)
				if l.OnItemSelected != nil {
					l.OnItemSelected(index, l.Items[index])
				}
				return true
			},
		})
	}
	return out
}

func (l *ListView) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if l == nil || !l.Enabled() || action != platform.AccessibilityScroll {
		return false
	}
	step := l.ItemHeight
	if step <= 0 {
		step = listRowHeight()
	}
	l.ScrollOffset += step
	if max := l.maxScrollOffset(); l.ScrollOffset > max {
		l.ScrollOffset = max
	}
	if l.ScrollOffset < 0 {
		l.ScrollOffset = 0
	}
	l.MarkForRedraw()
	return true
}

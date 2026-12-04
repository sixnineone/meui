package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func (m *ContextMenu) AccessibilityNode() platform.AccessibilityNode {
	n := m.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "menu"
	}
	return n
}

func (m *ContextMenu) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if m == nil || len(m.items) == 0 {
		return nil
	}
	frame := m.FrameRect()
	y := frame.Y
	const itemH = 28.0
	out := make([]meui.AccessibilityVirtualChild, 0, len(m.items))
	for i, item := range m.items {
		index := i
		item := item
		h := item.Height
		if h <= 0 {
			h = itemH
		}
		if item.IsSep {
			y += 6
			continue
		}
		node := platform.AccessibilityNode{
			Label:     item.Label,
			Role:      "menuitem",
			Bounds:    graphics.NewRect(frame.X, y, frame.Width, h),
			Disabled:  !item.Enabled && item.Action != nil,
			Clickable: item.Action != nil,
			Hint:      item.Shortcut,
			Actions:   []platform.AccessibilityAction{platform.AccessibilityActivate},
		}
		if item.IsCheck {
			if item.Checked {
				node.Checked = 1
			} else {
				node.Checked = -1
			}
		}
		out = append(out, meui.AccessibilityVirtualChild{
			Node: node,
			Perform: func(action platform.AccessibilityAction) bool {
				if action != platform.AccessibilityActivate || !item.Enabled || item.Action == nil {
					return false
				}
				item.Action()
				if m.OnItemSelected != nil {
					m.OnItemSelected(index, &item)
				}
				return true
			},
		})
		y += h
	}
	return out
}

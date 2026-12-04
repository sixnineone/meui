package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func (t *TabPanel) AccessibilityNode() platform.AccessibilityNode {
	n := t.BaseContainer.AccessibilityNode()
	if n.Role == "" {
		n.Role = "tablist"
	}
	return n
}

// AccessibilityVirtualChildren exposes each tab as a semantic node. Tabs are
// data, not widgets, so without this a screen reader sees only the active page.
func (t *TabPanel) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if t == nil || len(t.tabs) == 0 {
		return nil
	}
	frame := t.FrameRect()
	barH := t.tabBarHeight()
	tabW := frame.Width / float32(len(t.tabs))
	out := make([]meui.AccessibilityVirtualChild, 0, len(t.tabs))
	for i, tab := range t.tabs {
		index := i
		rect := graphics.NewRect(frame.X+float32(i)*tabW, frame.Y, tabW, barH)
		out = append(out, meui.AccessibilityVirtualChild{
			Node: platform.AccessibilityNode{
				Label:     tab.Title,
				Role:      "tab",
				Bounds:    rect,
				Clickable: true,
				Selected:  i == t.activeTab,
				Actions:   []platform.AccessibilityAction{platform.AccessibilityActivate},
			},
			Perform: func(action platform.AccessibilityAction) bool {
				if action != platform.AccessibilityActivate {
					return false
				}
				t.SetActiveTab(index)
				return true
			},
		})
	}
	return out
}

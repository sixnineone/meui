package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/platform"
)

func (r *NavigationRail) AccessibilityNode() platform.AccessibilityNode {
	n := r.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "navigation"
	}
	return n
}

func (r *NavigationRail) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if r == nil || len(r.items) == 0 {
		return nil
	}
	out := make([]meui.AccessibilityVirtualChild, 0, len(r.items))
	for i, item := range r.items {
		index := i
		ir, _ := r.ItemRect(i)
		out = append(out, meui.AccessibilityVirtualChild{
			Node: platform.AccessibilityNode{
				Label: item.Label, Role: "tab", Bounds: ir,
				Clickable: !item.Disabled, Disabled: item.Disabled,
				Selected: i == r.selected,
				Actions:  []platform.AccessibilityAction{platform.AccessibilityActivate},
			},
			Perform: func(action platform.AccessibilityAction) bool {
				if action != platform.AccessibilityActivate || item.Disabled {
					return false
				}
				return r.SetSelected(index)
			},
		})
	}
	return out
}

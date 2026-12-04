package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func (s *TabStrip) AccessibilityNode() platform.AccessibilityNode {
	n := s.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "tablist"
	}
	if n.Label == "" {
		n.Label = s.SelectedLabel()
	}
	return n
}

func (s *TabStrip) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if s == nil || len(s.items) == 0 {
		return nil
	}
	out := make([]meui.AccessibilityVirtualChild, 0, len(s.items))
	origin := graphics.NewPoint(s.FrameRect().X, s.FrameRect().Y)
	if p, ok := any(s).(interface {
		PointToRoot(float32, float32) graphics.Point
	}); ok {
		origin = p.PointToRoot(0, 0)
	}
	for i, item := range s.items {
		index := i
		r, _ := s.ItemRect(i)
		out = append(out, meui.AccessibilityVirtualChild{
			Node: platform.AccessibilityNode{
				Label:     item.Label,
				Role:      "tab",
				Bounds:    graphics.NewRect(origin.X+r.X, origin.Y+r.Y, r.Width, r.Height),
				Clickable: !item.Disabled,
				Disabled:  item.Disabled,
				Selected:  i == s.selected,
				Actions:   []platform.AccessibilityAction{platform.AccessibilityActivate},
			},
			Perform: func(action platform.AccessibilityAction) bool {
				if action != platform.AccessibilityActivate || item.Disabled {
					return false
				}
				s.SetSelected(index)
				return true
			},
		})
	}
	return out
}

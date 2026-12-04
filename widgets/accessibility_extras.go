package widgets

import (
	"fmt"
	"strings"

	"github.com/sixnineone/meui/platform"
)

func (s *StatusBar) AccessibilityNode() platform.AccessibilityNode {
	n := s.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "status"
	}
	if n.Label == "" {
		if s.tempMessage != "" {
			n.Label = s.tempMessage
		} else if len(s.Sections) > 0 {
			n.Label = strings.Join(s.Sections, " · ")
		} else {
			n.Label = s.Text
		}
	}
	n.Focusable = false
	return n
}

func (p *ProgressBar) AccessibilityNode() platform.AccessibilityNode {
	n := p.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "progressbar"
	}
	if n.Value == "" {
		n.Value = fmt.Sprintf("%.0f of %.0f", p.Value, p.Maximum)
	}
	n.Focusable = false
	return n
}

func (s *SpinBox) AccessibilityNode() platform.AccessibilityNode {
	n := s.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "spinbutton"
	}
	if n.Value == "" {
		n.Value = fmt.Sprintf("%.*f", s.Decimals, s.Value)
	}
	n.Clickable = true
	n.Focusable = true
	n.Actions = []platform.AccessibilityAction{platform.AccessibilityIncrement, platform.AccessibilityDecrement}
	return n
}

func (s *SpinBox) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if s == nil || !s.Enabled() {
		return false
	}
	switch action {
	case platform.AccessibilityIncrement:
		s.increment()
		return true
	case platform.AccessibilityDecrement:
		s.decrement()
		return true
	}
	return false
}

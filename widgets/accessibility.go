package widgets

import (
	"fmt"

	"github.com/sixnineone/meui/platform"
)

// Default semantics for the common widgets. An explicit
// SetAccessibilityLabel/Role on the widget wins; these methods only fill the
// gap so a typical button, field or toggle is announced without app code.

func (b *Button) AccessibilityNode() platform.AccessibilityNode {
	n := b.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "button"
	}
	if n.Label == "" {
		n.Label = b.Text
	}
	if !n.Clickable {
		n.Clickable = true
	}
	if b.Checkable {
		n.Checked = boolState(b.Toggled)
	}
	if len(n.Actions) == 0 {
		n.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
	}
	return n
}

func (c *CheckBox) AccessibilityNode() platform.AccessibilityNode {
	n := c.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "checkbox"
	}
	if n.Label == "" {
		n.Label = c.Text
	}
	n.Checked = boolState(c.Checked)
	n.Clickable = true
	n.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
	return n
}

func (s *Switch) AccessibilityNode() platform.AccessibilityNode {
	n := s.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "switch"
	}
	if n.Label == "" {
		n.Label = s.Text
	}
	n.Checked = boolState(s.Checked)
	n.Clickable = true
	n.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
	return n
}

func (f *TextField) AccessibilityNode() platform.AccessibilityNode {
	n := f.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "textbox"
	}
	if n.Label == "" {
		n.Label = f.Placeholder
	}
	if n.Value == "" {
		n.Value = f.Text
	}
	n.Clickable = true
	if !f.ReadOnly {
		n.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
	}
	return n
}

func (l *Label) AccessibilityNode() platform.AccessibilityNode {
	n := l.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "static"
	}
	if n.Label == "" {
		n.Label = l.Text
	}
	return n
}

func (s *Slider) AccessibilityNode() platform.AccessibilityNode {
	n := s.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "slider"
	}
	if n.Label == "" {
		n.Label = fmt.Sprintf("Slider %g to %g", s.Minimum, s.Maximum)
	}
	if n.Value == "" {
		n.Value = fmt.Sprintf("%g", s.Value)
	}
	n.Clickable = true
	if len(n.Actions) == 0 {
		n.Actions = []platform.AccessibilityAction{
			platform.AccessibilityIncrement,
			platform.AccessibilityDecrement,
		}
	}
	return n
}

func boolState(v bool) int8 {
	if v {
		return 1
	}
	return -1
}

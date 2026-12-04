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
		if n.Label == "" {
			n.Label = b.Icon
		}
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

// PerformAccessibilityAction is the widget side of screen-reader input. It
// mirrors the pointer/keyboard activation path closely enough that invisible
// users get the same state changes.

func (b *Button) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if b == nil || !b.Enabled() {
		return false
	}
	if action != platform.AccessibilityActivate {
		return false
	}
	if b.Checkable {
		b.toggleToggled()
	}
	if b.OnClicked != nil {
		b.OnClicked()
	}
	b.MarkForRedraw()
	return true
}

func (c *CheckBox) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if c == nil || !c.Enabled() || action != platform.AccessibilityActivate {
		return false
	}
	c.SetChecked(!c.Checked)
	return true
}

func (s *Switch) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if s == nil || !s.Enabled() || action != platform.AccessibilityActivate {
		return false
	}
	s.SetChecked(!s.Checked)
	return true
}

func (f *TextField) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if f == nil || !f.Enabled() || action != platform.AccessibilityActivate {
		return false
	}
	if w := f.Window(); w != nil {
		w.SetFocusedChild(f)
	}
	f.SetFocused(true)
	f.MarkForRedraw()
	return true
}

func (s *Slider) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if s == nil || !s.Enabled() {
		return false
	}
	step := s.StepSize
	if step <= 0 {
		step = (s.Maximum - s.Minimum) / 20
	}
	old := s.Value
	switch action {
	case platform.AccessibilityIncrement:
		s.SetValue(s.Value + step)
	case platform.AccessibilityDecrement:
		s.SetValue(s.Value - step)
	default:
		return false
	}
	if s.Value != old && s.OnValueChanged != nil {
		s.OnValueChanged(s.Value)
	}
	return s.Value != old
}

func (r *RadioButton) AccessibilityNode() platform.AccessibilityNode {
	n := r.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "radio"
	}
	if n.Label == "" {
		n.Label = r.Text
	}
	n.Selected = r.Selected
	n.Clickable = true
	n.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
	return n
}

func (r *RadioButton) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if r == nil || !r.Enabled() || action != platform.AccessibilityActivate {
		return false
	}
	if r.Selected {
		return true
	}
	r.SetSelected(true)
	return true
}

func (c *ComboBox) AccessibilityNode() platform.AccessibilityNode {
	n := c.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "combobox"
	}
	label := c.PlaceholderText
	if c.SelectedIndex >= 0 && c.SelectedIndex < len(c.Options) {
		label = c.Options[c.SelectedIndex]
	}
	if n.Label == "" {
		n.Label = label
	}
	if n.Value == "" {
		n.Value = label
	}
	n.Expanded = 0
	if c.Expanded {
		n.Expanded = 1
	} else {
		n.Expanded = -1
	}
	n.Clickable = true
	n.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
	return n
}

func (c *ComboBox) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if c == nil || !c.Enabled() || action != platform.AccessibilityActivate {
		return false
	}
	c.SetExpanded(!c.Expanded)
	return true
}

func (t *TextArea) AccessibilityNode() platform.AccessibilityNode {
	n := t.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "textbox"
	}
	if n.Label == "" {
		n.Label = t.Placeholder
	}
	if n.Value == "" {
		n.Value = t.Value
	}
	n.Clickable = true
	if !t.ReadOnly {
		n.Actions = []platform.AccessibilityAction{platform.AccessibilityActivate}
	}
	return n
}

func (t *TextArea) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if t == nil || !t.Enabled() {
		return false
	}
	switch action {
	case platform.AccessibilityActivate, platform.AccessibilityFocus:
		if w := t.Window(); w != nil {
			w.SetFocusedChild(t)
		}
		t.OnFocus()
		return true
	}
	return false
}

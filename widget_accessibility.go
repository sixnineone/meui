package meui

import "github.com/sixnineone/meui/platform"

// SetAccessibilityLabel sets the name announced by a screen reader. It is
// separate from visible text so an icon-only button can still have a name.
func (w *BaseWidget) SetAccessibilityLabel(label string) *BaseWidget {
	w.a11yLabel = label
	w.MarkForRedraw()
	return w
}

// AccessibilityLabel returns the configured screen-reader label.
func (w *BaseWidget) AccessibilityLabel() string { return w.a11yLabel }

// SetAccessibilityRole sets the semantics role (button, heading, textbox,
// tab, static, …). An empty role with a label is treated as static text.
func (w *BaseWidget) SetAccessibilityRole(role string) *BaseWidget {
	w.a11yRole = role
	w.MarkForRedraw()
	return w
}

// AccessibilityRole returns the configured semantics role.
func (w *BaseWidget) AccessibilityRole() string { return w.a11yRole }

// SetAccessibilityHint sets the action hint ("Opens settings").
func (w *BaseWidget) SetAccessibilityHint(hint string) *BaseWidget {
	w.a11yHint = hint
	return w
}

// SetAccessibilityValue sets the current value/state text (a slider value,
// a selected item, a text field's contents).
func (w *BaseWidget) SetAccessibilityValue(value string) *BaseWidget {
	w.a11yValue = value
	w.MarkForRedraw()
	return w
}

// SetAccessibilityClickable marks the node as activatable.
func (w *BaseWidget) SetAccessibilityClickable(clickable bool) *BaseWidget {
	w.a11yClickable = clickable
	return w
}

// SetAccessibilityChecked sets the tri-state checked value: -1 unchecked,
// 0 mixed/unknown, 1 checked.
func (w *BaseWidget) SetAccessibilityChecked(checked int8) *BaseWidget {
	w.a11yChecked = checked
	return w
}

// SetAccessibilityExpanded sets the expanded state: -1 collapsed, 0 unknown,
// 1 expanded.
func (w *BaseWidget) SetAccessibilityExpanded(expanded int8) *BaseWidget {
	w.a11yExpanded = expanded
	return w
}

// SetAccessibilitySelected marks a tab/list item as selected.
func (w *BaseWidget) SetAccessibilitySelected(selected bool) *BaseWidget {
	w.a11ySelected = selected
	return w
}

// SetAccessibilityActions replaces the supported action list.
func (w *BaseWidget) SetAccessibilityActions(actions ...platform.AccessibilityAction) *BaseWidget {
	w.a11yActions = append(w.a11yActions[:0], actions...)
	return w
}

// AccessibilityNode implements the optional provider consumed by
// AccessibilityTree. Bounds and absolute coordinates are filled by the tree
// walker, which owns coordinate conversion.
func (w *BaseWidget) AccessibilityNode() platform.AccessibilityNode {
	if w == nil {
		return platform.AccessibilityNode{}
	}
	return platform.AccessibilityNode{
		Label:     w.a11yLabel,
		Role:      w.a11yRole,
		Value:     w.a11yValue,
		Hint:      w.a11yHint,
		Clickable: w.a11yClickable,
		Selected:  w.a11ySelected,
		Checked:   w.a11yChecked,
		Expanded:  w.a11yExpanded,
		Actions:   append([]platform.AccessibilityAction(nil), w.a11yActions...),
	}
}

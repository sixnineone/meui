package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/platform"
)

func TestCommonWidgetAccessibilityDefaults(t *testing.T) {
	button := NewButton()
	button.SetText("Save")
	n := button.AccessibilityNode()
	if n.Role != "button" || n.Label != "Save" || !n.Clickable {
		t.Fatalf("button = %#v", n)
	}
	if len(n.Actions) != 1 || n.Actions[0] != platform.AccessibilityActivate {
		t.Fatalf("button actions = %#v", n.Actions)
	}

	button.SetAccessibilityLabel("Save changes")
	if got := button.AccessibilityNode().Label; got != "Save changes" {
		t.Fatalf("explicit label = %q", got)
	}

	check := NewCheckBox()
	check.SetText("Remember me")
	check.SetChecked(true)
	n = check.AccessibilityNode()
	if n.Role != "checkbox" || n.Label != "Remember me" || n.Checked != 1 {
		t.Fatalf("checkbox = %#v", n)
	}

	field := NewTextField()
	field.Placeholder = "Email"
	field.Text = "a@b.c"
	n = field.AccessibilityNode()
	if n.Role != "textbox" || n.Label != "Email" || n.Value != "a@b.c" {
		t.Fatalf("textfield = %#v", n)
	}

	slider := NewSlider()
	slider.SetValue(30)
	n = slider.AccessibilityNode()
	if n.Role != "slider" || n.Value != "30" {
		t.Fatalf("slider = %#v", n)
	}
	if len(n.Actions) != 2 {
		t.Fatalf("slider actions = %#v", n.Actions)
	}

	label := NewLabel()
	label.Text = "Heading"
	if n := label.AccessibilityNode(); n.Role != "static" || n.Label != "Heading" {
		t.Fatalf("label = %#v", n)
	}

	// The tree builder sees the widget overrides, not just BaseWidget metadata.
	nodes := meui.AccessibilityTree(button)
	if len(nodes) != 1 || nodes[0].Role != "button" || nodes[0].Label != "Save changes" {
		t.Fatalf("tree = %#v", nodes)
	}
}

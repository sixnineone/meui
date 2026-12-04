package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestPerformAccessibilityAction(t *testing.T) {
	root := meui.NewWindow()
	button := NewButton().SetText("Save")
	button.SetFrameRect(graphics.NewRect(0, 0, 80, 30))
	check := NewCheckBox().SetText("Remember")
	check.SetFrameRect(graphics.NewRect(0, 40, 120, 30))
	field := NewTextField()
	field.Placeholder = "Search"
	field.SetFrameRect(graphics.NewRect(0, 120, 160, 30))
	slider := NewSlider()
	slider.SetFrameRect(graphics.NewRect(0, 80, 120, 30))
	root.AddChild(button)
	root.AddChild(check)
	root.AddChild(field)
	root.AddChild(slider)

	clicked := 0
	button.SetOnClicked(func() { clicked++ })
	check.SetOnCheckChanged(func(bool) {})

	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	find := func(label string) string {
		for _, n := range nodes {
			if n.Label == label {
				return n.ID
			}
		}
		t.Fatalf("no node labelled %q in %#v", label, nodes)
		return ""
	}

	if !meui.PerformAccessibilityAction(root, find("Save"), platform.AccessibilityActivate) {
		t.Fatal("button action not performed")
	}
	if clicked != 1 {
		t.Fatalf("OnClicked fired %d times", clicked)
	}
	if !meui.PerformAccessibilityAction(root, find("Search"), platform.AccessibilityActivate) {
		t.Fatal("text field focus action not performed")
	}
	if !field.Focused {
		t.Fatal("text field did not receive focus")
	}
	if !meui.PerformAccessibilityAction(root, find("Remember"), platform.AccessibilityActivate) {
		t.Fatal("checkbox action not performed")
	}
	if !check.Checked {
		t.Fatal("checkbox did not toggle")
	}

	before := slider.Value
	if !meui.PerformAccessibilityAction(root, find("Slider 0 to 100"), platform.AccessibilityIncrement) {
		t.Fatal("slider increment not performed")
	}
	if slider.Value <= before {
		t.Fatalf("slider value = %g, want > %g", slider.Value, before)
	}
}

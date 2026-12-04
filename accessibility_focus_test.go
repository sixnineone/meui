package meui

import (
	"testing"

	"github.com/sixnineone/meui/platform"
)

func TestAccessibilityFocusAction(t *testing.T) {
	root := NewWindow()
	w := NewBaseWidget()
	w.SetFrameRect(root.FrameRect())
	w.SetTabIndex(0)
	w.SetAccessibilityLabel("Field")
	w.SetAccessibilityRole("textbox")
	root.AddChild(w)

	nodes, _ := AccessibilityTreeWithIndex(root)
	var id string
	for _, n := range nodes {
		if n.Label == "Field" {
			id = n.ID
			if !n.Focusable {
				t.Fatal("node not marked focusable")
			}
		}
	}
	if id == "" {
		t.Fatalf("field node missing: %#v", nodes)
	}
	if !PerformAccessibilityAction(root, id, platform.AccessibilityFocus) {
		t.Fatal("focus action not performed")
	}
	if !w.Focused() {
		t.Fatal("widget not focused")
	}
}

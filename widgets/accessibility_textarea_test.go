package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestTextAreaAccessibility(t *testing.T) {
	root := meui.NewWindow()
	ta := NewTextArea()
	ta.Placeholder = "Notes"
	ta.Value = "hello"
	ta.SetFrameRect(graphics.NewRect(0, 0, 200, 80))
	root.AddChild(ta)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	for _, n := range nodes {
		if n.Role == "textbox" && n.Value == "hello" {
			if !n.Clickable {
				t.Fatal("text area not clickable")
			}
			if !meui.PerformAccessibilityAction(root, n.ID, platform.AccessibilityFocus) {
				t.Fatal("focus action failed")
			}
			if !ta.Focused {
				t.Fatal("text area not focused")
			}
			return
		}
	}
	t.Fatalf("text area node missing: %#v", nodes)
}

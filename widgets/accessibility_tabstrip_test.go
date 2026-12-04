package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestTabStripVirtualAccessibility(t *testing.T) {
	root := meui.NewWindow()
	strip := NewTabStrip()
	strip.SetItems([]TabStripItem{{Label: "One"}, {Label: "Two"}, {Label: "Off", Disabled: true}})
	strip.SetFrameRect(graphics.NewRect(0, 0, 300, 40))
	root.AddChild(strip)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var id string
	for _, n := range nodes {
		if n.Role == "tab" && n.Label == "Two" {
			id = n.ID
		}
	}
	if id == "" {
		t.Fatalf("tab strip nodes missing: %#v", nodes)
	}
	if !meui.PerformAccessibilityAction(root, id, platform.AccessibilityActivate) {
		t.Fatal("tab strip activation failed")
	}
	if strip.Selected() != 1 {
		t.Fatalf("selected = %d", strip.Selected())
	}
}

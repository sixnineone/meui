package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestTabPanelVirtualAccessibility(t *testing.T) {
	root := meui.NewWindow()
	panel := NewTabPanel()
	panel.SetFrameRect(graphics.NewRect(0, 0, 400, 300))
	panel.AddTab("One", NewLabel().SetText("first"))
	panel.AddTab("Two", NewLabel().SetText("second"))
	root.AddChild(panel)

	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var id string
	for _, n := range nodes {
		if n.Role == "tab" && n.Label == "Two" {
			id = n.ID
		}
	}
	if id == "" {
		t.Fatalf("tab nodes missing: %#v", nodes)
	}
	if !meui.PerformAccessibilityAction(root, id, platform.AccessibilityActivate) {
		t.Fatal("tab activation failed")
	}
	if panel.ActiveTab() != 1 {
		t.Fatalf("active tab = %d, want 1", panel.ActiveTab())
	}
}

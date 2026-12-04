package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestContextMenuAccessibility(t *testing.T) {
	root := meui.NewWindow()
	menu := NewContextMenu()
	menu.SetFrameRect(graphics.NewRect(0, 0, 180, 100))
	clicked := 0
	menu.SetItems([]MenuItem{
		{Label: "Open", Enabled: true, Action: func() { clicked++ }},
		{Label: "Disabled", Enabled: false, Action: func() {}},
		{Label: "Check", Enabled: true, IsCheck: true, Checked: true, Action: func() {}},
	})
	root.AddChild(menu)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var id string
	for _, n := range nodes {
		if n.Role == "menuitem" && n.Label == "Open" {
			id = n.ID
		}
	}
	if id == "" {
		t.Fatalf("menu item missing: %#v", nodes)
	}
	if !meui.PerformAccessibilityAction(root, id, platform.AccessibilityActivate) {
		t.Fatal("menu action failed")
	}
	if clicked != 1 {
		t.Fatalf("action fired %d times", clicked)
	}
}

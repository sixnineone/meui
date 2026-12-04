package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestListViewVirtualAccessibility(t *testing.T) {
	root := meui.NewWindow()
	list := NewListView()
	list.SetFrameRect(graphics.NewRect(0, 0, 200, 120))
	list.SetItems([]string{"Alpha", "Beta", "Gamma"})
	root.AddChild(list)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var id string
	for _, n := range nodes {
		if n.Role == "option" && n.Label == "Beta" {
			id = n.ID
		}
	}
	if id == "" {
		t.Fatalf("option node missing: %#v", nodes)
	}
	if !meui.PerformAccessibilityAction(root, id, platform.AccessibilityActivate) {
		t.Fatal("activation failed")
	}
	if list.SelectedIndex != 1 {
		t.Fatalf("selected index = %d, want 1", list.SelectedIndex)
	}
}

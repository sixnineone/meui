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

func TestListAndTableScrollActions(t *testing.T) {
	root := meui.NewWindow()
	list := NewListView()
	list.SetFrameRect(graphics.NewRect(0, 0, 200, 40))
	list.SetItems([]string{"a", "b", "c", "d", "e"})
	root.AddChild(list)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var listID string
	for _, n := range nodes {
		if n.Role == "list" {
			listID = n.ID
		}
	}
	if listID == "" || !meui.PerformAccessibilityAction(root, listID, platform.AccessibilityScroll) {
		t.Fatal("list scroll action failed")
	}
	if list.ScrollOffset <= 0 {
		t.Fatalf("list offset = %v", list.ScrollOffset)
	}

	table := NewTable()
	table.SetFrameRect(graphics.NewRect(0, 40, 200, 80))
	table.SetColumns([]string{"A"})
	table.SetRows([][]TableCell{{{Text: "1"}}, {{Text: "2"}}, {{Text: "3"}}, {{Text: "4"}}, {{Text: "5"}}, {{Text: "6"}}})
	root.AddChild(table)
	nodes, _ = meui.AccessibilityTreeWithIndex(root)
	var tableID string
	for _, n := range nodes {
		if n.Role == "table" {
			tableID = n.ID
		}
	}
	if tableID == "" || !meui.PerformAccessibilityAction(root, tableID, platform.AccessibilityScroll) {
		t.Fatal("table scroll action failed")
	}
	if table.ScrollOffset <= 0 {
		t.Fatalf("table offset = %v", table.ScrollOffset)
	}
}

package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestDataTablePublishesCellsAndActions(t *testing.T) {
	root := meui.NewWindow()
	dt := NewDataTable()
	dt.SetFrameRect(graphics.NewRect(0, 0, 420, 200))
	dt.SetColumns([]DataColumn{{Label: "Service", Width: 200}, {Label: "Status", Width: 160}})
	dt.SetRows([]DataRow{
		{Cells: []DataCell{{Text: "api-gateway"}, {Text: "ok"}}},
		{Cells: []DataCell{{Text: "billing"}, {Text: "warn"}}},
	})
	root.AddChild(dt)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	headers, cells := 0, 0
	var cellID string
	for _, n := range nodes {
		switch n.Role {
		case "columnheader":
			headers++
		case "gridcell":
			cells++
			if n.Label == "billing" {
				cellID = n.ID
			}
		}
	}
	if headers != 2 || cells != 4 {
		t.Fatalf("headers=%d cells=%d nodes=%#v", headers, cells, nodes)
	}
	if cellID == "" || !meui.PerformAccessibilityAction(root, cellID, platform.AccessibilityActivate) {
		t.Fatal("cell action failed")
	}
	if dt.SelectedRow != 1 {
		t.Fatalf("selected row = %d, want 1", dt.SelectedRow)
	}
}

func TestTreePublishesRowsAndActions(t *testing.T) {
	root := meui.NewWindow()
	tree := NewTree()
	tree.SetFrameRect(graphics.NewRect(0, 0, 240, 180))
	r := &TreeNode{Label: "workspace", Expanded: true}
	r.Children = append(r.Children, &TreeNode{Label: "production", Expanded: true})
	r.Children[0].Children = append(r.Children[0].Children, &TreeNode{Label: "api-gateway"})
	tree.SetRoot(r)
	root.AddChild(tree)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var apiID string
	rows := 0
	for _, n := range nodes {
		if n.Role == "treeitem" {
			rows++
			if n.Label == "api-gateway" {
				apiID = n.ID
			}
		}
	}
	if rows < 3 || apiID == "" {
		t.Fatalf("tree rows=%d nodes=%#v", rows, nodes)
	}
	if !meui.PerformAccessibilityAction(root, apiID, platform.AccessibilityActivate) {
		t.Fatal("tree activation failed")
	}
	if tree.SelectedIndex < 0 || tree.flatNodes[tree.SelectedIndex].Label != "api-gateway" {
		t.Fatalf("selected %d", tree.SelectedIndex)
	}
}

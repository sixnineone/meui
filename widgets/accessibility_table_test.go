package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestTableVirtualAccessibility(t *testing.T) {
	root := meui.NewWindow()
	table := NewTable()
	table.SetFrameRect(graphics.NewRect(0, 0, 300, 200))
	table.SetColumns([]string{"Name", "Value"})
	table.SetRows([][]TableCell{
		{{Text: "Alpha"}, {Text: "1"}},
		{{Text: "Beta"}, {Text: "2"}},
	})
	root.AddChild(table)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var id string
	headers := 0
	for _, n := range nodes {
		if n.Role == "columnheader" {
			headers++
		}
		if n.Role == "gridcell" && n.Label == "2" {
			id = n.ID
		}
	}
	if headers != 2 || id == "" {
		t.Fatalf("table nodes missing: headers=%d %#v", headers, nodes)
	}
	if !meui.PerformAccessibilityAction(root, id, platform.AccessibilityActivate) {
		t.Fatal("cell activation failed")
	}
	if !table.SelectedRows[1] {
		t.Fatal("row not selected")
	}
}

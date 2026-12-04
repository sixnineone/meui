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
	for _, n := range nodes {
		if n.Role == "row" && n.Label == "Beta | 2" {
			id = n.ID
		}
	}
	if id == "" {
		t.Fatalf("row node missing: %#v", nodes)
	}
	if !meui.PerformAccessibilityAction(root, id, platform.AccessibilityActivate) {
		t.Fatal("row activation failed")
	}
	if !table.SelectedRows[1] {
		t.Fatal("row not selected")
	}
}

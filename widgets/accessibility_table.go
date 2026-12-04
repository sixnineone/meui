package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func (t *Table) AccessibilityNode() platform.AccessibilityNode {
	n := t.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "table"
	}
	n.Actions = append(n.Actions, platform.AccessibilityScroll)
	return n
}

// AccessibilityVirtualChildren exposes visible rows. Cell-level semantics need
// a hierarchical virtual model; row labels and selection are the useful first
// step for a screen reader scanning a table.
func (t *Table) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if t == nil || len(t.Rows) == 0 || len(t.Columns) == 0 || t.RowHeight <= 0 {
		return nil
	}
	frame := t.FrameRect()
	widths := t.colWidths
	if len(widths) != len(t.Columns) {
		widths = make([]float32, len(t.Columns))
		w := frame.Width / float32(len(t.Columns))
		for i := range widths {
			widths[i] = w
		}
	}
	var out []meui.AccessibilityVirtualChild
	x := frame.X
	for c, label := range t.Columns {
		out = append(out, meui.AccessibilityVirtualChild{Node: platform.AccessibilityNode{
			Label: label, Role: "columnheader",
			Bounds: graphics.NewRect(x, frame.Y, widths[c], t.HeaderHeight),
		}})
		x += widths[c]
	}
	start := int(t.ScrollOffset / t.RowHeight)
	if start < 0 {
		start = 0
	}
	if start > len(t.Rows) {
		start = len(t.Rows)
	}
	visible := int((frame.Height - t.HeaderHeight) / t.RowHeight)
	if visible < 1 {
		visible = 1
	}
	end := start + visible + 1
	if end > len(t.Rows) {
		end = len(t.Rows)
	}
	for r := start; r < end; r++ {
		row, rowIndex := t.Rows[r], r
		y := frame.Y + t.HeaderHeight + float32(r)*t.RowHeight - t.ScrollOffset
		x := frame.X
		for c := 0; c < len(t.Columns) && c < len(row); c++ {
			cell := row[c]
			col, cellPtr := c, &t.Rows[rowIndex][c]
			out = append(out, meui.AccessibilityVirtualChild{
				Node: platform.AccessibilityNode{
					Label: cell.Text, Role: "gridcell",
					Bounds: graphics.NewRect(x, y, widths[c], t.RowHeight), Clickable: true,
					Selected: t.SelectedRows[rowIndex],
					Actions:  []platform.AccessibilityAction{platform.AccessibilityActivate},
				},
				Perform: func(action platform.AccessibilityAction) bool {
					if action != platform.AccessibilityActivate {
						return false
					}
					if t.SelectedRows == nil {
						t.SelectedRows = map[int]bool{}
					}
					t.SelectedRows[rowIndex] = true
					t.LastClickedRow = rowIndex
					t.SelectedCol = col
					if t.OnCellSelected != nil {
						t.OnCellSelected(rowIndex, col, cellPtr)
					}
					t.MarkForRedraw()
					return true
				},
			})
			x += widths[c]
		}
	}
	return out
}

func (t *Table) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if t == nil || !t.Enabled() || action != platform.AccessibilityScroll {
		return false
	}
	t.ScrollOffset += t.RowHeight * 5
	max := float32(len(t.Rows))*t.RowHeight - (t.FrameRect().Height - t.HeaderHeight)
	if max < 0 {
		max = 0
	}
	if t.ScrollOffset > max {
		t.ScrollOffset = max
	}
	if t.ScrollOffset < 0 {
		t.ScrollOffset = 0
	}
	t.MarkForRedraw()
	return true
}

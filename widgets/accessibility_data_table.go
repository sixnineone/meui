package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func (dt *DataTable) AccessibilityNode() platform.AccessibilityNode {
	n := dt.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "table"
	}
	n.Actions = append(n.Actions, platform.AccessibilityScroll)
	return n
}

func (dt *DataTable) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if dt == nil || len(dt.Columns) == 0 || len(dt.Rows) == 0 {
		return nil
	}
	frame := dt.FrameRect()
	widths := dt.getColWidths(frame.Width)
	x := frame.X
	out := make([]meui.AccessibilityVirtualChild, 0, len(dt.Columns))
	for i, col := range dt.Columns {
		out = append(out, meui.AccessibilityVirtualChild{Node: platform.AccessibilityNode{
			Label: col.Label, Role: "columnheader",
			Bounds: graphics.NewRect(x, frame.Y, widths[i], dt.HeaderHeight),
		}})
		x += widths[i]
	}
	start, end := dt.visibleRowRange(frame)
	if start < 0 {
		start = 0
	}
	if end > len(dt.Rows) {
		end = len(dt.Rows)
	}
	for r := start; r < end; r++ {
		row, rowIndex := dt.Rows[r], r
		y := frame.Y + dt.headerHeight() - dt.ScrollOffset + float32(r)*dt.RowHeight
		x := frame.X
		for c := 0; c < len(dt.Columns) && c < len(row.Cells); c++ {
			cell := row.Cells[c]
			col := c
			out = append(out, meui.AccessibilityVirtualChild{
				Node: platform.AccessibilityNode{
					Label: cell.Text, Role: "gridcell",
					Bounds:    graphics.NewRect(x, y, widths[c], dt.RowHeight),
					Clickable: true, Selected: dt.SelectedRow == rowIndex,
					Actions: []platform.AccessibilityAction{platform.AccessibilityActivate},
				},
				Perform: func(action platform.AccessibilityAction) bool {
					if action != platform.AccessibilityActivate {
						return false
					}
					dt.SelectedRow = rowIndex
					dt.MarkForRedraw()
					if dt.OnCellSelected != nil {
						dt.OnCellSelected(rowIndex, col)
					}
					if dt.OnCellClicked != nil {
						dt.OnCellClicked(rowIndex, col, &dt.Rows[rowIndex].Cells[col])
					}
					return true
				},
			})
			x += widths[c]
		}
	}
	return out
}

func (dt *DataTable) PerformAccessibilityAction(action platform.AccessibilityAction) bool {
	if dt == nil || !dt.Enabled() || action != platform.AccessibilityScroll {
		return false
	}
	dt.OnKeyDown(platform.KeyPageDown, 0)
	return true
}

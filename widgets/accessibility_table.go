package widgets

import (
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func (t *Table) AccessibilityNode() platform.AccessibilityNode {
	n := t.BaseWidget.AccessibilityNode()
	if n.Role == "" {
		n.Role = "table"
	}
	return n
}

// AccessibilityVirtualChildren exposes visible rows. Cell-level semantics need
// a hierarchical virtual model; row labels and selection are the useful first
// step for a screen reader scanning a table.
func (t *Table) AccessibilityVirtualChildren() []meui.AccessibilityVirtualChild {
	if t == nil || len(t.Rows) == 0 || t.RowHeight <= 0 {
		return nil
	}
	frame := t.FrameRect()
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
	out := make([]meui.AccessibilityVirtualChild, 0, end-start)
	for i := start; i < end; i++ {
		index := i
		parts := make([]string, 0, len(t.Rows[i]))
		for _, c := range t.Rows[i] {
			if c.Text != "" {
				parts = append(parts, c.Text)
			}
		}
		y := frame.Y + t.HeaderHeight + float32(i)*t.RowHeight - t.ScrollOffset
		out = append(out, meui.AccessibilityVirtualChild{
			Node: platform.AccessibilityNode{
				Label:     strings.Join(parts, " | "),
				Role:      "row",
				Bounds:    graphics.NewRect(frame.X, y, frame.Width, t.RowHeight),
				Clickable: true,
				Selected:  t.SelectedRows[index],
				Actions:   []platform.AccessibilityAction{platform.AccessibilityActivate},
			},
			Perform: func(action platform.AccessibilityAction) bool {
				if action != platform.AccessibilityActivate {
					return false
				}
				if t.SelectedRows == nil {
					t.SelectedRows = map[int]bool{}
				}
				t.SelectedRows[index] = true
				t.LastClickedRow = index
				if t.OnCellSelected != nil && len(t.Rows[index]) > 0 {
					t.OnCellSelected(index, 0, &t.Rows[index][0])
				}
				t.MarkForRedraw()
				return true
			},
		})
	}
	return out
}

package widgets

import (
	"github.com/sixnineone/meui"
)

// StateSnapshotter implementations (see meui.StateSnapshotter). Snapshots
// are JSON-shaped maps; restore is defensive (missing/wrong-typed keys
// leave the field untouched) and never fires change callbacks — it is
// state application, not user editing.

// --- TextField ------------------------------------------------------------

func (t *TextField) Snapshot() map[string]any {
	return map[string]any{
		"text":          t.Text,
		"cursorPos":     float64(t.CursorPos),
		"selectStart":   float64(t.SelectStart),
		"selectEnd":     float64(t.SelectEnd),
		"scrollOffsetX": float64(t.scrollOffsetX),
	}
}

func (t *TextField) RestoreSnapshot(state map[string]any) {
	if s, ok := state["text"].(string); ok {
		t.Text = s
	}
	clamp := func(v float64) int {
		n := int(v)
		if n < 0 {
			return 0
		}
		if n > len(t.Text) {
			return len(t.Text)
		}
		return n
	}
	if v, ok := state["cursorPos"].(float64); ok {
		t.CursorPos = clamp(v)
	}
	if v, ok := state["selectStart"].(float64); ok {
		t.SelectStart = clamp(v)
	}
	if v, ok := state["selectEnd"].(float64); ok {
		t.SelectEnd = clamp(v)
	}
	if t.SelectStart > t.SelectEnd {
		t.SelectStart, t.SelectEnd = t.SelectEnd, t.SelectStart
	}
	t.selectionAnchor = t.SelectStart
	if v, ok := state["scrollOffsetX"].(float64); ok && v >= 0 {
		t.scrollOffsetX = float32(v)
	}
	if t.CursorPos > len(t.Text) {
		t.CursorPos = len(t.Text)
	}
	t.textCache = nil
	t.MarkForRedraw()
}

// --- TextArea -------------------------------------------------------------

func (t *TextArea) Snapshot() map[string]any {
	return map[string]any{
		"value":        t.Value,
		"cursorLine":   float64(t.CursorLine),
		"cursorCol":    float64(t.CursorCol),
		"selectStart":  float64(t.SelectStart),
		"selectEnd":    float64(t.SelectEnd),
		"scrollOffset": float64(t.ScrollOffset),
	}
}

func (t *TextArea) RestoreSnapshot(state map[string]any) {
	if s, ok := state["value"].(string); ok {
		t.Value = s
		t.rebuildLines()
	}
	if v, ok := state["cursorLine"].(float64); ok {
		t.CursorLine = int(v)
	}
	if v, ok := state["cursorCol"].(float64); ok {
		t.CursorCol = int(v)
	}
	// Clamp caret into the document.
	lines := t.contentSlice()
	if len(lines) == 0 {
		t.CursorLine, t.CursorCol = 0, 0
	} else {
		if t.CursorLine < 0 {
			t.CursorLine = 0
		}
		if t.CursorLine >= len(lines) {
			t.CursorLine = len(lines) - 1
		}
		if t.CursorCol < 0 {
			t.CursorCol = 0
		}
		if t.CursorCol > len(lines[t.CursorLine]) {
			t.CursorCol = len(lines[t.CursorLine])
		}
	}
	if v, ok := state["selectStart"].(float64); ok {
		t.SelectStart = int(v)
	}
	if v, ok := state["selectEnd"].(float64); ok {
		t.SelectEnd = int(v)
	}
	if t.SelectStart < 0 {
		t.SelectStart = 0
	}
	if t.SelectEnd > len(t.Value) {
		t.SelectEnd = len(t.Value)
	}
	if t.SelectStart > t.SelectEnd {
		t.SelectStart, t.SelectEnd = t.SelectEnd, t.SelectStart
	}
	if v, ok := state["scrollOffset"].(float64); ok && v >= 0 {
		if t.host != nil {
			t.host.SetOffsets(0, float32(v))
		} else {
			t.ScrollOffset = float32(v)
		}
	}
	t.selectionAnchor = t.SelectStart
	t.cache.Invalidate()
	t.MarkForRedraw()
}

// --- ScrollPane / lists ---------------------------------------------------

func (sp *ScrollPane) Snapshot() map[string]any {
	x, y := sp.host.Offsets()
	return map[string]any{"offsetX": float64(x), "offsetY": float64(y)}
}

func (sp *ScrollPane) RestoreSnapshot(state map[string]any) {
	x, y := sp.host.Offsets()
	if v, ok := state["offsetX"].(float64); ok {
		x = float32(v)
	}
	if v, ok := state["offsetY"].(float64); ok {
		y = float32(v)
	}
	sp.host.SetOffsets(x, y)
}

// --- Toggles --------------------------------------------------------------

func (s *Switch) Snapshot() map[string]any {
	return map[string]any{"checked": s.Checked}
}

func (s *Switch) RestoreSnapshot(state map[string]any) {
	if b, ok := state["checked"].(bool); ok {
		s.SetChecked(b)
	}
}

func (c *CheckBox) Snapshot() map[string]any {
	return map[string]any{"checked": c.Checked}
}

func (c *CheckBox) RestoreSnapshot(state map[string]any) {
	if b, ok := state["checked"].(bool); ok {
		c.SetChecked(b)
	}
}

// --- ListView / ComboBox / TabPanel / Collapsible -------------------------

func (l *ListView) Snapshot() map[string]any {
	return map[string]any{
		"selectedIndex": float64(l.SelectedIndex),
		"scrollOffset":  float64(l.ScrollOffset),
	}
}

func (l *ListView) RestoreSnapshot(state map[string]any) {
	if v, ok := state["selectedIndex"].(float64); ok {
		l.SetSelectedIndex(int(v))
	}
	if v, ok := state["scrollOffset"].(float64); ok {
		l.ScrollOffset = float32(v)
		l.host.SetOffsets(0, float32(v))
	}
	l.MarkForRedraw()
}

func (c *ComboBox) Snapshot() map[string]any {
	return map[string]any{"selectedIndex": float64(c.SelectedIndex)}
}

func (c *ComboBox) RestoreSnapshot(state map[string]any) {
	if v, ok := state["selectedIndex"].(float64); ok {
		c.SetSelectedIndex(int(v))
	}
}

func (t *TabPanel) Snapshot() map[string]any {
	return map[string]any{"activeTab": float64(t.activeTab)}
}

func (t *TabPanel) RestoreSnapshot(state map[string]any) {
	if v, ok := state["activeTab"].(float64); ok {
		t.SetActiveTab(int(v))
	}
}

func (c *Collapsible) Snapshot() map[string]any {
	return map[string]any{"collapsed": c.collapsed}
}

func (c *Collapsible) RestoreSnapshot(state map[string]any) {
	if b, ok := state["collapsed"].(bool); ok {
		c.collapsed = b
		c.MarkForRedraw()
	}
}

// Ensure the interfaces are satisfied at compile time.
var (
	_ meui.StateSnapshotter = (*TextField)(nil)
	_ meui.StateSnapshotter = (*TextArea)(nil)
	_ meui.StateSnapshotter = (*ScrollPane)(nil)
	_ meui.StateSnapshotter = (*Switch)(nil)
	_ meui.StateSnapshotter = (*CheckBox)(nil)
	_ meui.StateSnapshotter = (*ListView)(nil)
	_ meui.StateSnapshotter = (*ComboBox)(nil)
	_ meui.StateSnapshotter = (*TabPanel)(nil)
	_ meui.StateSnapshotter = (*Collapsible)(nil)
)

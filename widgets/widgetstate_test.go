package widgets

import (
	"encoding/json"
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
)

func TestWindowStateRoundTripJSON(t *testing.T) {
	win := meui.NewWindow()
	tf := NewTextField()
	tf.SetText("typed text")
	tf.CursorPos = 5
	tf.SelectStart, tf.SelectEnd = 2, 4
	sw := NewSwitch()
	sw.SetChecked(true)
	cb := NewCheckBox()
	ta := NewTextArea()
	ta.SetText("line one\nline two")
	ta.CursorLine, ta.CursorCol = 1, 4
	ta.SelectStart, ta.SelectEnd = 9, 13

	win.AddChild(tf)
	win.AddChild(sw)
	win.AddChild(cb)
	win.AddChild(ta)

	snap := win.SnapshotWindowState()
	if len(snap) < 3 {
		t.Fatalf("snapshots captured=%d, want >=3 (%v)", len(snap), snap)
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}

	// Fresh tree, same structure.
	win2 := meui.NewWindow()
	tf2 := NewTextField()
	sw2 := NewSwitch()
	cb2 := NewCheckBox()
	ta2 := NewTextArea()
	win2.AddChild(tf2)
	win2.AddChild(sw2)
	win2.AddChild(cb2)
	win2.AddChild(ta2)

	n := win2.RestoreWindowState(decoded)
	if n < 3 {
		t.Fatalf("restored=%d, want >=3", n)
	}
	if tf2.Text != "typed text" || tf2.CursorPos != 5 || tf2.SelectStart != 2 || tf2.SelectEnd != 4 {
		t.Fatalf("textfield restored wrong: %q cursor=%d sel=%d..%d", tf2.Text, tf2.CursorPos, tf2.SelectStart, tf2.SelectEnd)
	}
	if !sw2.Checked {
		t.Fatal("switch not restored checked")
	}
	if ta2.Value != "line one\nline two" || ta2.CursorLine != 1 || ta2.CursorCol != 4 {
		t.Fatalf("textarea restored wrong: %q cursor=(%d,%d)", ta2.Value, ta2.CursorLine, ta2.CursorCol)
	}
}

func TestStateRestoreClamps(t *testing.T) {
	tf := NewTextField()
	tf.Text = "abc"
	tf.RestoreSnapshot(map[string]any{
		"cursorPos":   float64(999),
		"selectStart": float64(-5),
		"selectEnd":   float64(999),
	})
	if tf.CursorPos != 3 || tf.SelectStart != 0 || tf.SelectEnd != 3 {
		t.Fatalf("clamps wrong: cursor=%d sel=%d..%d", tf.CursorPos, tf.SelectStart, tf.SelectEnd)
	}
}

func TestScrollPaneStateRoundTrip(t *testing.T) {
	sp := bouncePane(t, nil)
	sp.host.SetOffsets(0, 300)
	snap := sp.Snapshot()
	sp2 := bouncePane(t, nil)
	sp2.RestoreSnapshot(snap)
	if _, y := sp2.host.Offsets(); y != 300 {
		t.Fatalf("restored offsetY=%v, want 300", y)
	}
	_ = graphics.Rect{}
}

package widgets

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestTextFieldHandleDragMovesOneEdge(t *testing.T) {
	tf := NewTextField()
	tf.SetFrameRect(graphics.NewRect(0, 0, 300, 40))
	tf.SetText("hello world")
	tf.Focused = true
	// Select "hello" (0..5).
	tf.SelectStart, tf.SelectEnd = 0, 5
	tf.CursorPos = 5

	local := graphics.NewRect(0, 0, 300, 40)
	// End handle sits at x for byte 5 ("hello" width).
	endX := tf.selectionHandleX(local, tf.displayPosFor(5))
	hy := tf.handleY(local)
	if got := tf.handleHit(endX, hy); got != 1 {
		t.Fatalf("handleHit at end=%.0f,%0.f -> %d, want 1", endX, hy, got)
	}
	startX := tf.selectionHandleX(local, 0)
	if got := tf.handleHit(startX, hy); got != -1 {
		t.Fatalf("handleHit at start=%.0f -> %d, want -1", startX, got)
	}

	// Drag the END handle right past "hello wo" (8): start edge pinned.
	if !tf.OnMouseDown(endX, hy, 0) {
		t.Fatal("handle press not consumed")
	}
	if tf.handleDrag != 1 {
		t.Fatalf("handleDrag=%d, want 1", tf.handleDrag)
	}
	// Move to roughly byte 8's x.
	tf.OnMouseMove(tf.selectionHandleX(local, 8), hy)
	s, e := tf.selectionBounds()
	if s != 0 {
		t.Fatalf("start edge moved: selection=(%d,%d), want start pinned at 0", s, e)
	}
	if e < 7 || e > 9 {
		t.Fatalf("end edge=%d, want ~8", e)
	}
	tf.OnMouseUp(endX, hy, 0)
	if tf.handleDrag != 0 {
		t.Fatal("handleDrag must clear on release")
	}

	// Drag the START handle right: end pinned.
	s, e = tf.selectionBounds()
	startX = tf.selectionHandleX(local, tf.displayPosFor(s))
	hy = tf.handleY(local)
	tf.OnMouseDown(startX, hy, 0)
	tf.OnMouseMove(tf.selectionHandleX(local, 2), hy)
	s2, e2 := tf.selectionBounds()
	if e2 != e {
		t.Fatalf("end edge moved during start drag: was %d now %d", e, e2)
	}
	if s2 < 1 || s2 > 3 {
		t.Fatalf("start edge=%d, want ~2", s2)
	}
	tf.OnMouseUp(startX, hy, 0)
}

func TestTextFieldNoHandlesWithoutSelection(t *testing.T) {
	tf := NewTextField()
	tf.SetFrameRect(graphics.NewRect(0, 0, 300, 40))
	tf.SetText("abc")
	tf.Focused = true
	tf.SelectStart, tf.SelectEnd = 1, 1 // caret, no selection
	if h := tf.handleHit(20, 30); h != 0 {
		t.Fatalf("handleHit without selection=%d, want 0", h)
	}
	tf.Focused = false
	tf.SelectStart, tf.SelectEnd = 0, 3
	if h := tf.handleHit(20, 30); h != 0 {
		t.Fatalf("handleHit unfocused=%d, want 0", h)
	}
}

func TestTextAreaHandleDragMovesOneEdge(t *testing.T) {
	ta := NewTextArea()
	ta.SetFrameRect(graphics.NewRect(0, 0, 300, 120))
	ta.SetText("alpha beta\ngamma delta")
	ta.Focused = true
	// Select "beta" on line 1: bytes 6..10.
	ta.SelectStart, ta.SelectEnd = 6, 10
	ta.CursorLine, ta.CursorCol = 0, 10

	local := graphics.NewRect(0, 0, 300, 120)
	hx, hy := ta.handlePoint(local, 10)
	if got := ta.handleHitAt(hx, hy); got != 1 {
		t.Fatalf("handleHitAt end=(%.0f,%.0f) -> %d, want 1", hx, hy, got)
	}
	sx, sy := ta.handlePoint(local, 6)
	if got := ta.handleHitAt(sx, sy); got != -1 {
		t.Fatalf("handleHitAt start=(%.0f,%.0f) -> %d, want -1", sx, sy, got)
	}

	// Drag end handle to end of line 1+ (byte ~11 ' ' -> col 11 keeps end ~11).
	if !ta.OnMouseDown(hx, hy, 0) {
		t.Fatal("handle press not consumed")
	}
	// Move far right on the same display line.
	ta.OnMouseMove(sx+400, sy)
	s, e := ta.selectionBounds()
	if s != 6 {
		t.Fatalf("start edge moved: selection=(%d,%d), want start pinned at 6", s, e)
	}
	if e <= 10 {
		t.Fatalf("end edge=%d, want > 10 after drag right", e)
	}
	ta.OnMouseUp(sx+400, sy, 0)
	if ta.handleDrag != 0 {
		t.Fatal("handleDrag must clear on release")
	}
}

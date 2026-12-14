package meui

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

// A QML MouseArea's onDoubleClicked must fire from touch: the arena
// recognizer looks for a DoubleTapTarget ancestor, so MouseArea
// implements OnDoubleTap (forwarding to OnDoubleClicked).
func TestMouseAreaIsDoubleTapTarget(t *testing.T) {
	m := NewMouseArea()
	var _ DoubleTapTarget = m

	fired := 0
	m.OnDoubleClicked = func() { fired++ }
	m.SetFrameRect(graphics.NewRect(0, 0, 100, 50))
	m.OnDoubleTap(50, 25)
	if fired != 1 {
		t.Fatalf("OnDoubleTap did not forward to OnDoubleClicked (fired=%d)", fired)
	}
	// Disabled areas stay silent.
	m.SetEnabled(false)
	m.OnDoubleTap(50, 25)
	if fired != 1 {
		t.Fatalf("disabled MouseArea fired double-tap (fired=%d)", fired)
	}
}

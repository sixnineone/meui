package meui

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestInspectorPickingRecordsHitOnlyWhenEnabled(t *testing.T) {
	win := NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	panel := NewPanel()
	panel.SetFrameRect(graphics.NewRect(10, 10, 200, 100))
	win.AddChild(panel)

	// Disabled: no picking recorded.
	t.Setenv("MEUI_INSPECTOR", "")
	win.handleMouseDown(50, 50, 0)
	if win.inspectorPicked != nil {
		t.Fatalf("picked=%T with inspector off, want nil", win.inspectorPicked)
	}

	// Enabled: the hit panel is recorded.
	t.Setenv("MEUI_INSPECTOR", "1")
	win.handleMouseDown(50, 50, 0)
	if win.inspectorPicked == nil {
		t.Fatal("inspector on: nothing picked")
	}
	found := false
	for _, ch := range win.Children() {
		if ch == win.inspectorPicked {
			found = true
		}
	}
	if !found {
		t.Fatalf("picked %T is not a window child", win.inspectorPicked)
	}
}

func TestInspectorPanelPaintsSafely(t *testing.T) {
	win := NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	win.AddChild(NewPanel())
	t.Setenv("MEUI_INSPECTOR", "1")
	dev := graphics.NewTestDevice(400, 400)
	canvas := graphics.NewCanvas(dev)
	// Paint twice: cold (no pick) and after a pick.
	win.Paint(canvas, graphics.NewRect(0, 0, 400, 400))
	win.handleMouseDown(20, 20, 0)
	win.Paint(canvas, graphics.NewRect(0, 0, 400, 400))
	if win.FrameStats().FrameCount < 2 {
		t.Fatal("panel paints must still record frame stats")
	}
}

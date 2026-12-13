package widgets

import (
	"testing"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func delegateTestList(n int) *DelegateListView {
	items := make([]interface{}, n)
	for i := range items {
		items[i] = map[string]interface{}{"id": float64(i), "title": "row"}
	}
	l := NewDelegateListView()
	l.SetRowHeight(20)
	l.SetModel(items)
	l.SetDelegate(func(index int, item interface{}) meui.Widget {
		p := meui.NewPanel()
		p.SetFrameRect(graphics.NewRect(0, 0, 200, 20))
		return p
	})
	l.SetFrameRect(graphics.NewRect(0, 0, 200, 100))
	return l
}

func TestDelegateListViewVirtualizesVisibleRows(t *testing.T) {
	l := delegateTestList(100)
	l.Paint(graphics.NewCanvas(graphics.NewTestDevice(200, 100)), graphics.NewRect(0, 0, 200, 100))
	built := len(l.rows)
	if built == 0 || built > 12 {
		t.Fatalf("built %d rows for a 5-row viewport; want a small virtualized window", built)
	}
	if l.rows[0] == nil {
		t.Fatal("first visible row was not built")
	}
	if l.rows[50] != nil {
		t.Fatal("offscreen row was built")
	}
}

func TestDelegateListViewTapSelectsStableKey(t *testing.T) {
	l := delegateTestList(10)
	l.Paint(graphics.NewCanvas(graphics.NewTestDevice(200, 100)), graphics.NewRect(0, 0, 200, 100))
	l.OnMouseDown(100, 30, 0)
	l.OnMouseUp(100, 30, 0)
	if l.SelectedIndex != 1 {
		t.Fatalf("selected index = %d, want 1", l.SelectedIndex)
	}
	if l.SelectedID() != "1" {
		t.Fatalf("selected key = %q, want 1", l.SelectedID())
	}
}

func TestDelegateListViewDragDoesNotSelect(t *testing.T) {
	l := delegateTestList(50)
	l.Paint(graphics.NewCanvas(graphics.NewTestDevice(200, 100)), graphics.NewRect(0, 0, 200, 100))
	l.OnMouseDown(100, 80, 0)
	l.OnMouseMove(100, 20)
	l.OnMouseUp(100, 20, 0)
	l.stopFling()
	if l.SelectedIndex != -1 {
		t.Fatalf("drag selected row %d", l.SelectedIndex)
	}
	if _, offY := l.host.Offsets(); offY <= 0 {
		t.Fatal("drag did not scroll")
	}
}

// TestDelegateListViewWindowTouchScroll drives the exact device path:
// platform mouse-down/move/up through Window.HandleEvent on a touch
// profile. The arena rejects the tap member when pan wins past slop;
// because tap and pan wrap the same list, that rejection must not send
// the list a fake mouse-up (which cleared pressActive and killed every
// scroll: presses worked, lists never moved).
func TestDelegateListViewWindowTouchScroll(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 200, 100))
	win.SetTouchProfile(true)
	l := delegateTestList(50)
	win.AddChild(l)
	win.ValidateLayout()
	l.SetFrameRect(graphics.NewRect(0, 0, 200, 100))
	l.Paint(graphics.NewCanvas(graphics.NewTestDevice(200, 100)), graphics.NewRect(0, 0, 200, 100))

	at := time.Now()
	win.HandleEvent(&platform.Event{Type: platform.EventMouseDown, Pos: graphics.Point{X: 100, Y: 80}, Button: 0, PointerID: 3, When: at})
	win.HandleEvent(&platform.Event{Type: platform.EventMouseMove, Pos: graphics.Point{X: 100, Y: 50}, PointerID: 3, When: at.Add(16 * time.Millisecond)})
	win.HandleEvent(&platform.Event{Type: platform.EventMouseMove, Pos: graphics.Point{X: 100, Y: 20}, PointerID: 3, When: at.Add(32 * time.Millisecond)})
	win.HandleEvent(&platform.Event{Type: platform.EventMouseUp, Pos: graphics.Point{X: 100, Y: 20}, Button: 0, PointerID: 3, When: at.Add(48 * time.Millisecond)})
	l.stopFling()
	if l.SelectedIndex != -1 {
		t.Fatalf("touch scroll selected row %d", l.SelectedIndex)
	}
	if _, offY := l.host.Offsets(); offY <= 0 {
		t.Fatalf("touch scroll through Window.HandleEvent did not move the list: offY=%v", offY)
	}

	// A tap still selects (arena sweep must not eat a stationary release).
	win.HandleEvent(&platform.Event{Type: platform.EventMouseDown, Pos: graphics.Point{X: 100, Y: 30}, Button: 0, PointerID: 4, When: at.Add(time.Second)})
	win.HandleEvent(&platform.Event{Type: platform.EventMouseUp, Pos: graphics.Point{X: 100, Y: 30}, Button: 0, PointerID: 4, When: at.Add(time.Second + 16*time.Millisecond)})
	if l.SelectedIndex < 0 {
		t.Fatal("tap through Window.HandleEvent did not select")
	}
}

func TestDelegateListViewFlingContinues(t *testing.T) {
	l := delegateTestList(100)
	l.Paint(graphics.NewCanvas(graphics.NewTestDevice(200, 100)), graphics.NewRect(0, 0, 200, 100))
	l.OnMouseDown(100, 80, 0)
	l.OnMouseMove(100, 60)
	l.OnMouseMove(100, 30)
	l.OnMouseUp(100, 30, 0)
	if !l.flingActive {
		t.Fatal("release did not start a fling")
	}
	l.flingStep(l.flingGen)
	if _, offY := l.host.Offsets(); offY <= 0 {
		t.Fatal("fling did not move the list")
	}
	l.stopFling()
}

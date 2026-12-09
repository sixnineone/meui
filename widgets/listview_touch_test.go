package widgets

import (
	"testing"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func newTouchListView(t *testing.T) *ListView {
	t.Helper()
	l := NewListView()
	l.SetFrameRect(graphics.NewRect(0, 0, 200, 150))
	l.ItemHeight = 30
	for i := 0; i < 20; i++ {
		l.AddItem("row")
	}
	l.host.SetExtents(200, 600, 200, 150)
	l.host.SetOffsets(0, 0)
	return l
}

func TestListViewDragScrollsWithoutSelecting(t *testing.T) {
	l := newTouchListView(t)
	if !l.OnMouseDown(100, 120, 0) {
		t.Fatal("press not accepted")
	}
	l.OnMouseMove(100, 40)
	l.OnMouseUp(100, 40, 0)
	l.stopListFling()
	if l.SelectedIndex != -1 {
		t.Fatalf("drag selected row %d", l.SelectedIndex)
	}
	if _, offY := l.host.Offsets(); offY <= 0 {
		t.Fatalf("drag did not scroll list: offY=%v", offY)
	}
	if !l.OwnsPressAt(10, 10) {
		t.Fatal("ListView does not own a press in its bounds")
	}
}

func TestListViewTapSelectsOnlyOnRelease(t *testing.T) {
	l := newTouchListView(t)
	l.OnMouseDown(100, 10, 0)
	if l.SelectedIndex != -1 {
		t.Fatalf("selection happened on press: %d", l.SelectedIndex)
	}
	l.OnMouseUp(100, 10, 0)
	if l.SelectedIndex != 0 {
		t.Fatalf("tap selected %d, want 0", l.SelectedIndex)
	}
	l.host.SetOffsets(0, 120)
	l.OnMouseDown(100, 10, 0)
	l.OnMouseUp(100, 10, 0)
	if l.SelectedIndex != 4 {
		t.Fatalf("second tap selected %d, want 4", l.SelectedIndex)
	}
	if len(l.selectedIndices) > 1 {
		t.Fatalf("multiple rows selected: %v", l.selectedIndices)
	}
}

func TestListViewFlingContinuesAfterRelease(t *testing.T) {
	l := newTouchListView(t)
	l.OnMouseDown(100, 140, 0)
	l.OnMouseMove(100, 100)
	time.Sleep(20 * time.Millisecond)
	l.OnMouseMove(100, 40)
	l.OnMouseUp(100, 40, 0)
	if !l.flingActive {
		t.Fatal("release did not start a fling")
	}
	_, before := l.host.Offsets()
	l.listFlingStep(l.flingGen)
	_, after := l.host.Offsets()
	if after <= before {
		t.Fatalf("fling did not scroll: before=%v after=%v", before, after)
	}
	l.stopListFling()
}

func TestListViewInsideScrollPaneOwnsAndHandsOff(t *testing.T) {
	l := newTouchListView(t)
	content := meui.NewPanel()
	content.AddChild(l)
	content.SetFrameRect(graphics.NewRect(0, 0, 200, 800))
	sp := NewScrollPane()
	sp.SetContent(content)
	sp.SetContentSize(200, 800)
	sp.SetFrameRect(graphics.NewRect(0, 0, 200, 300))
	sp.SetHitTestContent(true)
	sp.ValidateLayout()
	content.SetFrameRect(graphics.NewRect(0, 0, 200, 800))
	l.SetFrameRect(graphics.NewRect(0, 0, 200, 150))
	l.host.SetExtents(200, 600, 200, 150)
	l.host.SetOffsets(0, 500) // at list bottom
	l.OnMouseDown(100, 120, 0)
	l.OnMouseMove(100, 80)
	l.OnMouseUp(100, 80, 0)
	l.stopListFling()
	if _, outerY := sp.host.Offsets(); outerY == 0 {
		t.Fatalf("list did not hand off at its bottom edge")
	}
}

func TestWindowListViewGestureOwnership(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 300, 400))
	win.SetTouchProfile(true)

	list := NewListView()
	list.SetFrameRect(graphics.NewRect(10, 20, 240, 150))
	list.ItemHeight = 30
	for i := 0; i < 20; i++ {
		list.AddItem("row")
	}
	page := meui.NewPanel()
	page.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	page.AddChild(list)
	sp := NewScrollPane()
	sp.SetContent(page)
	sp.SetContentSize(300, 800)
	sp.SetHitTestContent(true)
	win.AddChild(sp)
	win.ValidateLayout()
	sp.SetFrameRect(graphics.NewRect(0, 0, 300, 400))
	sp.SetContent(page)
	page.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	sp.SetContentSize(300, 800)
	sp.ValidateLayout()
	list.SetFrameRect(graphics.NewRect(10, 20, 240, 150))
	list.host.SetExtents(240, 600, 240, 150)
	list.host.SetOffsets(0, 0)

	win.DispatchMouseDown(100, 120, 0)
	win.DispatchMouseMove(100, 50)
	win.DispatchMouseUp(100, 50, 0)
	list.stopListFling()
	if list.SelectedIndex != -1 {
		t.Fatalf("scrolling a list selected row %d", list.SelectedIndex)
	}
	if _, listY := list.host.Offsets(); listY <= 0 {
		t.Fatalf("list did not scroll from its own gesture: %v", listY)
	}
	if _, pageY := sp.host.Offsets(); pageY != 0 {
		t.Fatalf("page scrolled instead of the list: %v", pageY)
	}

	win.DispatchMouseDown(100, 50, 0)
	win.DispatchMouseUp(100, 50, 0)
	if list.SelectedIndex < 0 {
		t.Fatal("a tap on the list did not select a row")
	}
}

func TestListViewTouchDragNeverStartsReorder(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 300, 400))
	win.SetTouchProfile(true)
	list := NewListView()
	list.SetFrameRect(graphics.NewRect(0, 0, 300, 400))
	list.ItemHeight = 30
	for i := 0; i < 20; i++ {
		list.AddItem("row")
	}
	win.AddChild(list)
	win.ValidateLayout()
	list.SetFrameRect(graphics.NewRect(0, 0, 300, 400))
	list.host.SetExtents(300, 600, 300, 400)
	list.host.SetOffsets(0, 0)

	win.DispatchMouseDown(150, 300, 0)
	win.HandleEvent(&platform.Event{Type: platform.EventMouseDrag, Pos: graphics.NewPoint(150, 200), Button: 0})
	win.DispatchMouseUp(150, 200, 0)
	list.stopListFling()
	if win.Drag.Active {
		t.Fatal("touch drag started a drag-and-drop reorder")
	}
	if _, offY := list.host.Offsets(); offY <= 0 {
		t.Fatal("touch drag did not scroll the list")
	}
}

func TestListViewTapsDoNotAccumulateWithoutModifiers(t *testing.T) {
	l := newTouchListView(t)
	l.MultiSelect = true
	l.OnMouseDown(100, 10, 0)
	l.OnMouseUp(100, 10, 0)
	l.OnMouseDown(100, 130, 0)
	l.OnMouseUp(100, 130, 0)
	if len(l.selectedIndices) != 1 {
		t.Fatalf("plain taps accumulated selection: %v", l.selectedIndices)
	}
	if !l.selectedIndices[4] {
		t.Fatalf("last tap did not replace selection: %v", l.selectedIndices)
	}
}

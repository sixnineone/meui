package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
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

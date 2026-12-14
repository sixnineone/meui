package widgets

import (
	"testing"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
)

// bouncePane builds a ScrollPane with 1000px content in a 200x200 frame
// (max offset 800) and the given physics.
func bouncePane(t *testing.T, phys meui.ScrollPhysics) *ScrollPane {
	t.Helper()
	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 200, 1000))
	sp := NewScrollPane()
	sp.SetFrameRect(graphics.NewRect(0, 0, 200, 200))
	sp.SetContent(content)
	if phys != nil {
		sp.SetScrollPhysics(phys)
	}
	sp.ValidateLayout()
	sp.Paint(graphics.NewCanvas(graphics.NewTestDevice(200, 200)), graphics.NewRect(0, 0, 200, 200))
	return sp
}

func TestScrollPaneClampingDefaultUnchanged(t *testing.T) {
	sp := bouncePane(t, nil)
	// Press and drag far past the top (content pulled down past 0).
	sp.OnMouseDown(100, 100, 0)
	sp.OnMouseMove(100, 400) // +300 down: wants offset -300 below 0
	_, oy := sp.host.Offsets()
	if oy != 0 {
		t.Fatalf("clamping: offset=%v, want 0", oy)
	}
	sp.OnMouseUp(100, 400, 0)
	if ox, oy := sp.host.Overscroll(); ox != 0 || oy != 0 {
		t.Fatalf("clamping overscroll=(%v,%v), want 0,0", ox, oy)
	}
}

func TestScrollPaneBouncingThenSpringsBack(t *testing.T) {
	sp := bouncePane(t, meui.BouncingScrollPhysics())
	sp.OnMouseDown(100, 100, 0)
	sp.OnMouseMove(100, 220) // drag down 120 past slop: offset goes negative
	_, oy := sp.host.Offsets()
	if oy >= 0 {
		t.Fatalf("bouncing: offset=%v, want < 0 (overscrolled past top)", oy)
	}
	if _, over := sp.host.Overscroll(); over >= 0 {
		t.Fatalf("overscrollY=%v, want < 0", over)
	}
	sp.OnMouseUp(100, 220, 0)
	// Spring-back runs on the ticker; drive it directly.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		_, oy := sp.host.Offsets()
		if oy == 0 {
			break
		}
		meui.DefaultTicker.Tick(time.Now())
	}
	_, oy = sp.host.Offsets()
	if oy != 0 {
		t.Fatalf("after spring-back offset=%v, want 0", oy)
	}
}

func TestDelegateListBouncingOverscroll(t *testing.T) {
	l := NewDelegateListView()
	l.SetFrameRect(graphics.NewRect(0, 0, 200, 200))
	l.SetRowHeight(50)
	items := make([]interface{}, 20)
	for i := range items {
		items[i] = map[string]interface{}{"title": "row"}
	}
	l.SetModel(items)
	l.SetDelegate(func(index int, item interface{}) meui.Widget {
		p := meui.NewPanel()
		p.SetFrameRect(graphics.NewRect(0, 0, 200, 50))
		return p
	})
	l.SetScrollPhysics(meui.BouncingScrollPhysics())
	l.Paint(graphics.NewCanvas(graphics.NewTestDevice(200, 200)), graphics.NewRect(0, 0, 200, 200))

	l.OnMouseDown(100, 100, 0)
	l.OnMouseMove(100, 260) // drag down past slop at top edge
	if l.ScrollOffset >= 0 {
		t.Fatalf("delegate bouncing: offset=%v, want < 0", l.ScrollOffset)
	}
	l.OnMouseUp(100, 260, 0)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if l.ScrollOffset == 0 {
			break
		}
		meui.DefaultTicker.Tick(time.Now())
	}
	if l.ScrollOffset != 0 {
		t.Fatalf("delegate after spring offset=%v, want 0", l.ScrollOffset)
	}
}

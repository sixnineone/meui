package widgets

import (
	"testing"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
)

func TestListViewPausedDragDoesNotFling(t *testing.T) {
	l := newTouchListView(t)
	l.OnMouseDown(100, 120, 0)
	l.OnMouseMove(100, 40)
	time.Sleep(130 * time.Millisecond)
	l.OnMouseUp(100, 40, 0)
	if l.flingActive {
		t.Fatal("a finger held still before release still threw the list")
	}
}

func TestListViewFlingIsCapped(t *testing.T) {
	l := newTouchListView(t)
	l.lastPanAt = time.Now()
	l.startListFling(200000)
	if !l.flingActive {
		t.Fatal("fresh high-speed release did not start a fling")
	}
	limit := l.flingLimit
	for i := 0; i < 2000 && l.flingActive; i++ {
		l.listFlingStep(l.flingGen)
	}
	if limit <= 0 {
		t.Fatal("no fling limit")
	}
	if l.flingTravel > limit+0.01 {
		t.Fatalf("fling traveled %.1f, limit %.1f", l.flingTravel, limit)
	}
	if limit > l.FrameRect().Height*0.75+0.01 {
		t.Fatalf("fling limit %.1f exceeds 75%% of the viewport %.1f", limit, l.FrameRect().Height)
	}
}

func TestScrollPanePausedDragDoesNotFling(t *testing.T) {
	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 200, 800))
	sp := NewScrollPane()
	sp.SetContent(content)
	sp.SetContentSize(200, 800)
	sp.SetFrameRect(graphics.NewRect(0, 0, 200, 200))
	sp.panAxis = 2
	sp.lastPanAt = time.Now().Add(-200 * time.Millisecond)
	sp.startFling(5000)
	if sp.flingActive {
		t.Fatal("stale velocity still started a page fling")
	}
}

func TestListViewLowerVelocityTravelsLess(t *testing.T) {
	travel := func(vel float32) float32 {
		l := newTouchListView(t)
		l.SetFrameRect(graphics.NewRect(0, 0, 200, 400))
		l.host.SetExtents(200, 600, 200, 400)
		l.lastPanAt = time.Now()
		l.startListFling(vel)
		for i := 0; i < 2000 && l.flingActive; i++ {
			l.listFlingStep(l.flingGen)
		}
		return l.flingTravel
	}
	slow := travel(700)
	fast := travel(2400)
	if fast <= slow {
		t.Fatalf("fast fling traveled %.1f, slow %.1f", fast, slow)
	}
}

func TestScrollPaneFlingIsCapped(t *testing.T) {
	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 200, 2000))
	sp := NewScrollPane()
	sp.SetContent(content)
	sp.SetContentSize(200, 2000)
	sp.SetFrameRect(graphics.NewRect(0, 0, 200, 200))
	sp.ValidateLayout()
	sp.panAxis = 2
	sp.lastPanAt = time.Now()
	sp.startFling(200000)
	for i := 0; i < 2000 && sp.flingActive; i++ {
		sp.flingStep(sp.flingGen)
	}
	if sp.flingTravel > sp.flingLimit+0.01 {
		t.Fatalf("page fling traveled %.1f, limit %.1f", sp.flingTravel, sp.flingLimit)
	}
	if sp.flingLimit > 200*0.75+0.01 {
		t.Fatalf("page fling limit %.1f exceeds 75%% of the viewport", sp.flingLimit)
	}
}

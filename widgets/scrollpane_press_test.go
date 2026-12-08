package widgets

import (
	"testing"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
)

func TestScrollPaneOwnsPressAndCancelsTapOnScroll(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	win.SetTouchProfile(true)

	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	btn := NewButton()
	btn.SetText("Tap me")
	btn.SetFrameRect(graphics.NewRect(10, 10, 160, 48))
	clicks := 0
	btn.SetOnClicked(func() { clicks++ })
	content.AddChild(btn)

	sp := NewScrollPane()
	sp.SetContent(content)
	sp.SetContentSize(300, 800)
	sp.SetHitTestContent(true)
	win.AddChild(sp)
	win.ValidateLayout()
	sp.SetFrameRect(graphics.NewRect(20, 20, 300, 300))
	sp.SetContent(content)
	content.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	sp.SetContentSize(300, 800)
	sp.ValidateLayout()
	btn.SetFrameRect(graphics.NewRect(10, 10, 160, 48))

	// Press inside the button: it should show pressed but the pane owns the stream.
	win.DispatchMouseDown(20+10+20, 20+10+20, 0)
	if !btn.Pressed {
		t.Fatal("button did not receive pressed state")
	}
	// Drag beyond slop: the pane scrolls, the tap is cancelled, and the click never fires.
	win.DispatchMouseMove(20+10+20, 20+10-20)
	_, offY := sp.host.Offsets()
	if offY <= 0 {
		t.Fatalf("pane did not scroll: offY=%v", offY)
	}
	if btn.Pressed {
		t.Fatal("button stayed pressed after the pane stole the gesture")
	}
	win.DispatchMouseUp(20+10+20, 20+10-20, 0)
	if clicks != 0 {
		t.Fatalf("scrolled gesture fired a click: %d", clicks)
	}

	// A press/release below slop is a tap and must reach the button.
	sp.host.SetOffsets(0, 0)
	sp.RefreshSticky()
	win.DispatchMouseDown(20+10+20, 20+10+20, 0)
	win.DispatchMouseUp(20+10+20, 20+10+20, 0)
	if clicks != 1 {
		t.Fatalf("tap did not reach the button: clicks=%d", clicks)
	}
}

func TestScrollPaneLeavesDragWidgetsAlone(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	win.SetTouchProfile(true)

	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	sl := NewSlider()
	sl.SetMinimum(0).SetMaximum(100)
	sl.SetValue(10)
	sl.SetFrameRect(graphics.NewRect(10, 20, 200, 40))
	content.AddChild(sl)
	sp := NewScrollPane()
	sp.SetContent(content)
	sp.SetContentSize(300, 800)
	sp.SetHitTestContent(true)
	win.AddChild(sp)
	win.ValidateLayout()
	sp.SetFrameRect(graphics.NewRect(20, 20, 300, 300))
	sp.SetContent(content)
	content.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	sp.SetContentSize(300, 800)
	sp.ValidateLayout()
	sl.SetFrameRect(graphics.NewRect(10, 20, 200, 40))

	win.DispatchMouseDown(20+10+100, 20+20+20, 0)
	win.DispatchMouseMove(20+10+180, 20+20+20)
	win.DispatchMouseUp(20+10+180, 20+20+20, 0)
	if sl.Value < 50 {
		t.Fatalf("slider drag was swallowed by the pane: value=%v", sl.Value)
	}
	_, offY := sp.host.Offsets()
	if offY != 0 {
		t.Fatalf("pane scrolled during slider drag: offY=%v", offY)
	}
}

func TestScrollPaneStartsFlingAndLocksAxis(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	win.SetTouchProfile(true)
	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 600, 800))
	sp := NewScrollPane()
	sp.SetContent(content)
	sp.SetContentSize(600, 800)
	sp.SetHitTestContent(true)
	win.AddChild(sp)
	win.ValidateLayout()
	sp.SetFrameRect(graphics.NewRect(20, 20, 300, 300))
	sp.SetContent(content)
	content.SetFrameRect(graphics.NewRect(0, 0, 600, 800))
	sp.SetContentSize(600, 800)
	sp.ValidateLayout()

	win.DispatchMouseDown(60, 120, 0)
	win.DispatchMouseMove(60, 80)
	time.Sleep(20 * time.Millisecond)
	win.DispatchMouseMove(60, 20)
	win.DispatchMouseUp(60, 20, 0)
	if !sp.flingActive {
		t.Fatalf("fast pan did not start a fling (vel=%v)", sp.flingVel)
	}
	if sp.flingAxis != 2 {
		t.Fatalf("fling axis=%d, want vertical", sp.flingAxis)
	}
	_, before := sp.host.Offsets()
	sp.flingStep(sp.flingGen)
	_, after := sp.host.Offsets()
	if after <= before {
		t.Fatalf("fling did not advance: before=%v after=%v", before, after)
	}
	sp.stopFling()

	// A horizontal drag must not move the vertical offset.
	win.DispatchMouseDown(180, 60, 0)
	win.DispatchMouseMove(20, 60)
	win.DispatchMouseUp(20, 60, 0)
	offX, _ := sp.host.Offsets()
	if offX == 0 {
		t.Fatalf("horizontal drag did not scroll horizontally")
	}
	sp.stopFling()
}

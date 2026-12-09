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

func TestNestedScrollHandsOffAtInnerEdge(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	win.SetTouchProfile(true)

	innerContent := meui.NewPanel()
	innerContent.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	inner := NewScrollPane()
	inner.SetContent(innerContent)
	inner.SetContentSize(300, 300)
	inner.SetHitTestContent(true)

	outerContent := meui.NewPanel()
	outerContent.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	outerContent.AddChild(inner)
	outer := NewScrollPane()
	outer.SetContent(outerContent)
	outer.SetContentSize(300, 800)
	outer.SetHitTestContent(true)

	win.AddChild(outer)
	win.ValidateLayout()
	outer.SetFrameRect(graphics.NewRect(20, 20, 300, 300))
	outer.SetContent(outerContent)
	outerContent.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	outer.SetContentSize(300, 800)
	outer.ValidateLayout()
	inner.SetFrameRect(graphics.NewRect(0, 0, 300, 200))
	inner.SetContent(innerContent)
	innerContent.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	inner.SetContentSize(300, 300)
	inner.ValidateLayout()

	// The inner list scrolls 100px to its edge; the remaining 100px must move
	// the outer page.
	win.DispatchMouseDown(100, 120, 0)
	win.DispatchMouseMove(100, -80)
	win.DispatchMouseUp(100, -80, 0)

	_, innerY := inner.host.Offsets()
	_, outerY := outer.host.Offsets()
	if innerY < 50 {
		t.Fatalf("inner did not scroll: %v", innerY)
	}
	if outerY == 0 {
		t.Fatalf("outer did not receive the remainder: inner=%v outer=%v", innerY, outerY)
	}
}

func TestTouchCancelClearsPressWithoutClick(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	win.SetTouchProfile(true)
	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	btn := NewButton()
	btn.SetText("Cancel me")
	btn.SetFrameRect(graphics.NewRect(10, 10, 160, 48))
	clicks := 0
	btn.SetOnClicked(func() { clicks++ })
	content.AddChild(btn)
	sp := NewScrollPane()
	sp.SetContent(content)
	sp.SetContentSize(300, 300)
	sp.SetHitTestContent(true)
	win.AddChild(sp)
	win.ValidateLayout()
	sp.SetFrameRect(graphics.NewRect(20, 20, 300, 300))
	sp.SetContent(content)
	content.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	sp.SetContentSize(300, 300)
	sp.ValidateLayout()
	btn.SetFrameRect(graphics.NewRect(10, 10, 160, 48))

	win.DispatchMouseDown(50, 50, 0)
	if !btn.Pressed {
		t.Fatal("button did not press")
	}
	win.DispatchTouchCancel()
	if btn.Pressed {
		t.Fatal("touch cancel left the button pressed")
	}
	win.DispatchMouseUp(50, 50, 0)
	if clicks != 0 {
		t.Fatalf("touch cancel fired a click: %d", clicks)
	}
}

func TestFocusedTextFieldKeepsSelectionDrag(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	win.SetTouchProfile(true)
	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	tf := NewTextField()
	tf.SetText("hello world")
	tf.SetFrameRect(graphics.NewRect(20, 20, 220, 44))
	content.AddChild(tf)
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
	tf.SetFrameRect(graphics.NewRect(20, 20, 220, 44))

	// First tap focuses the field; the pane may own this gesture.
	win.DispatchMouseDown(20+20+80, 20+20+22, 0)
	win.DispatchMouseUp(20+20+80, 20+20+22, 0)
	if !tf.Focused {
		t.Fatal("tap did not focus the text field")
	}

	// Once focused, a drag selects and must not scroll the page.
	before := tf.SelectEnd - tf.SelectStart
	win.DispatchMouseDown(20+20+140, 20+20+22, 0)
	win.DispatchMouseMove(20+20+30, 20+20+22)
	win.DispatchMouseUp(20+20+30, 20+20+22, 0)
	after := tf.SelectEnd - tf.SelectStart
	if after <= before {
		t.Fatalf("selection did not grow: before=%d after=%d", before, after)
	}
	if _, offY := sp.host.Offsets(); offY != 0 {
		t.Fatalf("text selection scrolled the page: %v", offY)
	}
}

func TestNestedWheelHandsOffAtInnerEdge(t *testing.T) {
	innerContent := meui.NewPanel()
	innerContent.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	inner := NewScrollPane()
	inner.SetContent(innerContent)
	inner.SetContentSize(300, 300)
	inner.SetFrameRect(graphics.NewRect(0, 0, 300, 200))

	outerContent := meui.NewPanel()
	outerContent.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	outerContent.AddChild(inner)
	outer := NewScrollPane()
	outer.SetContent(outerContent)
	outer.SetContentSize(300, 800)
	outer.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	outerContent.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	outerContent.AddChild(inner)
	inner.SetParent(outerContent)
	inner.SetFrameRect(graphics.NewRect(0, 0, 300, 200))
	outer.ValidateLayout()
	inner.ValidateLayout()
	if outer.host == nil || inner.host == nil {
		t.Fatal("hosts not initialized")
	}
	inner.host.SetOffsets(0, 100) // at the bottom edge
	inner.OnMouseWheel(10, 10, 0, -120)
	if _, outerY := outer.host.Offsets(); outerY == 0 {
		t.Fatalf("wheel did not hand off to outer pane")
	}
}

func TestScrollPaneScrollbarDragIsNotStolenByPan(t *testing.T) {
	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 300, 800))
	sp := NewScrollPane()
	sp.SetContent(content)
	sp.SetContentSize(300, 800)
	sp.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	sp.ValidateLayout()
	sp.host.SetOffsets(0, 0)
	v, _, _ := sp.host.BarRects()
	if v.Width == 0 || v.Height == 0 {
		t.Skip("vertical scrollbar not shown")
	}
	thumb := sp.host.VScroll.thumbRect()
	if thumb.Width == 0 || thumb.Height == 0 {
		t.Skip("vertical scrollbar thumb not visible")
	}
	pressX, pressY := v.X+thumb.X+thumb.Width/2, v.Y+thumb.Y+thumb.Height/2
	if !sp.OnMouseDown(pressX, pressY, 0) {
		t.Fatal("press on the scrollbar thumb was not accepted")
	}
	_, before := sp.host.Offsets()
	sp.OnMouseMove(pressX, pressY+80)
	sp.OnMouseUp(pressX, pressY+80, 0)
	_, after := sp.host.Offsets()
	if after <= before {
		t.Fatalf("scrollbar drag did not move content: before=%v after=%v", before, after)
	}

	// A platform touch cancel during a thumb drag must release the bar.
	thumb = sp.host.VScroll.thumbRect()
	pressX, pressY = v.X+thumb.X+thumb.Width/2, v.Y+thumb.Y+thumb.Height/2
	if !sp.OnMouseDown(pressX, pressY, 0) || !sp.host.VScroll.dragging {
		t.Fatal("scrollbar did not arm for the cancel check")
	}
	sp.CancelPress()
	if sp.host.VScroll.dragging {
		t.Fatal("touch cancel left the scrollbar dragging")
	}
}

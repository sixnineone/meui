package meui

import (
	"testing"
	"time"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

// Full-path regression for touch double-tap inside a scroll owner:
// Window → PressOwner container → DoubleTapTarget+PressOwner leaf.
// Driven through HandleEvent (the real dispatch), this pins two
// fixes found on device via FeatureLab:
//
//  1. HandleEvent's MouseUp case must capture mouseDownWidget
//     BEFORE handleMouseUp clears it, or trackPointerUp's
//     nearestDoubleTapTarget walk starts from nil and never arms.
//  2. The leaf must be a PressOwner or the scroll container becomes
//     the press owner and the arena hit never reaches the leaf.
func TestDoubleTapInsideScrollOwnerScene(t *testing.T) {
	win := NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 800))
	win.setDerivedTouchProfile(true)

	owner := &dtOwner{BaseContainer: BaseContainer{BaseWidget: *NewBaseWidget()}}
	owner.SetFrameRect(graphics.NewRect(0, 0, 400, 800))
	win.AddChild(owner)

	leaf := newDTLeaf()
	leaf.SetFrameRect(graphics.NewRect(50, 100, 200, 60))
	owner.AddChild(leaf)

	at := time.Now()
	tap := func(t0 time.Time) {
		win.HandleEvent(&platform.Event{Type: platform.EventMouseDown, Pos: graphics.Point{X: 100, Y: 130}, Button: 0, PointerID: 7, When: t0})
		win.HandleEvent(&platform.Event{Type: platform.EventMouseUp, Pos: graphics.Point{X: 100, Y: 130}, Button: 0, PointerID: 7, When: t0.Add(50 * time.Millisecond)})
	}
	tap(at)
	if !win.doubleTap.Pending {
		t.Fatal("double-tap never armed after first tap")
	}
	tap(at.Add(150 * time.Millisecond))
	if leaf.taps != 1 {
		t.Fatalf("double taps=%d, want 1", leaf.taps)
	}
}

// dtOwner mirrors a ScrollPane: container + PressOwner.
type dtOwner struct {
	BaseContainer
	cancelled bool
}

func (o *dtOwner) PanelAt(x, y float32) Widget {
	if d := o.DefaultPanelAt(x, y); d != nil {
		return d
	}
	return o
}
func (o *dtOwner) ValidateLayout()               {}
func (o *dtOwner) OwnsPressAt(x, y float32) bool { return true }
func (o *dtOwner) CancelPress()                  { o.cancelled = true }
func (o *dtOwner) Paint(c *graphics.Canvas, rect graphics.Rect) {
	o.BaseContainer.PaintChildren(c)
}
func (o *dtOwner) OnMouseDown(x, y float32, b int) bool { return true }
func (o *dtOwner) OnMouseUp(x, y float32, b int) bool   { return true }

type dtLeaf struct {
	BaseWidget
	taps int
}

func newDTLeaf() *dtLeaf { return &dtLeaf{BaseWidget: *NewBaseWidget()} }

func (d *dtLeaf) Paint(c *graphics.Canvas, rect graphics.Rect) {}

// ContainsPoint takes LOCAL coordinates (the PressOwner contract:
// pressOwnerFor converts via PointFromRoot before calling).
func (d *dtLeaf) ContainsPoint(x, y float32) bool {
	fr := d.FrameRect()
	return x >= 0 && x < fr.Width && y >= 0 && y < fr.Height
}
func (d *dtLeaf) OwnsPressAt(x, y float32) bool        { return d.ContainsPoint(x, y) }
func (d *dtLeaf) OnDoubleTap(x, y float32)             { d.taps++ }
func (d *dtLeaf) OnMouseDown(x, y float32, b int) bool { return false }
func (d *dtLeaf) OnMouseUp(x, y float32, b int) bool   { return false }
func (d *dtLeaf) OnMouseMove(x, y float32)             {}

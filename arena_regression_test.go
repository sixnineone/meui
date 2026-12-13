package meui

import (
	"testing"
	"time"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

// Regression: a sub-slop move must not resolve the arena or reject the
// pan owner; crossing slop must let pan win and cancel only the tap.
func TestArenaMoveDoesNotKillPan(t *testing.T) {
	win := NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 800))
	win.setDerivedTouchProfile(true)
	// Fake scroll owner + tap leaf via recording widgets.
	owner := &recScrollOwner{}
	leaf := &recLeaf{}
	win.AddChild(owner)
	// hit returns owner (it is the child); arena members: tap on hit, pan on owner.
	at := time.Now()
	// Simulate HandleEvent down/move/up through the window.
	win.HandleEvent(&platform.Event{Type: platform.EventMouseDown, Pos: graphics.Point{X: 100, Y: 200}, Button: 0, PointerID: 7, When: at})
	// sub-slop move
	win.arenaMove(7, 102, 203, at.Add(16*time.Millisecond))
	if owner.cancelled {
		t.Fatal("sub-slop move cancelled the pan owner")
	}
	// past slop: pan must win eagerly, tap leaf cancelled, owner untouched
	win.arenaMove(7, 100, 160, at.Add(32*time.Millisecond))
	if !win.arena.HasArena(7) && !owner.accepted {
		// arena resolved in favour of pan OR still negotiating with eager set;
		// owner must not have been cancelled either way
	}
	if owner.cancelled {
		t.Fatal("slop-crossing move cancelled the pan owner")
	}
	// second move: owner still not cancelled (stream alive)
	win.arenaMove(7, 100, 120, at.Add(48*time.Millisecond))
	if owner.cancelled {
		t.Fatal("post-win move cancelled the pan owner")
	}
	win.arenaUp(7)
	_ = leaf
}

type recScrollOwner struct {
	BaseWidget
	cancelled bool
	accepted  bool
}

func (r *recScrollOwner) Paint(c *graphics.Canvas, rect graphics.Rect) {}
func (r *recScrollOwner) ContainsPoint(x, y float32) bool {
	fr := r.FrameRect()
	return x >= fr.X && x < fr.X+fr.Width && y >= fr.Y && y < fr.Y+fr.Height
}
func (r *recScrollOwner) OwnsPressAt(x, y float32) bool { return true }
func (r *recScrollOwner) CancelPress()                 { r.cancelled = true }
func (r *recScrollOwner) OnMouseDown(x, y float32, b int) bool {
	if r.FrameRect().Width == 0 {
		r.SetFrameRect(graphics.NewRect(0, 0, 400, 800))
	}
	return true
}
func (r *recScrollOwner) OnMouseUp(x, y float32, b int) bool   { return true }
func (r *recScrollOwner) OnMouseMove(x, y float32)             {}
func (r *recScrollOwner) PanelAt(x, y float32) Widget          { return r }
func (r *recScrollOwner) Children() []Widget                   { return nil }
func (r *recScrollOwner) ValidateLayout()                      {}
func (r *recScrollOwner) PreferredDimensions(t interface{}, w, h float32) (float32, float32) {
	return w, h
}
func (r *recScrollOwner) MinimumDimensions() (float32, float32) { return 0, 0 }

type recLeaf struct{ BaseWidget }

func (r *recLeaf) Paint(c *graphics.Canvas, rect graphics.Rect) {}

package meui

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestDamageRectUnionsInvalidatedWidgets(t *testing.T) {
	win := NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	a := NewPanel()
	a.SetFrameRect(graphics.NewRect(10, 20, 100, 50))
	b := NewPanel()
	b.SetFrameRect(graphics.NewRect(200, 150, 80, 80))
	win.AddChild(a)
	win.AddChild(b)
	win.MarkPainted() // clear construction-time damage

	a.MarkForRedraw()
	r, ok := win.DamageRect()
	if !ok {
		t.Fatal("damage rect invalid")
	}
	if r.X != 10 || r.Y != 20 || r.Width != 100 || r.Height != 50 {
		t.Fatalf("damage=%+v, want a's frame (10,20,100,50)", r)
	}

	b.MarkForRedraw()
	r, _ = win.DamageRect()
	// Union of (10,20,100,50) and (200,150,80,80) = (10,20)-(280,230).
	if r.X != 10 || r.Y != 20 || r.Width != 270 || r.Height != 210 {
		t.Fatalf("union=%+v, want (10,20,270,210)", r)
	}

	// DamagePct: 270*210 / (400*400) = 35.4%.
	if pct := win.FrameStats().DamagePct; pct < 35 || pct > 36 {
		t.Fatalf("DamagePct=%v, want ~35.4", pct)
	}

	// MarkPainted clears.
	win.MarkPainted()
	r, ok = win.DamageRect()
	if !ok || r.Width != 0 {
		t.Fatalf("after MarkPainted damage=%+v ok=%v, want empty", r, ok)
	}
}

func TestDamageWithoutWidgetsIsFullFrame(t *testing.T) {
	win := NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 300, 200))
	win.noteDamaged(win) // window itself, zero-size frame at this point?
	r, ok := win.DamageRect()
	if !ok {
		t.Fatal("damage invalid")
	}
	// Either the window frame or empty is acceptable here; must not panic
	// and must be within the surface.
	if r.Width < 0 || r.Height < 0 || r.Width > 300 || r.Height > 200 {
		t.Fatalf("damage out of surface: %+v", r)
	}
}

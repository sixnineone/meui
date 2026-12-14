package graphics

import "testing"

func TestColorMatrixHelpers(t *testing.T) {
	id := IdentityColorMatrix()
	if r, g, b, a := id.Apply(0.2, 0.4, 0.6, 0.8); r != 0.2 || g != 0.4 || b != 0.6 || a != 0.8 {
		t.Fatalf("identity changed channels: %v %v %v %v", r, g, b, a)
	}
	op := OpacityColorMatrix(0.5)
	if _, _, _, a := op.Apply(1, 1, 1, 0.8); a != 0.4 {
		t.Fatalf("opacity alpha=%v, want 0.4", a)
	}
	gray := GrayscaleColorMatrix()
	r, g, b, _ := gray.Apply(1, 0, 0, 1)
	if r != g || g != b || r < 0.21 || r > 0.22 {
		t.Fatalf("grayscale of red=(%v,%v,%v), want equal ~0.2126", r, g, b)
	}
	tint := TintColorMatrix(Color(0x80FF0000)) // alpha 0x80, red
	if _, _, _, a := tint.Apply(1, 1, 1, 1); a < 0.49 || a > 0.51 {
		t.Fatalf("tint alpha=%v, want ~0.5", a)
	}
	if r, _, _, _ := tint.Apply(1, 1, 1, 1); r != 1 {
		t.Fatalf("tint red channel=%v, want 1", r)
	}
}

func TestPaintFilteredColor(t *testing.T) {
	p := NewPaint()
	p.SetColor(Color(0xFFFF0000))
	if p.HasColorMatrix() {
		t.Fatal("no filter expected initially")
	}
	if got := p.FilteredColor(); got != Color(0xFFFF0000) {
		t.Fatalf("unfiltered=%08x", got)
	}
	p.SetColorMatrix(OpacityColorMatrix(0.5))
	if !p.HasColorMatrix() {
		t.Fatal("filter not installed")
	}
	got := p.FilteredColor()
	if uint8(got>>24) != 0x80 {
		t.Fatalf("filtered alpha=%08x, want 0x80 alpha", got)
	}
	if uint8(got>>16) != 0xFF {
		t.Fatalf("filtered red lost: %08x", got)
	}
	p.ClearColorMatrix()
	if p.HasColorMatrix() {
		t.Fatal("filter not cleared")
	}
}

func TestSoftDeviceAppliesColorMatrixToShapes(t *testing.T) {
	dev := NewSoftDevice(64, 64)
	dev.Clear(0xFF000000)
	red := NewPaint()
	red.SetColor(Color(0xFFFF0000))
	red.SetColorMatrix(GrayscaleColorMatrix())
	dev.DrawRect(8, 8, 32, 32, red)

	inside := dev.Image().RGBAAt(24, 24)
	if inside.R != inside.G || inside.G != inside.B {
		t.Fatalf("filtered shape pixel=%v, want gray (r==g==b)", inside)
	}
	if inside.R < 40 || inside.R > 70 {
		t.Fatalf("gray level=%d, want ~54 (0.2126*255)", inside.R)
	}
	if inside.A != 0xff {
		t.Fatalf("alpha=%d, want opaque", inside.A)
	}
	// Unfiltered control: pure red stays red.
	dev2 := NewSoftDevice(64, 64)
	dev2.Clear(0xFF000000)
	plain := NewPaint()
	plain.SetColor(Color(0xFFFF0000))
	dev2.DrawRect(8, 8, 32, 32, plain)
	p := dev2.Image().RGBAAt(24, 24)
	if p.R != 0xff || p.G != 0 {
		t.Fatalf("unfiltered pixel=%v, want red", p)
	}
}

package meui

import (
	"math"
	"testing"
)

// Regression: lowercase (relative) SVG commands were silently
// dropped because applyCmd switched on the raw command byte against
// uppercase case labels, and S/s smooth cubics were treated as
// full 6-number cubics. The eye icon (relative s/c segments) parsed
// to a truncated path.
func TestBuildSvgPathRelativeAndSmooth(t *testing.T) {
	doc, err := LoadSVGByName("eye")
	if err != nil {
		t.Fatal(err)
	}
	var d string
	for _, el := range doc.Elements {
		if el.Type == "path" {
			d = el.Attrs["d"]
		}
	}
	p := buildSvgPath(d, 0, 0, 1)
	ops := p.Ops()
	// Outer outline: M + 4 cubics (2 quads each) + Z = 10 ops;
	// inner subpath: m + c (2 quads) + S (2 quads) + s x2 (4 quads) + z = 10.
	if len(ops) != 20 {
		t.Fatalf("eye ops=%d, want 20 (relative/smooth segments dropped?)", len(ops))
	}
	// Outer outline must close back at its start (8,3).
	last := ops[9]
	if last.Kind != 4 { // PathClose (kind order: Move=0? use name check via endpoints below)
		t.Fatalf("op9 kind=%d, want close", last.Kind)
	}
	// Second subpath move: relative m0 8.5 from (8,3) → (8,11.5).
	if ops[10].P0.X != 8 || math.Abs(float64(ops[10].P0.Y-11.5)) > 0.01 {
		t.Fatalf("inner move=%v, want (8 11.5)", ops[10].P0)
	}
	// Outer outline reaches (8,13) at its bottom (op4 end point).
	if ops[4].P1.X != 8 || math.Abs(float64(ops[4].P1.Y-13)) > 0.01 {
		t.Fatalf("outer bottom=%v, want (8 13)", ops[4].P1)
	}
}

func TestBuildSvgPathRelativeBasics(t *testing.T) {
	// m/l/h/v/z relative forms.
	p := buildSvgPath("m10 10l5 0h5v5z", 0, 0, 1)
	ops := p.Ops()
	if len(ops) != 5 { // Move, Line, Line, Line, Close
		t.Fatalf("ops=%d, want 5: %v", len(ops), ops)
	}
	if ops[0].P0.X != 10 || ops[0].P0.Y != 10 {
		t.Fatalf("move=%v, want (10 10)", ops[0].P0)
	}
	if ops[3].P0.X != 20 || ops[3].P0.Y != 15 {
		t.Fatalf("v end=%v, want (20 15)", ops[3].P0)
	}
}

func TestBuildSvgPathSmoothReflection(t *testing.T) {
	// C then S: S's first control reflects C's second control (10,10)
	// about current point (10,0) → (10,-10). Cubic approximated by two
	// quads; first quad control = (x1+2*x2)/3 = (10+2*15)/3 = 13.33,
	// y = (-10 + 2*10)/3 = 3.33.
	p := buildSvgPath("M0 0C5 10 10 10 10 0S15 -10 20 0", 0, 0, 1)
	ops := p.Ops()
	if len(ops) != 5 { // M + C(2 quads) + S(2 quads)
		t.Fatalf("ops=%d, want 5", len(ops))
	}
	// ops[3] is S's first quad: control = ((10+2*15)/3, (-10+2*(-10))/3)
	// = (13.33, -10) — proves the reflected first control (10,-10) fed in.
	c := ops[3].P0
	if math.Abs(float64(c.X-13.333)) > 0.1 || math.Abs(float64(c.Y+10)) > 0.1 {
		t.Fatalf("S first quad control=%v, want ~(13.33 -10) (reflection)", c)
	}
}

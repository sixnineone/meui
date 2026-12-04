package textshape

import (
	"os"
	"path/filepath"
	"testing"
)

func loadShaper(t *testing.T, name string) *Shaper {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "fonts", name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	s, err := New(data)
	if err != nil {
		t.Fatalf("New(%s): %v", name, err)
	}
	return s
}

func TestLatinAdvances(t *testing.T) {
	s := loadShaper(t, "NotoSansArabic-Regular.ttf")
	runs, err := s.Shape("Hello", 32, LTR)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 {
		t.Fatalf("runs = %d, want 1", len(runs))
	}
	if len(runs[0].Glyphs) != 5 {
		t.Fatalf("glyphs = %d, want 5", len(runs[0].Glyphs))
	}
	if runs[0].Advance <= 0 {
		t.Fatalf("advance = %v, want positive", runs[0].Advance)
	}
	for i, g := range runs[0].Glyphs {
		if g.Cluster != i {
			t.Fatalf("glyph %d cluster = %d, want %d", i, g.Cluster, i)
		}
	}
}

func TestArabicLigatureAndRTL(t *testing.T) {
	s := loadShaper(t, "NotoSansArabic-Regular.ttf")
	// Lam + alef forms the mandatory Arabic ligature.
	runs, err := s.Shape("لا", 40, LTR)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].Direction != RTL {
		t.Fatalf("runs = %#v, want one RTL run", runs)
	}
	if len(runs[0].Glyphs) != 1 {
		t.Fatalf("lam-alef glyphs = %d, want 1 ligature", len(runs[0].Glyphs))
	}
	g := runs[0].Glyphs[0]
	if g.Runes != 2 {
		t.Fatalf("ligature runes = %d, want 2", g.Runes)
	}
	if runs[0].Advance <= 0 {
		t.Fatalf("advance = %v, want positive", runs[0].Advance)
	}
}

func TestDevanagariClusters(t *testing.T) {
	s := loadShaper(t, "NotoSansDevanagari-Regular.ttf")
	runs, err := s.Shape("नमस्ते", 40, LTR)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) == 0 {
		t.Fatal("no runs")
	}
	var glyphs int
	for _, r := range runs {
		glyphs += len(r.Glyphs)
		if r.Direction != LTR {
			t.Fatalf("direction = %v, want LTR", r.Direction)
		}
	}
	if glyphs == 0 {
		t.Fatal("no glyphs")
	}
	for _, r := range runs {
		for _, g := range r.Glyphs {
			if g.Cluster < 0 || g.Cluster > len([]rune("नमस्ते")) {
				t.Fatalf("cluster out of range: %d", g.Cluster)
			}
		}
	}
}

func TestBidiSplitsMixedText(t *testing.T) {
	s := loadShaper(t, "NotoSansArabic-Regular.ttf")
	runs, err := s.Shape("hello مرحبا", 28, LTR)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) < 2 {
		t.Fatalf("runs = %#v, want at least two directional runs", runs)
	}
	var ltr, rtl bool
	for _, r := range runs {
		ltr = ltr || r.Direction == LTR
		rtl = rtl || r.Direction == RTL
	}
	if !ltr || !rtl {
		t.Fatalf("runs = %#v, want both LTR and RTL", runs)
	}
}

func TestEmptyAndInvalid(t *testing.T) {
	s := loadShaper(t, "NotoSansArabic-Regular.ttf")
	if runs, err := s.Shape("", 20, LTR); err != nil || len(runs) != 0 {
		t.Fatalf("empty shape = %#v, %v", runs, err)
	}
	if _, err := s.Shape("x", 0, LTR); err == nil {
		t.Fatal("zero size should fail")
	}
	if _, err := New(nil); err == nil {
		t.Fatal("empty font should fail")
	}
}

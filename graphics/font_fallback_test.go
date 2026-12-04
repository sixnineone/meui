package graphics

import "testing"

func TestFontFallbackForMixedScript(t *testing.T) {
	oldSystem := systemTTF
	t.Cleanup(func() { systemTTF = oldSystem })
	ff, err := LoadFontFace("textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	f := ff.Font(28)
	SetShapedTextSupport(true)
	t.Cleanup(func() { SetShapedTextSupport(false) })
	resolved := f.ForText("Hello مرحبا")
	if resolved == nil || resolved.Face() == f.Face() {
		t.Fatal("mixed script did not resolve a fallback face")
	}
	glyphs, _, ok := resolved.PositionedGlyphs("Hello مرحبا")
	if !ok || len(glyphs) == 0 {
		t.Fatal("fallback produced no glyphs")
	}
	for _, g := range glyphs {
		if g.Glyph.GlyphID == 0 {
			t.Fatalf("fallback left .notdef for %#v", g)
		}
	}
}

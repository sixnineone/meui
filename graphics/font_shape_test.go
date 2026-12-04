package graphics

import "testing"

func TestFontShapedTextArabic(t *testing.T) {
	oldSystem := systemTTF
	t.Cleanup(func() { systemTTF = oldSystem })
	ff, err := LoadFontFace("textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	f := ff.Font(40)
	runs, err := f.ShapedText("لا")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || len(runs[0].Glyphs) != 1 {
		t.Fatalf("runs = %#v, want one run with the lam-alef ligature", runs)
	}
	if runs[0].Glyphs[0].Cluster != 0 || runs[0].Glyphs[0].Runes != 2 {
		t.Fatalf("ligature = %#v", runs[0].Glyphs[0])
	}
	if runs[0].Advance <= 0 {
		t.Fatalf("advance = %v", runs[0].Advance)
	}
}

package graphics

import "testing"

func TestShapedWidthMatchesTextWidthGate(t *testing.T) {
	oldSystem := systemTTF
	t.Cleanup(func() { systemTTF = oldSystem })
	ff, err := LoadFontFace("textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	f := ff.Font(32)
	t.Setenv("MEUI_SHAPED_TEXT", "1")
	got := f.TextWidth("مرحبا بالعالم")
	want, ok := f.ShapedWidth("مرحبا بالعالم")
	if !ok {
		t.Fatal("ShapedWidth reported no source")
	}
	if got != want {
		t.Fatalf("TextWidth = %v, ShapedWidth = %v", got, want)
	}
	if want <= 0 {
		t.Fatalf("shaped width = %v", want)
	}
}

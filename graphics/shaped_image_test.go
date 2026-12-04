package graphics

import "testing"

func TestRenderShapedTextArabic(t *testing.T) {
	oldSystem := systemTTF
	t.Cleanup(func() { systemTTF = oldSystem })
	ff, err := LoadFontFace("textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEUI_SHAPED_TEXT", "1")
	img, ok := RenderShapedText("مرحبا", ff.Font(32), 0xFFFFFFFF)
	if !ok {
		t.Fatal("no shaped image")
	}
	opaque := 0
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] > 0 {
			opaque++
		}
	}
	if opaque < 50 {
		t.Fatalf("opaque pixels = %d", opaque)
	}
}

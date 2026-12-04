package graphics

import (
	"testing"
)

func TestSoftwareDrawsShapedArabic(t *testing.T) {
	oldSystem := systemTTF
	t.Cleanup(func() { systemTTF = oldSystem })
	ff, err := LoadFontFace("textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEUI_SHAPED_TEXT", "1")
	canvas, dev := NewSoftwareCanvas(360, 120)
	canvas.Clear(0xFFFFFFFF)
	f := ff.Font(40)
	p := NewPaint()
	p.SetColor(Color(0xFF000000))
	canvas.DrawText("مرحبا بالعالم", 20, 80, f, p)
	dark := 0
	for y := 0; y < 120; y++ {
		for x := 0; x < 360; x++ {
			if dev.Image().RGBAAt(x, y).R < 128 {
				dark++
			}
		}
	}
	if dark < 100 {
		t.Fatalf("shaped text produced %d dark pixels", dark)
	}
}

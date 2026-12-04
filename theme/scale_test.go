package theme

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestScaleFontsIsIdempotent(t *testing.T) {
	ff, err := graphics.LoadFontFace("../graphics/textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	th := &Theme{
		FontSizeSmall:  8,
		FontSizeMedium: 10,
		FontSizeLarge:  12,
		FontSizeTitle:  14,
		BaseFont:       ff.Font(11),
	}
	base := th.BaseFont.Size()

	ScaleFonts(th, 1)
	if th.FontSizeMedium != 10 || th.BaseFont.Size() != base {
		t.Fatalf("scale 1 changed fonts: medium=%v base=%v", th.FontSizeMedium, th.BaseFont.Size())
	}

	ScaleFonts(th, 2)
	if th.FontSizeMedium != 20 || th.BaseFont.Size() != base*2 {
		t.Fatalf("scale 2: medium=%v base=%v", th.FontSizeMedium, th.BaseFont.Size())
	}
	// Repeating the same scale must not compound.
	ScaleFonts(th, 2)
	if th.FontSizeMedium != 20 || th.BaseFont.Size() != base*2 {
		t.Fatalf("repeat scale 2 compounded: medium=%v base=%v", th.FontSizeMedium, th.BaseFont.Size())
	}

	ScaleFonts(th, 1)
	if th.FontSizeSmall != 8 || th.FontSizeMedium != 10 || th.FontSizeLarge != 12 || th.FontSizeTitle != 14 {
		t.Fatalf("scale 1 did not restore sizes: %+v", th)
	}
	if th.BaseFont.Size() != base {
		t.Fatalf("scale 1 did not restore base font: %v, want %v", th.BaseFont.Size(), base)
	}
}

func TestScaleFontsRoundsFractionalSizes(t *testing.T) {
	ff, err := graphics.LoadFontFace("../graphics/textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	th := &Theme{
		FontSizeSmall:  8,
		FontSizeMedium: 10,
		FontSizeLarge:  12,
		FontSizeTitle:  14,
		BaseFont:       ff.Font(11),
	}
	base := th.BaseFont.Size()
	ScaleFonts(th, 1.25)
	if th.FontSizeSmall != 10 || th.FontSizeMedium != 13 || th.FontSizeLarge != 15 || th.FontSizeTitle != 18 {
		t.Fatalf("1.25 sizes = %v/%v/%v/%v", th.FontSizeSmall, th.FontSizeMedium, th.FontSizeLarge, th.FontSizeTitle)
	}
	if th.BaseFont.Size() != 14 {
		t.Fatalf("1.25 base = %v, want 14", th.BaseFont.Size())
	}
	ScaleFonts(th, 1)
	if th.BaseFont.Size() != base {
		t.Fatalf("1.25 reset base = %v, want %v", th.BaseFont.Size(), base)
	}
}

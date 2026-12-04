package widgets

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestShapedArabicWordWrap(t *testing.T) {
	ff, err := graphics.LoadFontFace("../graphics/textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	f := ff.Font(28)
	graphics.SetShapedTextSupport(true)
	t.Cleanup(func() { graphics.SetShapedTextSupport(false) })
	const text = "مرحبا بالعالم هذا نص عربي طويل"
	lines := wrapLabelText(f, text, 180, WrapWordWrap, 0)
	if len(lines) < 2 {
		t.Fatalf("lines = %#v, want wrapping", lines)
	}
	for _, line := range lines {
		if w := f.SimpleWidth(line); w > 181 {
			t.Fatalf("line %q width %.1f > 180", line, w)
		}
	}
}

func TestOverlongWordBreaks(t *testing.T) {
	ff, err := graphics.LoadFontFace("../graphics/textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	f := ff.Font(24)
	graphics.SetShapedTextSupport(true)
	t.Cleanup(func() { graphics.SetShapedTextSupport(false) })
	lines := wrapLabelText(f, "مرحبابالعالممرحبابالعالم", 100, WrapWordWrap, 0)
	if len(lines) < 2 {
		t.Fatalf("lines = %#v, want rune-level wrapping", lines)
	}
	for _, line := range lines {
		if w := f.SimpleWidth(line); w > 101 {
			t.Fatalf("line %q width %.1f > 100", line, w)
		}
	}
}

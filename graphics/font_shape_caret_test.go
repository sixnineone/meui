package graphics

import "testing"

func TestShapedCaretArabic(t *testing.T) {
	oldSystem := systemTTF
	t.Cleanup(func() { systemTTF = oldSystem })
	ff, err := LoadFontFace("textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	f := ff.Font(32)
	const text = "مرحبا بالعالم"
	total, ok := f.ShapedWidth(text)
	if !ok {
		t.Fatal("no shaped width")
	}
	start, ok := f.ShapedCaretX(text, 0)
	if !ok {
		t.Fatal("no caret at start")
	}
	if start != total {
		t.Fatalf("RTL start caret = %v, want right edge %v", start, total)
	}
	end, ok := f.ShapedCaretX(text, len(text))
	if !ok {
		t.Fatal("no caret at end")
	}
	if end > 0.01 {
		t.Fatalf("RTL end caret = %v, want 0", end)
	}
	idx, ok := f.ShapedIndexAtX(text, start)
	if !ok || idx != 0 {
		t.Fatalf("index at right edge = %d (%v), want 0", idx, ok)
	}
	idx, ok = f.ShapedIndexAtX(text, 0)
	if !ok || idx != len(text) {
		t.Fatalf("index at left edge = %d (%v), want %d", idx, ok, len(text))
	}
}

func TestShapedCaretMixedDirection(t *testing.T) {
	oldSystem := systemTTF
	t.Cleanup(func() { systemTTF = oldSystem })
	ff, err := LoadFontFace("textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	f := ff.Font(32)
	const text = "مرحبا 123"
	total, ok := f.ShapedWidth(text)
	if !ok || total <= 0 {
		t.Fatalf("width = %v ok=%v", total, ok)
	}
	start, ok := f.ShapedCaretX(text, 0)
	if !ok || start != total {
		t.Fatalf("start caret = %v ok=%v want %v", start, ok, total)
	}
	if _, ok := f.ShapedCaretX(text, len(text)); !ok {
		t.Fatal("no end caret")
	}
	if idx, ok := f.ShapedIndexAtX(text, total); !ok || idx != 0 {
		t.Fatalf("index at right = %d ok=%v", idx, ok)
	}
}

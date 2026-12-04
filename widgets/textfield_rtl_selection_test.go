package widgets

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

// TestShapedRTFSelectionPaints is the RTL selection contract: with shaped
// support on and a real Arabic face, selecting an Arabic run must paint a
// selection band. The exact band geometry is covered by shaped-caret tests;
// this guards the paint path and its clip/overlay branch.
func TestShapedRTFSelectionPaints(t *testing.T) {
	ff, err := graphics.LoadFontFace("../graphics/textshape/testdata/fonts/NotoSansArabic-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	graphics.SetShapedTextSupport(true)
	defer graphics.SetShapedTextSupport(false)

	tf := NewTextField()
	th := tf.TextFieldTheme.Copy()
	th.Font = ff.Font(22)
	th.SelectionInk = graphics.Color(0xFFFF00FF)
	tf.TextFieldTheme = th
	tf.Text = "مرحبا"
	tf.CursorPos = len(tf.Text)
	tf.SelectStart, tf.SelectEnd = 0, len(tf.Text)
	tf.Focused = true
	tf.SetFrameRect(graphics.NewRect(0, 0, 220, 40))

	dev := graphics.NewSoftDevice(220, 40)
	tf.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 220, 40))
	want := uint32(th.SelectionInk)
	n := 0
	for _, p := range dev.Pixels() {
		if p == want {
			n++
		}
	}
	if n == 0 {
		t.Fatal("shaped Arabic selection painted no selection ink")
	}
}

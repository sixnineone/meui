package widgets

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/theme"
)

func TestTabPanelOverflowArrowIsVisible(t *testing.T) {
	tp := NewTabPanel()
	for i := 0; i < 12; i++ {
		tp.AddTab("A long tab title", NewLabel().SetText("x"))
	}
	tp.SetFrameRect(graphics.NewRect(0, 0, 360, 240))
	dev := graphics.NewSoftDevice(360, 240)
	dev.Clear(0xFF202124)
	tp.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 360, 240))
	img := dev.Image()
	accent := theme.DefaultTheme.Accent
	want := uint8((accent >> 16) & 0xFF)
	for y := 4; y < 28; y++ {
		for x := 342; x < 359; x++ {
			if img.Pix[(y*img.Stride)+x*4] == want {
				return
			}
		}
	}
	t.Fatalf("no accent arrow pixels near the right edge; accent=%08x", accent)
}

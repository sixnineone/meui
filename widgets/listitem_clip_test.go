package widgets

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestThreeLineListItemClipsAndClampsSecondary(t *testing.T) {
	li := NewListItem()
	li.SetVariant(ListItemThreeLine)
	li.SetPrimary("Three lines")
	li.SetSecondary("a secondary line long enough to wrap onto several more lines than fit")
	li.SetFrameRect(graphics.NewRect(0, 0, 250, 88))

	dev := graphics.NewTestDevice(250, 88)
	li.Paint(graphics.NewCanvas(dev), li.FrameRect())
	if dev.Calls["ClipRect"] == 0 {
		t.Fatal("row did not clip its wrapped secondary text to its bounds")
	}
	if li.secondaryLabel.MaxLines < 1 {
		t.Fatalf("secondary max lines = %d, want a positive clamp", li.secondaryLabel.MaxLines)
	}
}

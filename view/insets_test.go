package view

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestContentRectSubtractsSafeArea(t *testing.T) {
	got := ContentRect(360, 640, platform.Insets{Top: 24, Right: 16, Bottom: 20, Left: 16})
	want := graphics.Rect{X: 16, Y: 24, Width: 328, Height: 596}
	if got != want {
		t.Fatalf("ContentRect = %+v, want %+v", got, want)
	}
}

func TestContentRectClampsAndIgnoresKeyboard(t *testing.T) {
	got := ContentRect(20, 20, platform.Insets{Top: 30, Left: 30, Keyboard: 300})
	if got.Width != 0 || got.Height != 0 {
		t.Fatalf("ContentRect did not clamp: %+v", got)
	}
	if got.X != 30 || got.Y != 30 {
		t.Fatalf("ContentRect origin = %.0f,%.0f, want 30,30", got.X, got.Y)
	}
}

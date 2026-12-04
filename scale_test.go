package meui

import (
	"testing"

	"github.com/sixnineone/meui/theme"
)

func TestWindowDisplayScalePreservesThemeAtOneAndDouble(t *testing.T) {
	old := theme.DefaultTheme
	th := theme.LightTheme()
	th.SetFontSizeSmall(8).SetFontSizeMedium(10).SetFontSizeLarge(12).SetFontSizeTitle(14)
	theme.SetDefaultTheme(th)
	defer theme.SetDefaultTheme(old)

	w := NewWindow()
	baseSize := theme.DefaultTheme.BaseFont.Size()
	w.SetDisplayScale(1)
	if theme.DefaultTheme.FontSizeMedium != 10 || theme.DefaultTheme.BaseFont.Size() != baseSize {
		t.Fatalf("scale 1 shrank the theme: medium=%v base=%v", theme.DefaultTheme.FontSizeMedium, theme.DefaultTheme.BaseFont.Size())
	}

	w.SetDisplayScale(2)
	if theme.DefaultTheme.FontSizeMedium != 20 || theme.DefaultTheme.BaseFont.Size() != baseSize*2 {
		t.Fatalf("scale 2: medium=%v base=%v", theme.DefaultTheme.FontSizeMedium, theme.DefaultTheme.BaseFont.Size())
	}

	w.SetDisplayScale(1)
	if theme.DefaultTheme.FontSizeMedium != 10 || theme.DefaultTheme.BaseFont.Size() != baseSize {
		t.Fatalf("scale 1 did not restore: medium=%v base=%v", theme.DefaultTheme.FontSizeMedium, theme.DefaultTheme.BaseFont.Size())
	}
}

package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
)

func TestSpinBoxLocaleFormatting(t *testing.T) {
	sb := NewSpinBox()
	sb.Value = 1234.5
	sb.Decimals = 2
	if got := sb.formatValue(); got != "1234.50" {
		t.Fatalf("legacy format=%q, want 1234.50", got)
	}
	sb.Locale = meui.LocaleDeDE
	sb.LocaleSet = true
	if got := sb.formatValue(); got != "1.234,50" {
		t.Fatalf("de format=%q, want 1.234,50", got)
	}
	v, err := sb.parseValue("1.234,50")
	if err != nil || v != 1234.5 {
		t.Fatalf("de parse=%v err=%v", v, err)
	}
	// The composed display string wraps prefix/suffix around it.
	sb.Prefix = "EUR "
	sb.Suffix = " total"
	if got := sb.GetText(); got != "EUR 1.234,50 total" {
		t.Fatalf("display=%q", got)
	}
}

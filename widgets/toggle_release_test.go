package widgets

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

// Mobile tap semantics: Switch and RadioButton arm on press and commit
// on release-inside only. Toggling on press flipped them when a scroll
// started on the control.
func TestSwitchTogglesOnReleaseInsideOnly(t *testing.T) {
	s := NewSwitch()
	s.SetFrameRect(graphics.NewRect(0, 0, 52, 28))
	if !s.OnMouseDown(10, 10, 0) {
		t.Fatal("press not accepted")
	}
	if s.Checked {
		t.Fatal("switch toggled on press, want release")
	}
	s.OnMouseUp(10, 10, 0)
	if !s.Checked {
		t.Fatal("switch did not toggle on release-inside")
	}
	// Press then release outside: no toggle.
	s.OnMouseDown(10, 10, 0)
	s.OnMouseUp(500, 500, 0)
	if !s.Checked {
		t.Fatal("switch toggled on release-outside")
	}
	// Cancelled press: no toggle.
	s.OnMouseDown(10, 10, 0)
	s.CancelPress()
	s.OnMouseUp(10, 10, 0)
	if !s.Checked {
		t.Fatal("switch toggled after CancelPress")
	}
}

func TestRadioSelectsOnReleaseInsideOnly(t *testing.T) {
	a := NewRadioButton()
	a.SetFrameRect(graphics.NewRect(0, 0, 120, 28))
	a.SetGroupID("g")
	b := NewRadioButton()
	b.SetFrameRect(graphics.NewRect(0, 40, 120, 28))
	b.SetGroupID("g")
	a.OnMouseDown(10, 10, 0)
	if a.Selected {
		t.Fatal("radio selected on press, want release")
	}
	a.OnMouseUp(10, 10, 0)
	if !a.Selected {
		t.Fatal("radio did not select on release-inside")
	}
	b.OnMouseDown(10, 50, 0)
	b.OnMouseUp(500, 500, 0)
	if b.Selected {
		t.Fatal("radio selected on release-outside")
	}
}

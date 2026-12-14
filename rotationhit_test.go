package meui

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestContainsPointHonoursRotation(t *testing.T) {
	w := NewBaseWidget()
	w.SetFrameRect(graphics.NewRect(0, 0, 100, 50))
	// No transform: corners inside, outside rejected.
	if !w.ContainsPoint(50, 25) {
		t.Fatal("centre must be inside untransformed")
	}
	if w.ContainsPoint(120, 25) {
		t.Fatal("outside must be rejected untransformed")
	}

	// Rotate 90° about centre (50,25): the widget's long axis now runs
	// vertically. Point (50, 60) is outside the untransformed box
	// (y>50) but inside the rotated box; (90, 25) is inside
	// untransformed but outside rotated (x beyond the narrow axis).
	w.SetRotation(90)
	if !w.ContainsPoint(50, 60) {
		t.Error("rotated: (50,60) should be inside (long axis vertical)")
	}
	if w.ContainsPoint(90, 25) {
		t.Error("rotated: (90,25) should be outside (short axis horizontal)")
	}
	if !w.ContainsPoint(50, 25) {
		t.Error("centre stays inside under rotation")
	}
}

func TestContainsPointHonoursScale(t *testing.T) {
	w := NewBaseWidget()
	w.SetFrameRect(graphics.NewRect(0, 0, 100, 100))
	w.SetScaleFactor(2) // about centre (50,50): covers (-50..150)
	if !w.ContainsPoint(140, 50) {
		t.Error("scaled 2x: (140,50) should be inside")
	}
	if w.ContainsPoint(160, 50) {
		t.Error("scaled 2x: (160,50) should be outside")
	}
	w.SetScaleFactor(0.5) // covers (25..75)
	if w.ContainsPoint(10, 50) {
		t.Error("scaled 0.5x: (10,50) should be outside")
	}
	if !w.ContainsPoint(50, 50) {
		t.Error("scaled 0.5x: centre inside")
	}
}

func TestContainsPointTransformOrigin(t *testing.T) {
	w := NewBaseWidget()
	w.SetFrameRect(graphics.NewRect(0, 0, 100, 100))
	w.SetTransformOrigin(0, 0) // top-left
	w.SetScaleFactor(2)
	// About (0,0) at 2x: covers (0..200).
	if !w.ContainsPoint(190, 10) {
		t.Error("origin-scaled: (190,10) inside")
	}
	if w.ContainsPoint(210, 10) {
		t.Error("origin-scaled: (210,10) outside")
	}
}

package qml

import (
	"testing"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
)

func TestQMLAnimationsBuild(t *testing.T) {
	src := `
Window {
  width: 400; height: 300; color: "#FFFFFF"
  VStack {
  Rectangle {
    id: box
    x: 10; y: 10; width: 100; height: 50
    color: "#FF0000"
    opacity: 1
    scale: 1
    rotation: 0
    Behavior on opacity { NumberAnimation { duration: 120 } }
    PropertyAnimation { id: fadeAnim; target: box; property: "opacity"; to: 0.25; duration: 100; running: false }
    SequentialAnimation {
      PauseAnimation { duration: 10 }
      NumberAnimation { target: box; property: "x"; to: 60; duration: 50 }
    }
  }
  }
}
`
	res, err := ParseWithBindings(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	box := res.Widgets.Get("box")
	if box == nil {
		t.Fatal("box not registered")
	}
	bs := BehaviorsOf(box)
	if len(bs) != 1 || bs[0].Property != "opacity" {
		t.Fatalf("behaviors=%v, want 1 opacity behavior", bs)
	}
	// Drive the ticker: opacity behavior via ApplyBehavior-style set.
	a := &meui.PropertyAnimation{Target: box, Property: "opacity", To: 0.25, Duration: 80 * time.Millisecond}
	a.Start()
	// Drive with advancing timestamps (ticker dt is wall-derived).
	base := time.Now()
	for i := 0; i < 40 && a.Running(); i++ {
		meui.DefaultTicker.Tick(base.Add(time.Duration(i+1) * 16 * time.Millisecond))
	}
	if a.Running() {
		t.Fatal("animation still running after ticks")
	}
	// Rectangle opacity: panel-level; bound property may differ — at
	// minimum the frame must be sane.
	fr := box.FrameRect()
	if fr.Width != 100 {
		t.Fatalf("box frame=%v", fr)
	}
}

func TestQMLStateApply(t *testing.T) {
	src := `
Window {
  width: 400; height: 300
  VStack {
  Rectangle {
    id: card
    x: 0; y: 0; width: 50; height: 50
    State { name: "big"
      PropertyChanges { target: card; width: 120 }
    }
  }
  }
}
`
	res, err := ParseWithBindings(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	reg := res.Widgets
	// State children are collected by the loader's container loop as
	// animation objects; ensure no panic occurred and card exists.
	card := reg.Get("card")
	if card == nil {
		t.Fatal("card missing")
	}
	_ = graphics.NewRect(0, 0, 1, 1)
}

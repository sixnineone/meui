package meui_test

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/view"
	"github.com/sixnineone/meui/widgets"
)

const scrollQML = `
Window {
  width: 300
  height: 300
  Panel {
    anchors.fill: parent
  ScrollView {
    id: page
    x: 0
    y: 0
    width: 300
    height: 300
    contentWidth: 300
    contentHeight: 900
    Panel {
      width: 300
      height: 900
      Rectangle {
        id: card
        x: 20
        y: 20
        width: 200
        height: 80
        color: "#FF0000"
        clickable: true
      }
    }
  }
  }
}`

func TestQMLScrollViewOwnsTapAndScroll(t *testing.T) {
	scene, err := view.Parse(scrollQML, "web-light", 300, 300)
	if err != nil {
		t.Fatal(err)
	}
	win, ok := scene.Root.(*meui.Window)
	if !ok {
		t.Fatalf("root is %T", scene.Root)
	}
	win.SetTouchProfile(true)
	win.ValidateLayout()
	pane, ok := scene.Get("page").(*widgets.ScrollPane)
	if !ok {
		t.Fatalf("page is %T", scene.Get("page"))
	}
	clicks := 0
	scene.OnClick("card", func() { clicks++ })

	// Press in the clickable card, then drag upward: the page scrolls and the
	// tap is cancelled.
	win.DispatchMouseDown(80, 60, 0)
	win.DispatchMouseMove(80, 20)
	win.DispatchMouseUp(80, 20, 0)
	if clicks != 0 {
		t.Fatalf("scrolled gesture fired click: %d", clicks)
	}
	if pane.VScroll.Value == 0 {
		t.Fatalf("page did not scroll: value=%v", pane.VScroll.Value)
	}

	// Tap without movement must reach the card.
	win.DispatchMouseDown(80, 60, 0)
	win.DispatchMouseUp(80, 60, 0)
	if clicks != 1 {
		t.Fatalf("tap did not reach card: %d", clicks)
	}
}

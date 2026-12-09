package meui_test

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/widgets"
)

func TestTouchCancelClearsDirectButtonPress(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	win.SetTouchProfile(true)
	btn := widgets.NewButton()
	btn.SetText("Cancel")
	btn.SetFrameRect(graphics.NewRect(20, 20, 160, 48))
	clicks := 0
	btn.SetOnClicked(func() { clicks++ })
	win.AddChild(btn)
	win.ValidateLayout()
	btn.SetFrameRect(graphics.NewRect(20, 20, 160, 48))

	win.DispatchMouseDown(60, 40, 0)
	if !btn.Pressed {
		t.Fatal("button did not receive press")
	}
	win.DispatchTouchCancel()
	if btn.Pressed {
		t.Fatal("touch cancel left the button pressed")
	}
	win.DispatchMouseUp(60, 40, 0)
	if clicks != 0 {
		t.Fatalf("touch cancel fired a click: %d", clicks)
	}
}

func TestTouchCancelClearsQMLPanelPress(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	win.SetTouchProfile(true)
	p := meui.NewPanel()
	p.SetFrameRect(graphics.NewRect(20, 20, 160, 48))
	p.SetClickable(true)
	clicks := 0
	p.SetOnClick(func() { clicks++ })
	win.AddChild(p)
	win.ValidateLayout()
	p.SetFrameRect(graphics.NewRect(20, 20, 160, 48))

	win.DispatchMouseDown(60, 40, 0)
	if !p.Pressed() {
		t.Fatal("panel did not arm click")
	}
	win.DispatchTouchCancel()
	if p.Pressed() {
		t.Fatal("touch cancel left panel pressed")
	}
	win.DispatchMouseUp(60, 40, 0)
	if clicks != 0 {
		t.Fatalf("touch cancel fired panel click: %d", clicks)
	}
}

func TestTouchCancelClearsPopupLayerPress(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	win.SetTouchProfile(true)
	panel := meui.NewPanel()
	panel.SetFrameRect(graphics.NewRect(40, 40, 200, 120))
	btn := widgets.NewButton()
	btn.SetText("Popup")
	btn.SetFrameRect(graphics.NewRect(20, 20, 140, 44))
	clicks := 0
	btn.SetOnClicked(func() { clicks++ })
	panel.AddChild(btn)
	layer := win.LayerManager.AddLayer(10, panel)
	layer.SetFrameRect(panel.FrameRect())
	win.MarkForRedraw()

	win.DispatchMouseDown(40+20+20, 40+20+20, 0)
	if !btn.Pressed {
		t.Fatal("popup button did not receive press")
	}
	win.DispatchTouchCancel()
	if btn.Pressed {
		t.Fatal("popup button stayed pressed after cancel")
	}
	win.DispatchMouseUp(40+20+20, 40+20+20, 0)
	if clicks != 0 {
		t.Fatalf("popup cancel fired click: %d", clicks)
	}
}

func TestBackCancelsArmedPress(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 300, 300))
	win.SetTouchProfile(true)
	btn := widgets.NewButton()
	btn.SetText("Back")
	btn.SetFrameRect(graphics.NewRect(20, 20, 160, 48))
	clicks := 0
	btn.SetOnClicked(func() { clicks++ })
	win.AddChild(btn)
	win.ValidateLayout()
	btn.SetFrameRect(graphics.NewRect(20, 20, 160, 48))

	win.DispatchMouseDown(60, 40, 0)
	if !btn.Pressed {
		t.Fatal("button did not press")
	}
	win.HandleEvent(&platform.Event{Type: platform.EventBack})
	if btn.Pressed {
		t.Fatal("back left the button armed")
	}
	win.DispatchMouseUp(60, 40, 0)
	if clicks != 0 {
		t.Fatalf("back released into a click: %d", clicks)
	}
}

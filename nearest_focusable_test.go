package meui_test

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/widgets"
)

// Regression: a focusable container ancestor (TabPanel) above a text field
// must not steal the window focus on tap. focusedChild was the panel, so
// TextInputArea stayed inactive and the Android soft keyboard never showed.
func TestTapFieldInsideFocusableContainerFocusesField(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	win.SetTouchProfile(true)

	panel := widgets.NewTabPanel()
	panel.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	page := meui.NewPanel()
	page.SetFrameRect(graphics.NewRect(0, 30, 400, 370))
	tf := widgets.NewTextField()
	tf.SetFrameRect(graphics.NewRect(10, 10, 200, 40))
	page.AddChild(tf)
	panel.AddTab("T", page)
	win.AddChild(panel)
	win.ValidateLayout()
	page.SetFrameRect(graphics.NewRect(0, 30, 400, 370))
	tf.SetFrameRect(graphics.NewRect(10, 10, 200, 40))

	// Field sits at window (10,40)-(210,80) once the tab bar offset applies.
	win.HandleEvent(&platform.Event{Type: platform.EventMouseDown, Pos: graphics.Point{X: 50, Y: 55}, Button: 0})
	active, _ := win.TextInputArea()
	if !active {
		t.Fatalf("TextInputArea inactive after tap; focusedChild=%T", win.FocusedChild())
	}
	if win.FocusedChild() != meui.Widget(tf) {
		t.Fatalf("focusedChild=%T, want the TextField", win.FocusedChild())
	}
}

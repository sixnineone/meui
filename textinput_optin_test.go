package meui_test

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/widgets"
)

func TestKeyboardOnlyForEditableTextWidgets(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))

	tf := widgets.NewTextField()
	tf.SetFrameRect(graphics.NewRect(10, 10, 200, 40))
	win.AddChild(tf)
	table := widgets.NewTable()
	table.SetFrameRect(graphics.NewRect(10, 60, 200, 100))
	win.AddChild(table)
	combo := widgets.NewComboBox()
	combo.SetFrameRect(graphics.NewRect(10, 170, 200, 40))
	win.AddChild(combo)

	win.SetFocusedChild(tf)
	if active, _ := win.TextInputArea(); !active {
		t.Fatal("focused TextField did not request the keyboard")
	}
	win.SetFocusedChild(table)
	if active, _ := win.TextInputArea(); active {
		t.Fatal("focused Table requested the keyboard outside cell editing")
	}
	win.SetFocusedChild(combo)
	if active, _ := win.TextInputArea(); active {
		t.Fatal("non-editable ComboBox requested the keyboard")
	}
}

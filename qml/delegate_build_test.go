package qml

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/widgets"
)

func TestQMLDelegateListViewBuildsModelRows(t *testing.T) {
	res, err := ParseWithBindings(`Window {
  width: 390
  height: 844
  ListView {
    id: playlist
    width: 300
    height: 200
    model: [
      { id: "tidal", title: "Tidal Almanac", subtitle: "Low Orbit Choir" },
      { id: "condensation", title: "Condensation", subtitle: "Aunt Fern's Radio" }
    ]
    delegate: ListItem {
      height: 60
      text: model.title
      secondary: model.subtitle
    }
  }
}`)
	if err != nil {
		t.Fatal(err)
	}
	root, ok := res.Widget.(*meui.Window)
	if !ok {
		t.Fatalf("root = %T", res.Widget)
	}
	lv, ok := root.Children()[0].(*widgets.DelegateListView)
	if !ok {
		t.Fatalf("ListView = %T, want *widgets.DelegateListView", root.Children()[0])
	}
	lv.SetFrameRect(graphics.NewRect(0, 0, 300, 200))
	lv.Paint(graphics.NewCanvas(graphics.NewTestDevice(300, 200)), graphics.NewRect(0, 0, 300, 200))
	rows := lv.Children()
	if len(rows) != 2 {
		t.Fatalf("built rows = %d, want 2", len(rows))
	}
	first, ok := rows[0].(*widgets.ListItem)
	if !ok {
		t.Fatalf("row = %T, want *widgets.ListItem", rows[0])
	}
	if got := first.PrimaryText(); got != "Tidal Almanac" {
		t.Fatalf("primary = %q", got)
	}
	if got := first.SecondaryText(); got != "Low Orbit Choir" {
		t.Fatalf("secondary = %q", got)
	}

	var selected int = -1
	lv.SetOnItemSelected(func(index int, item interface{}) { selected = index })
	lv.OnMouseDown(100, 90, 0)
	lv.OnMouseUp(100, 90, 0)
	if selected != 1 {
		t.Fatalf("selected = %d, want 1", selected)
	}
	rows = lv.Children()
	if len(rows) > 1 {
		if second, ok := rows[1].(*widgets.ListItem); ok && !second.Selected() {
			t.Fatal("delegate row was not marked selected")
		}
	}
}

func TestQMLDelegateNestedBindingsAndVirtualization(t *testing.T) {
	var model strings.Builder
	model.WriteString("[")
	for i := 0; i < 100; i++ {
		if i > 0 {
			model.WriteString(",")
		}
		fmt.Fprintf(&model, `{ id: "r%d", title: "Record %d" }`, i, i)
	}
	model.WriteString("]")
	src := `Window { width: 390; height: 844
  ListView { id: list; width: 300; height: 100; rowHeight: 20
    model: ` + model.String() + `
    delegate: Rectangle {
      height: 20
      Label { text: model.title }
    }
  }
}`
	res, err := ParseWithBindings(src)
	if err != nil {
		t.Fatal(err)
	}
	root := res.Widget.(*meui.Window)
	lv := root.Children()[0].(*widgets.DelegateListView)
	lv.Paint(graphics.NewCanvas(graphics.NewTestDevice(300, 100)), graphics.NewRect(0, 0, 300, 100))
	if got := len(lv.Children()); got == 0 || got > 10 {
		t.Fatalf("virtualized rows = %d, want a small window", got)
	}
	row, ok := lv.Children()[0].(*meui.Panel)
	if !ok {
		t.Fatalf("row = %T", lv.Children()[0])
	}
	label, ok := row.Children()[0].(*widgets.Label)
	if !ok || label.Text != "Record 0" {
		t.Fatalf("nested label = %#v", row.Children()[0])
	}
}

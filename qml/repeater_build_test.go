package qml

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/widgets"
)

func TestQMLRepeaterExpandsDelegateIntoParent(t *testing.T) {
	res, err := ParseWithBindings(`Window {
  width: 390
  height: 844
  VStack {
    Repeater {
      model: [
        { title: "One", subtitle: "first" },
        { title: "Two", subtitle: "second" }
      ]
      delegate: ListItem {
        height: 48
        text: model.title
        secondary: model.subtitle
      }
    }
  }
}`)
	if err != nil {
		t.Fatal(err)
	}
	root := res.Widget.(*meui.Window)
	stack := root.Children()[0]
	container, ok := stack.(interface{ Children() []meui.Widget })
	if !ok {
		t.Fatalf("stack = %T, not a container", stack)
	}
	if len(container.Children()) != 2 {
		t.Fatalf("repeater produced %d children, want 2", len(container.Children()))
	}
	row, ok := container.Children()[1].(*widgets.ListItem)
	if !ok {
		t.Fatalf("row = %T", container.Children()[1])
	}
	if row.PrimaryText() != "Two" || row.SecondaryText() != "second" {
		t.Fatalf("row text = %q / %q", row.PrimaryText(), row.SecondaryText())
	}
}

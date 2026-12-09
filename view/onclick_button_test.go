package view

import (
	"testing"
)

const buttonClickQML = `
Window {
  width: 240
  height: 120
  Panel {
    anchors.fill: parent
    Button {
      id: goButton
      x: 20
      y: 20
      width: 120
      height: 44
      text: "Go"
    }
  }
}`

func TestSceneOnClickWorksForButton(t *testing.T) {
	scene, err := Parse(buttonClickQML, "web-light", 240, 120)
	if err != nil {
		t.Fatal(err)
	}
	clicked := 0
	if !scene.OnClick("goButton", func() { clicked++ }) {
		t.Fatal("OnClick rejected a Button without a redundant clickable property")
	}
	btn, ok := scene.Get("goButton").(interface {
		OnMouseDown(float32, float32, int) bool
		OnMouseUp(float32, float32, int) bool
	})
	if !ok {
		t.Fatalf("goButton is %T", scene.Get("goButton"))
	}
	if !btn.OnMouseDown(20, 20, 0) || !btn.OnMouseUp(20, 20, 0) {
		t.Fatal("button did not accept the pointer pair")
	}
	if clicked != 1 {
		t.Fatalf("click count = %d, want 1", clicked)
	}
}

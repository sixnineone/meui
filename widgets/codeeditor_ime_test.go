package widgets

import (
	"testing"

	"github.com/sixnineone/meui/platform"
)

func TestEditorUTF8CursorAndDelete(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("aé😊b")
	e.SetCursor(0, 0)
	e.OnKeyDown(platform.KeyRight, 0)
	if e.cursorCol != 1 {
		t.Fatalf("after é cursor=%d", e.cursorCol)
	}
	e.OnKeyDown(platform.KeyRight, 0)
	if e.cursorCol != 3 {
		t.Fatalf("after emoji cursor=%d", e.cursorCol)
	}
	e.OnKeyDown(platform.KeyLeft, 0)
	if e.cursorCol != 1 {
		t.Fatalf("left cursor=%d", e.cursorCol)
	}
	e.OnKeyDown(platform.KeyRight, 0)
	e.OnKeyDown(platform.KeyBackspace, 0)
	if e.Text() != "a😊b" {
		t.Fatalf("backspace text=%q", e.Text())
	}
	e.SetCursor(0, 1)
	e.OnKeyDown(platform.KeyDelete, 0)
	if e.Text() != "ab" {
		t.Fatalf("delete text=%q", e.Text())
	}
}

func TestEditorIMEComposition(t *testing.T) {
	e := NewCodeEditor()
	e.SetFocused(true)
	e.SetText("ab")
	e.SetCursor(0, 2)
	if !e.OnComposition("にほ", 0, 0) {
		t.Fatal("composition rejected")
	}
	if e.Text() != "abにほ" {
		t.Fatalf("preedit=%q", e.Text())
	}
	e.OnComposition("に", 0, 0)
	if e.Text() != "abに" {
		t.Fatalf("replaced preedit=%q", e.Text())
	}
	e.OnComposition("", 0, 0)
	if e.Text() != "ab" {
		t.Fatalf("cancelled preedit=%q", e.Text())
	}
	e.OnComposition("日", 0, 0)
	e.OnComposition("", 0, 0)
	e.OnCharacter('日')
	e.OnCharacter('本')
	if e.Text() != "ab日本" {
		t.Fatalf("committed=%q", e.Text())
	}
}

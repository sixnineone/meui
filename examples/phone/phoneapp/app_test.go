package phoneapp

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/mobile"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/view"
)

func load(t *testing.T, style mobile.Style, w, h int, ins platform.Insets) (*view.Scene, *mobile.Shell) {
	t.Helper()
	scene, err := view.Parse(phoneQML, mobile.Preset(style, false), w, h)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	shell, ok := scene.Get("shell").(*mobile.Shell)
	if !ok {
		t.Fatal("no MobileShell at id shell")
	}
	shell.SetStyle(style)
	if err := wire(scene, shell, style); err != nil {
		t.Fatalf("wire: %v", err)
	}
	shell.OnLayout = func(rect graphics.Rect) { layoutContent(scene, rect) }
	shell.SetFrameRect(graphics.NewRect(0, 0, float32(w), float32(h)))
	shell.SetInsets(ins)
	shell.ValidateLayout()
	shell.ShowPage(0)
	shell.ValidateLayout()
	return scene, shell
}

func TestPagesAreDestinations(t *testing.T) {
	_, shell := load(t, mobile.Android, 360, 640, platform.Insets{})
	if got := shell.PageCount(); got != 4 {
		t.Fatalf("pages = %d, want 4", got)
	}
	want := []string{"Home", "Explore", "Profile", "Kit"}
	for i, p := range shell.Pages() {
		if p.Label != want[i] {
			t.Fatalf("page %d label = %q, want %q", i, p.Label, want[i])
		}
	}
}

func TestSafeAreaAndContentRect(t *testing.T) {
	_, shell := load(t, mobile.Android, 360, 640, platform.Insets{Top: 24, Right: 16, Bottom: 20, Left: 16})
	got := shell.ContentRect()
	if got.Width != 328 {
		t.Fatalf("content width = %.0f, want 328", got.Width)
	}
	if got.Height != 476 {
		t.Fatalf("content height = %.0f, want 476", got.Height)
	}
	if got := shell.Pages()[0].FrameRect(); got.X != 16 || got.Y != 80 {
		t.Fatalf("page frame = %+v, want x=16 y=80", got)
	}
}

func TestTabletUsesRailWidth(t *testing.T) {
	_, shell := load(t, mobile.Android, 800, 900, platform.Insets{})
	if got := shell.ContentRect().Width; got != 720 {
		t.Fatalf("tablet content width = %.0f, want 720", got)
	}
}

func TestPageSwitchAndFAB(t *testing.T) {
	_, shell := load(t, mobile.Android, 360, 640, platform.Insets{})
	shell.SetFABVisible(true)
	shell.ShowPage(1)
	if !shell.Pages()[1].Visible() || shell.Pages()[0].Visible() {
		t.Fatal("page switch did not move visibility")
	}
	shell.ShowPage(3)
	if shell.FABVisible() {
		t.Fatal("the FAB should be hidden on the Kit page")
	}
	if !shell.Pages()[3].Visible() {
		t.Fatal("kit page did not show")
	}
}

func TestIOSStyle(t *testing.T) {
	_, shell := load(t, mobile.IOS, 360, 640, platform.Insets{})
	if shell.Style() != mobile.IOS {
		t.Fatalf("style = %v, want iOS", shell.Style())
	}
}

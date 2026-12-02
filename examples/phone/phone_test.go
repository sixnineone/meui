package main

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/web"
	"github.com/sixnineone/meui/widgets"
)

func visible(w meui.Widget) bool {
	v, ok := w.(interface{ Visible() bool })
	return ok && v.Visible()
}

func load(t *testing.T, ui string, w, h int) *web.Scene {
	t.Helper()
	preset := ui + "-light"
	scene, err := web.Parse(phoneQML, preset, w, h)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	applyUI(scene, ui)
	wire(scene, ui)
	showPage(scene, 0)
	layout(scene, w, h, platform.Insets{}, ui)
	return scene
}

func TestAndroidShellAndSafeArea(t *testing.T) {
	scene, err := web.Parse(phoneQML, "android-light", 360, 640)
	if err != nil {
		t.Fatal(err)
	}
	applyUI(scene, "android")
	wire(scene, "android")
	showPage(scene, 0)
	layout(scene, 360, 640, platform.Insets{Top: 24, Right: 16, Bottom: 20, Left: 16}, "android")

	if got := scene.Get("page").FrameRect(); got.X != 16 || got.Y != 24 || got.Width != 328 || got.Height != 596 {
		t.Fatalf("page = %+v", got)
	}
	if !visible(scene.Get("appBar")) {
		t.Fatal("android app bar hidden")
	}
	if visible(scene.Get("iosHeader")) {
		t.Fatal("iOS header visible on android")
	}
	if !visible(scene.Get("heroAndroid")) || visible(scene.Get("heroIOS")) {
		t.Fatal("wrong hero for android")
	}
	if !visible(scene.Get("fab")) {
		t.Fatal("android FAB hidden")
	}
	if !scene.Get("nav").(*widgets.NavigationBar).Visible() {
		t.Fatal("bottom nav hidden on a phone")
	}
	if got := scene.Get("heroAndroid").FrameRect(); got.Width != 296 {
		t.Fatalf("hero width = %.0f, want 296", got.Width)
	}
	if scene.Get("homeRow1").FrameRect().Width != 296 {
		t.Fatalf("row width = %.0f, want 296", scene.Get("homeRow1").FrameRect().Width)
	}
}

func TestIOSShell(t *testing.T) {
	scene := load(t, "ios", 360, 640)
	if visible(scene.Get("appBar")) {
		t.Fatal("android app bar visible on iOS")
	}
	if !visible(scene.Get("iosHeader")) {
		t.Fatal("iOS header hidden")
	}
	if !visible(scene.Get("heroIOS")) || visible(scene.Get("heroAndroid")) {
		t.Fatal("wrong hero for iOS")
	}
	if visible(scene.Get("fab")) {
		t.Fatal("android FAB visible on iOS")
	}
	if visible(scene.Get("homeIndicator")) {
		t.Fatal("the compact iOS shell should let the OS draw the home indicator")
	}
}

func TestTabletUsesRail(t *testing.T) {
	scene := load(t, "android", 800, 900)
	if got := scene.Get("rail").FrameRect(); got.Width != 80 {
		t.Fatalf("rail width = %.0f", got.Width)
	}
	if visible(scene.Get("nav")) {
		t.Fatal("bottom nav visible on a tablet")
	}
	if got := scene.Get("heroAndroid").FrameRect(); got.Width != 688 {
		t.Fatalf("hero width = %.0f, want 688", got.Width)
	}

}

func TestKitPageAndFAB(t *testing.T) {
	scene := load(t, "android", 360, 640)
	showPage(scene, 3)
	if !visible(scene.Get("kitPage")) {
		t.Fatal("kit page did not show")
	}
	if visible(scene.Get("fab")) {
		t.Fatal("the FAB should not cover the kit")
	}
	if !visible(scene.Get("kitSwipe")) || !visible(scene.Get("kitPull")) {
		t.Fatal("gesture controls are missing from the kit")
	}
}

func TestWideIOSDrawsIndicator(t *testing.T) {
	scene := load(t, "ios", 800, 900)
	if !visible(scene.Get("homeIndicator")) {
		t.Fatal("the wide iOS mock should draw its own home indicator")
	}
}

func TestPagesSwitch(t *testing.T) {
	scene := load(t, "ios", 360, 640)
	showPage(scene, 1)
	if !visible(scene.Get("explorePage")) || visible(scene.Get("homePage")) {
		t.Fatal("page switch did not hide home")
	}
	if got := scene.Get("iosTitle").(*widgets.Label).Text; got != "Explore" {
		t.Fatalf("iOS title = %q", got)
	}
	showPage(scene, 2)
	if !visible(scene.Get("youPage")) {
		t.Fatal("profile page did not show")
	}
	android := load(t, "android", 360, 640)
	showPage(android, 2)
	if visible(android.Get("fab")) {
		t.Fatal("the FAB should not cover the profile page")
	}
}

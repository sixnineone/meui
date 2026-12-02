package main

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/web"
	"github.com/sixnineone/meui/widgets"
)

func load(t *testing.T, w, h int) *web.Scene {
	t.Helper()
	scene, err := web.Parse(phoneQML, "web-light", w, h)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	wire(scene)
	return scene
}

func TestLayoutAppliesSafeArea(t *testing.T) {
	scene := load(t, 360, 640)
	layout(scene, 360, 640, platform.Insets{Top: 24, Right: 16, Bottom: 20, Left: 16})

	page := scene.Get("page")
	if page == nil {
		t.Fatal("no page")
	}
	if got := page.FrameRect(); got.X != 16 || got.Y != 24 || got.Width != 328 || got.Height != 596 {
		t.Fatalf("page = %+v, want {16 24 328 596}", got)
	}
	hero := scene.Get("hero").FrameRect()
	if hero.X != 16 || hero.Y != 12 || hero.Width != 296 {
		t.Fatalf("hero = %+v, want x=16 y=12 w=296", hero)
	}
	nav := scene.Get("nav").(*widgets.NavigationBar)
	if !nav.Visible() {
		t.Fatal("the compact layout must show the navigation bar")
	}
	if got := nav.FrameRect(); got.Y != 532 {
		t.Fatalf("nav y = %.0f, want 532", got.Y)
	}
	// The row's amount and date must stay inside the card after the insets.
	row := scene.Get("row1").FrameRect()
	amount := scene.Get("row1Amount").FrameRect()
	if amount.X+amount.Width > row.Width-6 {
		t.Fatalf("amount overflows the row: amount=%+v row=%+v", amount, row)
	}
}

func TestLayoutSwitchesToTablet(t *testing.T) {
	scene := load(t, 800, 900)
	layout(scene, 800, 900, platform.Insets{})
	if nav := scene.Get("nav").(*widgets.NavigationBar); nav.Visible() {
		t.Fatal("the wide layout must hide the bottom bar")
	}
	if got := scene.Get("hero").FrameRect(); got.X != 24 || got.Width != 364 {
		t.Fatalf("wide hero = %+v, want x=24 w=364", got)
	}
	if quick := scene.Get("quickRow").(*meui.Panel); quick.Visible() {
		t.Fatal("quick actions should be hidden on the wide layout")
	}
}

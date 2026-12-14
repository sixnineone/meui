package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
)

type fakeWebHost struct {
	opened  []string
	rect    [4]float32
	rectSet int
	evals   []string
	loaded  bool
	closed  bool
}

func (f *fakeWebHost) Open(url string) error { f.opened = append(f.opened, url); return nil }
func (f *fakeWebHost) SetRect(x, y, w, h float32) error {
	f.rect = [4]float32{x, y, w, h}
	f.rectSet++
	return nil
}
func (f *fakeWebHost) Eval(js string) error { f.evals = append(f.evals, js); return nil }
func (f *fakeWebHost) Loaded() bool         { return f.loaded }
func (f *fakeWebHost) CanGoBack() bool      { return true }
func (f *fakeWebHost) GoBack() error        { return nil }
func (f *fakeWebHost) Close() error         { f.closed = true; return nil }

func TestWebViewWidgetDrivesHost(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	wv := NewWebView()
	wv.SetFrameRect(graphics.NewRect(100, 50, 200, 100))
	win.AddChild(wv)

	host := &fakeWebHost{}
	wv.SetHost(host)
	wv.Load("https://example.com")
	if len(host.opened) != 1 || host.opened[0] != "https://example.com" {
		t.Fatalf("opened=%v", host.opened)
	}
	dev := graphics.NewTestDevice(400, 400)
	wv.Paint(graphics.NewCanvas(dev), graphics.NewRect(100, 50, 200, 100))
	if host.rectSet == 0 {
		t.Fatal("paint did not position the native view")
	}
	// Normalized: x=100/400=0.25, y=50/400=0.125, w=0.5, h=0.25.
	if host.rect != [4]float32{0.25, 0.125, 0.5, 0.25} {
		t.Fatalf("rect=%v, want [0.25 0.125 0.5 0.25]", host.rect)
	}
	// Second paint with same rect: no redundant SetRect.
	wv.Paint(graphics.NewCanvas(dev), graphics.NewRect(100, 50, 200, 100))
	if host.rectSet != 1 {
		t.Fatalf("rectSet=%d after identical repaint, want 1", host.rectSet)
	}
	wv.Eval("1+1")
	if len(host.evals) != 1 {
		t.Fatal("eval not forwarded")
	}
}

func TestWebViewPlaceholderWithoutHost(t *testing.T) {
	wv := NewWebView()
	wv.SetFrameRect(graphics.NewRect(0, 0, 200, 80))
	wv.Load("https://example.com")
	if wv.Loaded() {
		t.Fatal("Loaded must be false without a host")
	}
	dev := graphics.NewTestDevice(200, 80)
	// Must not panic and must draw the placeholder text op.
	wv.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 200, 80))
	if dev.Total == 0 {
		t.Fatal("placeholder drew nothing")
	}
}

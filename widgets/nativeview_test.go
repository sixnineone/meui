package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

type fakeNativeHost struct {
	opened  string
	rectSet int
	rect    [4]float32
	closed  bool
}

func (f *fakeNativeHost) Open(className string) error {
	f.opened = className
	return nil
}
func (f *fakeNativeHost) SetRect(x, y, w, h float32) error {
	f.rectSet++
	f.rect = [4]float32{x, y, w, h}
	return nil
}
func (f *fakeNativeHost) Close() error { f.closed = true; return nil }

type fakeCameraHost struct {
	started int
	facing  platform.CameraFacing
	stopped int
	rectSet int
	rect    [4]float32
}

func (f *fakeCameraHost) Start(facing platform.CameraFacing) error {
	f.started++
	f.facing = facing
	return nil
}
func (f *fakeCameraHost) SetRect(x, y, w, h float32) error {
	f.rectSet++
	f.rect = [4]float32{x, y, w, h}
	return nil
}
func (f *fakeCameraHost) Stop() error { f.stopped++; return nil }

func testWindowWith(child meui.Widget) *meui.Window {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 400, 400))
	win.AddChild(child)
	win.ValidateLayout()
	return win
}

func TestNativeViewWidgetDrivesHost(t *testing.T) {
	host := &fakeNativeHost{}
	nv := NewNativeView()
	win := testWindowWith(nv)
	// Set the frame after layout (direct children get stretched by
	// the window's layout pass, as in real explicit-frame scenes).
	nv.SetFrameRect(graphics.NewRect(100, 50, 200, 100))
	nv.SetHost(host)
	nv.SetClass("com.example.MapLikeView")
	if host.opened != "com.example.MapLikeView" {
		t.Fatalf("opened=%q", host.opened)
	}
	nv.Paint(graphics.NewCanvas(graphics.NewTestDevice(400, 400)), graphics.NewRect(100, 50, 200, 100))
	if host.rectSet == 0 {
		t.Fatal("paint did not push rect")
	}
	// 200x100 at (100,50) of 400x400 => (0.25, 0.125, 0.5, 0.25).
	if host.rect != [4]float32{0.25, 0.125, 0.5, 0.25} {
		t.Fatalf("rect=%v", host.rect)
	}
	_ = win
	// Visibility hide withdraws the native view.
	nv.OnEffectiveVisibility(false)
	if host.rect != [4]float32{0, 0, 0, 0} {
		t.Fatalf("after hide rect=%v, want zero", host.rect)
	}
}

func TestCameraPreviewWidgetDrivesHost(t *testing.T) {
	host := &fakeCameraHost{}
	cp := NewCameraPreview()
	testWindowWith(cp)
	cp.SetFrameRect(graphics.NewRect(0, 0, 200, 200))
	cp.SetHost(host)
	if host.started != 1 || host.facing != platform.CameraBack {
		t.Fatalf("started=%d facing=%v, want 1/back", host.started, host.facing)
	}
	cp.Paint(graphics.NewCanvas(graphics.NewTestDevice(400, 400)), graphics.NewRect(0, 0, 200, 200))
	if host.rectSet == 0 {
		t.Fatal("paint did not push rect")
	}
	cp.SetFacing(platform.CameraFront)
	if host.stopped != 1 || host.started != 2 || host.facing != platform.CameraFront {
		t.Fatalf("switch: stopped=%d started=%d facing=%v", host.stopped, host.started, host.facing)
	}
	cp.OnEffectiveVisibility(false)
	if host.rect != [4]float32{0, 0, 0, 0} {
		t.Fatalf("after hide rect=%v", host.rect)
	}
}

func TestNativeWidgetsPlaceholderWithoutHost(t *testing.T) {
	// No host: Paint must not panic and must not touch any host.
	nv := NewNativeView()
	testWindowWith(nv)
	nv.Paint(graphics.NewCanvas(graphics.NewTestDevice(400, 400)), graphics.NewRect(0, 0, 100, 40))
	cp := NewCameraPreview()
	testWindowWith(cp)
	cp.Paint(graphics.NewCanvas(graphics.NewTestDevice(400, 400)), graphics.NewRect(0, 0, 100, 40))
}

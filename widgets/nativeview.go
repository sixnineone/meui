package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

// nativeRectOf returns the widget's on-window rect in normalized
// (0..1) fractions, shared by the native-surface widgets (WebView
// keeps its own copy for historical reasons). ok=false when the
// widget is not in a window yet. w is the widget itself (must
// expose Window() via meui.BaseWidget and the Widget interface).
func nativeRectOf(w interface {
	meui.Widget
	Window() *meui.Window
}) (x, y, ww, hh float32, ok bool) {
	win := w.Window()
	if win == nil {
		return 0, 0, 0, 0, false
	}
	fr := w.FrameRect()
	pt := graphics.NewPoint(0, 0)
	if pfr, ok2 := interface{}(w).(interface {
		PointToRoot(float32, float32) graphics.Point
	}); ok2 {
		pt = pfr.PointToRoot(0, 0)
	}
	actual := win.ContentToWindow(graphics.NewRect(pt.X, pt.Y, fr.Width, fr.Height))
	aw, ah := win.ActualSize()
	if aw <= 0 || ah <= 0 {
		return 0, 0, 0, 0, false
	}
	return actual.X / aw, actual.Y / ah, actual.Width / aw, actual.Height / ah, true
}

func paintNativePlaceholder(canvas *graphics.Canvas, rect graphics.Rect, label string) {
	if label == "" {
		return
	}
	paint := graphics.NewPaint()
	paint.SetColor(graphics.Color(0xFF888888))
	font := graphics.SystemFont
	tw := font.TextWidth(label)
	x := rect.X + (rect.Width-tw)/2
	if x < rect.X {
		x = rect.X
	}
	canvas.DrawText(label, x, rect.Y+rect.Height/2, font, paint)
}

// NativeView is a generic native-view placeholder (PLUG-2): the
// backend instantiates a platform view by class name (e.g. a map
// view) inside its rect and composites it above the GL surface.
// Without a host it shows its placeholder text.
type NativeView struct {
	meui.BaseWidget
	host        platform.NativeViewHost
	className   string
	placeholder string
	opened      bool
	lastRect    [4]float32
	needsRect   bool
	hasRect     bool
}

// NewNativeView builds an empty native-view placeholder.
func NewNativeView() *NativeView {
	return &NativeView{BaseWidget: *meui.NewBaseWidget(), placeholder: "NativeView (no native host)"}
}

// SetHost attaches the platform native-view host.
func (w *NativeView) SetHost(host platform.NativeViewHost) *NativeView {
	w.host = host
	if host != nil && w.className != "" && !w.opened {
		if err := host.Open(w.className); err == nil {
			w.opened = true
		}
	}
	w.MarkForRedraw()
	return w
}

// SetClass records the platform class to instantiate (opens it when
// a host is attached).
func (w *NativeView) SetClass(className string) *NativeView {
	w.className = className
	if w.host != nil {
		if err := w.host.Open(className); err == nil {
			w.opened = true
		}
	}
	w.MarkForRedraw()
	return w
}

// ClassName returns the platform class name.
func (w *NativeView) ClassName() string { return w.className }

// SetPlaceholder sets the fallback text shown with no native host.
func (w *NativeView) SetPlaceholder(s string) *NativeView {
	w.placeholder = s
	w.MarkForRedraw()
	return w
}

// OnEffectiveVisibility implements meui.VisibilityAware (see
// WebView): withdraw the native view when an ancestor hides us.
func (w *NativeView) OnEffectiveVisibility(visible bool) {
	if w.host == nil || !w.opened || visible {
		return
	}
	_ = w.host.SetRect(0, 0, 0, 0)
	w.needsRect = true
}

// Paint positions the native view over this widget (normalized rect).
func (w *NativeView) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !w.Visible() {
		return
	}
	if w.host == nil || w.Window() == nil {
		paintNativePlaceholder(canvas, rect, w.placeholder)
		return
	}
	if w.opened {
		if eh, ok := w.host.(platform.NativeViewErrorHost); ok && eh.Error() != "" {
			paintNativePlaceholder(canvas, rect, w.placeholder+" — "+eh.Error())
			return
		}
	}
	x, y, ww, hh, ok := nativeRectOf(w)
	if !ok {
		return
	}
	cur := [4]float32{x, y, ww, hh}
	if w.needsRect || !w.hasRect || cur != w.lastRect {
		w.needsRect = false
		w.hasRect = true
		w.lastRect = cur
		_ = w.host.SetRect(x, y, ww, hh)
	}
}

// SetBoundProperty implements QML binding: "className" instantiates;
// "placeholder" sets fallback text.
func (w *NativeView) SetBoundProperty(propName string, value interface{}) {
	switch propName {
	case "className":
		if s, ok := value.(string); ok {
			w.SetClass(s)
		}
	case "placeholder":
		if s, ok := value.(string); ok {
			w.SetPlaceholder(s)
		}
	}
}

// CameraPreview is a live camera-preview placeholder (PLUG-2): the
// backend streams the camera into a surface over this widget's rect.
// Without a host it shows its placeholder text.
type CameraPreview struct {
	meui.BaseWidget
	host        platform.CameraHost
	facing      platform.CameraFacing
	placeholder string
	started     bool
	lastRect    [4]float32
	needsRect   bool
	hasRect     bool
}

// NewCameraPreview builds an empty camera-preview placeholder
// (rear camera by default).
func NewCameraPreview() *CameraPreview {
	return &CameraPreview{BaseWidget: *meui.NewBaseWidget(), placeholder: "Camera (no native host)"}
}

// SetHost attaches the platform camera host; if a facing was chosen
// it starts the preview immediately.
func (w *CameraPreview) SetHost(host platform.CameraHost) *CameraPreview {
	w.host = host
	if host != nil && !w.started {
		if err := host.Start(w.facing); err == nil {
			w.started = true
		}
	}
	w.MarkForRedraw()
	return w
}

// SetFacing selects the camera (restarts the preview when running).
func (w *CameraPreview) SetFacing(f platform.CameraFacing) *CameraPreview {
	w.facing = f
	if w.host != nil && w.started {
		_ = w.host.Stop()
		w.started = false
		if err := w.host.Start(f); err == nil {
			w.started = true
			w.needsRect = true
		}
	}
	w.MarkForRedraw()
	return w
}

// Facing returns the selected camera.
func (w *CameraPreview) Facing() platform.CameraFacing { return w.facing }

// SetPlaceholder sets the fallback text shown with no native host.
func (w *CameraPreview) SetPlaceholder(s string) *CameraPreview {
	w.placeholder = s
	w.MarkForRedraw()
	return w
}

// OnEffectiveVisibility implements meui.VisibilityAware.
func (w *CameraPreview) OnEffectiveVisibility(visible bool) {
	if w.host == nil || !w.started || visible {
		return
	}
	_ = w.host.SetRect(0, 0, 0, 0)
	w.needsRect = true
}

// Paint positions the preview surface over this widget (normalized
// rect) and starts the camera on first paint with a host.
func (w *CameraPreview) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !w.Visible() {
		return
	}
	if w.host == nil || w.Window() == nil {
		paintNativePlaceholder(canvas, rect, w.placeholder)
		return
	}
	if !w.started {
		if err := w.host.Start(w.facing); err == nil {
			w.started = true
		} else {
			return
		}
	}
	x, y, ww, hh, ok := nativeRectOf(w)
	if !ok {
		return
	}
	cur := [4]float32{x, y, ww, hh}
	if w.needsRect || !w.hasRect || cur != w.lastRect {
		w.needsRect = false
		w.hasRect = true
		w.lastRect = cur
		_ = w.host.SetRect(x, y, ww, hh)
	}
}

// SetBoundProperty implements QML binding: "facing" (string
// "front"/"back"), "placeholder".
func (w *CameraPreview) SetBoundProperty(propName string, value interface{}) {
	switch propName {
	case "facing":
		if s, ok := value.(string); ok {
			if s == "front" {
				w.SetFacing(platform.CameraFront)
			} else {
				w.SetFacing(platform.CameraBack)
			}
		}
	case "placeholder":
		if s, ok := value.(string); ok {
			w.SetPlaceholder(s)
		}
	}
}

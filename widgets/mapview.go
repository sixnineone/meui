package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

// MapViewClassName is the Android Play Services map view class. Apps
// using MapView must link Play Services maps into their build; the
// generic NativeView host instantiates it by reflection and shows
// the placeholder everywhere else (desktop, Play-Services-free
// builds), so scenes degrade gracefully.
const MapViewClassName = "com.google.android.gms.maps.MapView"

// MapView is a native map placeholder (PLUG-2): on Android with
// Play Services linked it hosts a real MapView in its rect;
// elsewhere it paints its placeholder text. Positioned and
// withdrawn exactly like WebView/NativeView.
type MapView struct {
	meui.BaseWidget
	host        platform.NativeViewHost
	placeholder string
	opened      bool
	lastRect    [4]float32
	needsRect   bool
	hasRect     bool
}

// NewMapView builds an empty map placeholder.
func NewMapView() *MapView {
	return &MapView{BaseWidget: *meui.NewBaseWidget(), placeholder: "Map (unavailable on this platform)"}
}

// SetHost attaches the generic native-view host and opens the map
// view class immediately (errors leave the placeholder showing).
func (w *MapView) SetHost(host platform.NativeViewHost) *MapView {
	w.host = host
	if host != nil && !w.opened {
		if err := host.Open(MapViewClassName); err == nil {
			w.opened = true
		}
	}
	w.MarkForRedraw()
	return w
}

// SetPlaceholder sets the fallback text shown with no map available.
func (w *MapView) SetPlaceholder(s string) *MapView {
	w.placeholder = s
	w.MarkForRedraw()
	return w
}

// OnEffectiveVisibility implements meui.VisibilityAware.
func (w *MapView) OnEffectiveVisibility(visible bool) {
	if w.host == nil || !w.opened || visible {
		return
	}
	_ = w.host.SetRect(0, 0, 0, 0)
	w.needsRect = true
}

// Paint positions the map view over this widget (normalized rect).
func (w *MapView) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !w.Visible() {
		return
	}
	if w.host == nil || !w.opened || w.Window() == nil {
		paintNativePlaceholder(canvas, rect, w.placeholder)
		return
	}
	if eh, ok := w.host.(platform.NativeViewErrorHost); ok && eh.Error() != "" {
		paintNativePlaceholder(canvas, rect, w.placeholder+" — "+eh.Error())
		return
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

// SetBoundProperty implements QML binding: "placeholder".
func (w *MapView) SetBoundProperty(propName string, value interface{}) {
	if propName == "placeholder" {
		if s, ok := value.(string); ok {
			w.SetPlaceholder(s)
		}
	}
}

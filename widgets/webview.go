package widgets

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

// WebView is a native-view placeholder widget (PLUG-2): it paints
// nothing (the platform web view composites above the GL surface in
// its rect) and positions the host's web view over itself whenever
// it paints. On backends without a web-view host it shows its
// placeholder text instead, so scenes degrade gracefully.
//
// The app wires the host: wv.SetHost(hostFromAppWebView) then
// wv.Load(url). One web view per process (shared host), matching
// the single native video surface contract.
type WebView struct {
	meui.BaseWidget
	host        platform.WebViewHost
	url         string
	placeholder string
	opened      bool
	lastRect    graphics.Rect
	needsRect   bool
}

// NewWebView builds an empty web-view placeholder.
func NewWebView() *WebView {
	w := &WebView{BaseWidget: *meui.NewBaseWidget(), placeholder: "WebView (no native host)"}
	return w
}

// SetHost attaches the platform web-view host. Nil detaches (the
// widget falls back to its placeholder).
func (w *WebView) SetHost(host platform.WebViewHost) *WebView {
	w.host = host
	if host == nil && w.opened {
		_ = hostClose(w)
		w.opened = false
	}
	if host != nil && w.url != "" && !w.opened {
		if err := host.Open(w.url); err == nil {
			w.opened = true
		}
	}
	w.MarkForRedraw()
	return w
}

func hostClose(w *WebView) error {
	if w.host != nil {
		return w.host.Close()
	}
	return nil
}

// Load opens url in the native web view (or records it until a host
// is attached).
func (w *WebView) Load(url string) *WebView {
	w.url = url
	if w.host != nil {
		if err := w.host.Open(url); err == nil {
			w.opened = true
		}
	}
	w.MarkForRedraw()
	return w
}

// URL returns the loaded (or pending) URL.
func (w *WebView) URL() string { return w.url }

// Eval evaluates JavaScript in the page (no-op without a host).
func (w *WebView) Eval(js string) {
	if w.host != nil {
		_ = w.host.Eval(js)
	}
}

// Loaded reports whether the initial page finished (false without host).
func (w *WebView) Loaded() bool { return w.host != nil && w.host.Loaded() }

// GoBack navigates back when possible.
func (w *WebView) GoBack() {
	if w.host != nil {
		_ = w.host.GoBack()
	}
}

// SetPlaceholder sets the fallback text shown with no native host.
func (w *WebView) SetPlaceholder(s string) *WebView {
	w.placeholder = s
	w.MarkForRedraw()
	return w
}

// OnEffectiveVisibility implements meui.VisibilityAware: when an
// ancestor (e.g. an inactive tab page) hides this widget, Paint
// stops being called, so withdraw the native view explicitly —
// otherwise it lingers over the now-visible page.
func (w *WebView) OnEffectiveVisibility(visible bool) {
	if w.host == nil || !w.opened {
		return
	}
	if !visible {
		_ = w.host.SetRect(0, 0, 0, 0)
		w.needsRect = true
	}
}

// Paint positions the native view over this widget (normalized rect
// via the window's fit mapping) and draws only the placeholder when
// no host is attached. With a host, the rect is left unpainted so
// the native surface shows through (the GL clear underneath does
// not cover the native view, which composites above).
func (w *WebView) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !w.Visible() {
		return
	}
	win := w.Window()
	if w.host == nil || win == nil {
		label := w.placeholder
		if w.url != "" && w.host == nil && label == "" {
			label = "WebView (no native host)"
		}
		if label != "" {
			paint := graphics.NewPaint()
			paint.SetColor(graphics.Color(0xFF888888))
			font := graphics.SystemFont
			tw := font.TextWidth(label)
			// Centre when it fits; left-align (never bleed left of
			// the rect) when the measured width overflows — the
			// font metric can underestimate the shaped width.
			x := rect.X + (rect.Width-tw)/2
			if x < rect.X {
				x = rect.X
			}
			canvas.DrawText(label, x, rect.Y+rect.Height/2, font, paint)
		}
		return
	}
	// Push the native rect (normalized), only when changed.
	fr := w.FrameRect()
	pt := graphics.NewPoint(0, 0)
	if pfr, ok := interface{}(w).(interface {
		PointToRoot(float32, float32) graphics.Point
	}); ok {
		pt = pfr.PointToRoot(0, 0)
	}
	actual := win.ContentToWindow(graphics.NewRect(pt.X, pt.Y, fr.Width, fr.Height))
	aw, ah := win.ActualSize()
	if aw > 0 && ah > 0 && (w.needsRect || actual != w.lastRect) {
		w.needsRect = false
		w.lastRect = actual
		_ = w.host.SetRect(actual.X/aw, actual.Y/ah, actual.Width/aw, actual.Height/ah)
	}
}

// SetBoundProperty implements QML binding for url/host-less scenes:
// "url" loads; "placeholder" sets fallback text.
func (w *WebView) SetBoundProperty(propName string, value interface{}) {
	switch propName {
	case "url":
		if s, ok := value.(string); ok {
			w.Load(s)
		}
	case "placeholder":
		if s, ok := value.(string); ok {
			w.SetPlaceholder(s)
		}
	}
}

// (BoundWidget is the qml package's interface; SetBoundProperty above
// satisfies it structurally.)

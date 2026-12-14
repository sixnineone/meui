package meui

import (
	"fmt"
	"time"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/plugin"
)

// AppOptions configures the application facade.
type AppOptions struct {
	// Title is used for the first window when a window supplies none.
	Title string
	// Size is the default window size when a window supplies none.
	Size graphics.Size
}

// WindowOptions configures one window added to the app.
type WindowOptions struct {
	Title string
	Size  graphics.Size
	// NoChrome skips the standard title bar. The default is to install it: the
	// desktop backends create undecorated windows, so without chrome a window
	// can be neither moved, maximized nor resized. Mobile hosts — where the OS
	// owns the surface — and any app that draws its own chrome pass true.
	NoChrome bool

	// Icon is the window icon used by the window manager and the taskbar.
	// Nil installs DefaultIcon(); set NoIcon to suppress the icon entirely.
	// A backend that cannot set an icon ignores it.
	Icon *graphics.Image
	// NoIcon suppresses the default icon for this window.
	NoIcon bool
}

// App is the toolkit-facing application facade: it opens windows, installs a
// widget tree as their content, and runs the backend event loop. It speaks
// only platform.App, so the backend (SDL3 today) is chosen at the composition
// root and never named here.
type App struct {
	backend     platform.App
	opts        AppOptions
	windows     []platform.Window
	redrawRoots []*Window
	windowRoots []*Window // parallel to windows; nil for rootless windows

	lastAccessibility       time.Time
	accessibilityStop       []func()
	accessibilitySubscribed bool
}

// NewApp wires the facade to a platform backend.
//
//	app := meui.NewApp(sdl3.NewApp(), meui.AppOptions{})
//	app.AddWindow(root, meui.WindowOptions{Title: "TradeUI"})
//	app.Run()
func NewApp(backend platform.App, opts AppOptions) *App {
	return &App{backend: backend, opts: opts}
}

// defaultChrome is the title bar every window gets unless WindowOptions.NoChrome
// is set. The widgets package registers the standard one at init, so an app
// that uses the toolkit's widgets has working chrome with no code of its own.
// meui cannot import widgets itself — that would be a cycle — so the factory
// arrives through this hook, the same way the platform services do.
var defaultChrome func(root *Window, w platform.Window) platform.TitleBar

// SetDefaultChrome registers the title bar AddWindow installs on each window.
// Passing nil disables the default. Called by the widgets package.
func SetDefaultChrome(f func(root *Window, w platform.Window) platform.TitleBar) {
	defaultChrome = f
}

// chromeSetter is the optional capability a backend implements to accept a
// title bar. It is deliberately not part of platform.Window: a backend with no
// chrome to draw (a mobile surface, the renderer-level window) has nothing to
// implement, and requiring a no-op method of it would be noise.
type chromeSetter interface {
	SetTitleBar(platform.TitleBar)
}

// AddWindow opens an OS window, installs root as its content and event sink,
// lays it out against the real window size, and shows it.
func (a *App) AddWindow(root *Window, opts WindowOptions) (platform.Window, error) {
	if opts.Title == "" {
		opts.Title = a.opts.Title
	}
	w, h := int32(opts.Size.Width), int32(opts.Size.Height)
	if w <= 0 || h <= 0 {
		w, h = int32(a.opts.Size.Width), int32(a.opts.Size.Height)
	}
	if w <= 0 || h <= 0 {
		w, h = 1280, 720
	}

	wnd, err := a.backend.CreateWindow(platform.Options{Title: opts.Title, Width: w, Height: h})
	if err != nil {
		return nil, err
	}

	// A backend may hand back a different size than was asked for: SDL on
	// Android forces fullscreen, so the surface is the display's, not the
	// requested 360x640. Lay the content out for the window that actually
	// exists, or everything past the requested width is clipped until the first
	// resize event arrives.
	if aw, ah := wnd.Width(), wnd.Height(); aw > 0 && ah > 0 && (aw != w || ah != h) {
		w, h = aw, ah
	}
	// The touch floor follows THIS WINDOW, not the OS and not the process: a phone-sized surface gets
	// it, a desktop window does not, and a resized window re-derives it (Window.HandleEvent). Deriving
	// it per window is what keeps a small window from changing how every other window's controls are
	// hit-tested — which is exactly what a process-wide switch used to do.
	if root != nil {
		root.setDerivedTouchProfile(wnd.FormFactor() != platform.FormFactorDesktop)
	}

	// Edge-to-edge by default on non-desktop surfaces: the app draws
	// behind the system bars (status bar stays VISIBLE with clock/battery,
	// content keeps out of the insets via Insets()/safe area). Without
	// this, apps that never call SystemBars().SetEdgeToEdge got SDL's
	// immersive fullscreen — hidden chrome plus a dead band on top.
	// Desktop backends report no SystemBars, so this is a no-op there.
	if wnd.FormFactor() != platform.FormFactorDesktop {
		if sb, ok := a.backend.SystemBars(); ok {
			sb.SetEdgeToEdge(true)
		}
	}

	// Window chrome, installed before the content is laid out so the bar's
	// height is accounted for in the very first layout. Without a title bar a
	// borderless window cannot be dragged or resized at all, which is why this
	// is the default rather than something each app re-implements.
	var barH float32
	if !opts.NoChrome && defaultChrome != nil && root != nil {
		if cs, ok := wnd.(chromeSetter); ok {
			if tb := defaultChrome(root, wnd); tb != nil {
				cs.SetTitleBar(tb)
				barH = tb.BarHeight()
			}
		}
	}

	if root != nil {
		// Seed the backend's clear colour from the scene's window
		// background (QML Window color / SetBackground). Without this
		// the SDL window's hardcoded navy clear shows wherever the
		// scene does not paint — fitted cover-fit crops, overscroll —
		// as a dead dark bar that has nothing to do with the app.
		if bgc, ok := root.BackgroundColor(); ok {
			if bs, ok := wnd.(interface{ SetBackgroundColor(graphics.Color) }); ok {
				bs.SetBackgroundColor(bgc)
			}
		}
		wnd.SetContentRect(graphics.Rect{X: 0, Y: 0, Width: float32(w), Height: float32(h) - barH})
		root.SetContentOrigin(0, barH)
		wnd.SetContent(root.AsPanel())
		if ps, ok := wnd.(platform.PaintStateSetter); ok {
			ps.SetPaintState(root.NeedsPaint, func() {
				root.MarkPainted()
				a.publishAccessibilityRoot(root, false)
			})
		}
		wnd.SetSink(root)
		wnd.ValidateLayout()
	}
	wnd.Show()

	// Window icon, after the window is mapped: SDL's X11 backend publishes
	// _NET_WM_ICON when it has a live window.
	icon := opts.Icon
	if icon == nil && !opts.NoIcon {
		icon = DefaultIcon()
	}
	if icon != nil {
		// Optional capability: a backend without an icon surface (the renderer's
		// own window, a test stub) simply does not implement it.
		if setter, ok := wnd.(interface{ SetIcon(*graphics.Image) bool }); ok {
			setter.SetIcon(icon)
		}
	}

	a.windows = append(a.windows, wnd)
	a.windowRoots = append(a.windowRoots, root)
	if root != nil {
		a.redrawRoots = append(a.redrawRoots, root)
		a.subscribeAccessibility(root)
		a.publishAccessibilityRoot(root, true)
	}
	return wnd, nil
}

// PublishAccessibility replaces the backend's virtual accessibility tree for
// every window whose screen reader is active. The paint path does this
// automatically (throttled); this method is for hosts without a paint-state
// backend and for tests.
func (a *App) PublishAccessibility() {
	for _, root := range a.windowRoots {
		a.publishAccessibilityRoot(root, true)
	}
}

func (a *App) publishAccessibilityRoot(root *Window, force bool) {
	if a == nil || root == nil {
		return
	}
	const interval = 100 * time.Millisecond
	if !force && time.Since(a.lastAccessibility) < interval {
		return
	}
	acc, ok := a.backend.Accessibility()
	if !ok || acc == nil || !acc.Enabled() {
		return
	}
	nodes, _ := AccessibilityTreeWithIndex(root)
	_ = acc.SetNodes(nodes)
	a.lastAccessibility = time.Now()
}

func (a *App) subscribeAccessibility(root *Window) {
	if a == nil || root == nil || a.accessibilitySubscribed {
		return
	}
	acc, ok := a.backend.Accessibility()
	if !ok || acc == nil {
		return
	}
	a.accessibilitySubscribed = true
	// Prefer the action-aware channel. Subscribing to both channels would
	// dispatch "activate" twice: the Android bridge reports an activation on
	// both, and a screen reader would see the button fire twice.
	if rich, ok := acc.(platform.AccessibilityActionHandler); ok {
		stop := rich.OnAccessibilityAction(func(id string, action platform.AccessibilityAction) {
			if a.dispatchAccessibility(id, action) {
				a.PublishAccessibility()
			}
		})
		if stop != nil {
			a.accessibilityStop = append(a.accessibilityStop, stop)
		}
		return
	}
	stop := acc.OnAction(func(id string) {
		if a.dispatchAccessibility(id, platform.AccessibilityActivate) {
			a.PublishAccessibility()
		}
	})
	if stop != nil {
		a.accessibilityStop = append(a.accessibilityStop, stop)
	}
}

// dispatchAccessibility routes to the first window's tree. Multi-window
// screen-reader routing needs a backend-provided window identity; the neutral
// backend interface has none yet.
func (a *App) dispatchAccessibility(id string, action platform.AccessibilityAction) bool {
	for _, root := range a.windowRoots {
		if root == nil {
			continue
		}
		return PerformAccessibilityAction(root, id, action)
	}
	return false
}

// Windows returns the windows opened through this app.
func (a *App) Windows() []platform.Window { return a.windows }

// PostTask queues fn on the UI thread (see platform.TaskQueue for the contract).
func (a *App) PostTask(fn func()) { a.backend.PostTask(fn) }

// Run starts the event loop and returns when the last window closes.
func (a *App) Run() error {
	// Plugin lifecycle (PLUG-1): start before the backend loop,
	// stop after it returns (last window closed).
	plugin.StartAll()
	defer plugin.StopAll()
	// Animations request one more frame from inside Value(); the request marks
	// every app window dirty so the idle-frame gate does not freeze them.
	SetAnimationFrameRequester(func() {
		for _, w := range a.redrawRoots {
			if w != nil {
				w.MarkForRedraw()
			}
		}
	})
	defer SetAnimationFrameRequester(nil)
	return a.backend.Run(nil)
}

// Quit closes every window, which ends Run.
func (a *App) Quit() {
	for _, stop := range a.accessibilityStop {
		stop()
	}
	a.accessibilityStop = nil
	a.backend.Quit()
}

// Backend returns the platform backend, for OS services such as the clipboard
// and dialogs.
func (a *App) Backend() platform.App { return a.backend }

// MediaPlayer creates the backend's streaming player. It returns an error on a
// backend that has no media player (desktop SDL today); callers should degrade
// to a visual placeholder rather than failing the screen.
// WebView returns the platform's native web-view host (PLUG-2), or
// an error when the backend has none (desktop/headless). Backends
// opt in by implementing WebView() (platform.WebViewHost, bool) on
// their App, mirroring the MediaPlayerFactory pattern.
func (a *App) WebView() (platform.WebViewHost, error) {
	if a == nil || a.backend == nil {
		return nil, fmt.Errorf("meui: no platform backend")
	}
	wv, ok := a.backend.(interface {
		WebView() (platform.WebViewHost, bool)
	})
	if !ok {
		return nil, fmt.Errorf("meui: platform has no webview service")
	}
	host, ok := wv.WebView()
	if !ok || host == nil {
		return nil, fmt.Errorf("meui: platform has no webview service")
	}
	return host, nil
}

// NativeView returns the platform's generic native-view host
// (PLUG-2), following the WebView() pattern: backends opt in by
// implementing NativeView() (platform.NativeViewHost, bool).
func (a *App) NativeView() (platform.NativeViewHost, error) {
	if a == nil || a.backend == nil {
		return nil, fmt.Errorf("meui: no platform backend")
	}
	nv, ok := a.backend.(interface {
		NativeView() (platform.NativeViewHost, bool)
	})
	if !ok {
		return nil, fmt.Errorf("meui: platform has no native-view service")
	}
	host, ok := nv.NativeView()
	if !ok || host == nil {
		return nil, fmt.Errorf("meui: platform has no native-view service")
	}
	return host, nil
}

// Camera returns the platform's camera-preview host (PLUG-2),
// following the WebView() pattern.
func (a *App) Camera() (platform.CameraHost, error) {
	if a == nil || a.backend == nil {
		return nil, fmt.Errorf("meui: no platform backend")
	}
	cam, ok := a.backend.(interface {
		Camera() (platform.CameraHost, bool)
	})
	if !ok {
		return nil, fmt.Errorf("meui: platform has no camera service")
	}
	host, ok := cam.Camera()
	if !ok || host == nil {
		return nil, fmt.Errorf("meui: platform has no camera service")
	}
	return host, nil
}

func (a *App) MediaPlayer() (platform.MediaPlayer, error) {
	if a == nil || a.backend == nil {
		return nil, fmt.Errorf("meui: no platform backend")
	}
	media, ok := a.backend.Media()
	if !ok || media == nil {
		return nil, fmt.Errorf("meui: platform has no media service")
	}
	factory, ok := media.(platform.MediaPlayerFactory)
	if !ok {
		return nil, fmt.Errorf("meui: platform media has no streaming player")
	}
	return factory.NewMediaPlayer()
}

package meui

import (
	"fmt"
	"log"
	"os"
	"sort"
	"time"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/pathop"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

var windows []*Window

func init() {
	theme.OnThemeChanged(func() {
		for _, w := range windows {
			w.panelToExpose.MarkForRedraw()
		}
	})
}

// Window is the top-level container that receives events and manages children.
type Window struct {
	*BaseContainer
	panelToExpose   *Panel
	layout          interface{}
	padding         float32
	background      graphics.Ink
	opacity         float32
	mouseDownWidget Widget
	hoveredChild    Widget
	// Gesture arena (touch profile). One negotiation per pointer; the
	// primary synthesized pointer is 0, real touch ids map through.
	arena    *GestureArenaManager
	velTrk   map[int]*VelocityTracker
	pressAt  map[int]time.Time
	pressPos map[int]graphics.Point
	// Team recognizers (Slice 2): pinch spans two pointers; double-tap
	// holds the first tap's arena. Both are window-driven.
	scaleRec     ScaleRecognizer
	doubleTap    DoubleTapRecognizer
	downPointers map[int]graphics.Point

	// Per-pointer pressure/kind from the latest events (Slice 5:
	// stylus support). Widgets query PointerPressure during drags.
	pointerPressure map[int]float32
	pointerKind     map[int]platform.PointerKind

	// Frame budget counters (FRAME-3 foundation; see framestats.go).
	frameStats windowFrameCounters

	// inspectorPicked is the last widget hit while MEUI_INSPECTOR=1
	// (DEV-3 click-to-select); painted highlighted by the panel.
	inspectorPicked Widget

	// paintTimes accumulates per-top-level-child paint times while the
	// inspector is on (DEV-3 attribution). Keyed by widget identity.
	paintTimes map[Widget]float64

	// damaged is the set of widgets that requested repaint since the
	// last presented frame (RENDER-4 damage accounting; see damage.go).
	damaged map[Widget]struct{}
	// onResize is the app's hook for the window's CONTENT size changing. It fires
	// only when the size actually changes, from the resize event — not from every
	// SetFrameRect (the paint path and the chrome both call that).
	onResize func(width, height float32)
	// hoverChain is the HoverTarget walk from the last pointer move. It is kept so
	// that a target the pointer has LEFT hears about it: the walk only visits the
	// CURRENT hit's ancestors, so a card beside the new hit (a sibling) would
	// otherwise stay hovered forever — the same "sees the pointer arrive and never
	// leave" defect the chain was introduced to fix, one level out.
	hoverChain    []Widget
	focusedChild  Widget
	capture       interface{}
	LayerManager  *LayerManager
	Drag          *DragManager
	lastModifiers platform.Modifiers
	// keysDown is every key currently held. A UI framework needs it for "is shift down" without trusting
	// the event's modifier bits (which describe the event, not the current state), and for a widget that
	// reacts to a key being HELD rather than pressed.
	keysDown       map[platform.KeyCode]bool
	lastClickCount int

	// lastDevice is the device the window last painted through, so offscreen
	// work started outside a paint pass (drag images, screenshots) has one.
	lastDevice       graphics.Device
	onMouseDown      func(x, y float32, button int)
	onMouseUp        func(x, y float32, button int)
	onMouseMove      func(x, y float32)
	onKeyDown        func(keyCode platform.KeyCode, modifiers platform.Modifiers)
	onFocus          func()
	onBlur           func()
	takeScreenshot   func(*graphics.Image, error)
	renderHasHappend bool
	activeModals     []*ModalPopup
	tooltipWidget    Widget
	tooltipText      string
	tooltipTimer     *time.Timer
	tooltipLayer     *Layer
	ctxMenuBackdrop  *Layer
	ctxMenuContent   *Layer
	// ctxMenuID is the registered name of the id-based context menu that is open, so Escape can
	// dismiss it as a unit (menu + backdrop) without a click.
	ctxMenuID          string
	scaleFactor        float32
	layerPaintExternal bool // host paints layers after the title bar

	// contentOriginX/Y is where the content tree's (0,0) sits in window space.
	// Zero unless the host reserves a strip for window chrome (the custom title
	// bar); the host declares it, and LayerOriginFor uses it so no widget ever
	// does bar arithmetic.
	// onBack is the app's handler for the OS back gesture; see SetOnBack.
	onBack func() bool

	contentOriginX, contentOriginY float32
	focusCycleIdx                  int

	// Fit viewport: a QML scene designed at fitW×fitH is uniformly scaled
	// into the actual surface, preserving aspect ratio and leaving breathing
	// room at the bottom. Input is mapped back into design coordinates.
	fitW, fitH             float32
	fitScale               float32
	fitX, fitY             float32
	fitActualW, fitActualH float32

	// The touch floor is PER WINDOW. touchProfileSet records that this window has an opinion
	// (manual, or derived from its form factor by App.AddWindow); touchProfileAuto records that the
	// opinion was derived, so a resize may re-derive it. Unset falls back to the process default.
	touchProfile     bool
	touchProfileSet  bool
	touchProfileAuto bool

	// onAction is the app's handler for a semantic action from the keymap
	// (platform.Event.Actions). It is the seam an APPLICATION binds shortcuts
	// through, so the toolkit does not have to learn every app's commands.
	onAction func(action string) bool
}

// Scale returns the display's content scale factor (1.0 = normal, 2.0 = Retina).
func (w *Window) Scale() float32 {
	if w.scaleFactor < 1 {
		return 1.0
	}
	return w.scaleFactor
}

// SetDisplayScale overrides the detected display scale. Useful when the window
// moves to a different monitor and the user wants to set the scale explicitly.
func (w *Window) SetDisplayScale(scale float32) {
	if scale < 1 {
		scale = 1.0
	}
	if scale != w.scaleFactor {
		w.setDisplayScale(scale)
	}
}

func (w *Window) setDisplayScale(scale float32) {
	if scale < 1 {
		scale = 1
	}
	w.scaleFactor = scale
	theme.ScaleFonts(theme.DefaultTheme, scale)
	w.markAllNeedsLayout(w)
	w.MarkForRedraw()
}

// Window management
func NewWindow() *Window {
	w := &Window{
		BaseContainer: &BaseContainer{BaseWidget: *NewBaseWidget()},
		LayerManager:  NewLayerManager(),
		keysDown:      map[platform.KeyCode]bool{},
	}
	w.LayerManager.owner = w
	w.Drag = NewDragManager(w)
	w.renderHasHappend = false
	w.needsRedraw = true         // first frame must paint even though nothing changed yet
	w.panelToExpose = NewPanel() // Store reference for MarkForRedraw propagation
	w.panelToExpose.SetFocusable(true)
	frame := w.FrameRect()
	if frame.Width <= 0 {
		frame.Width = 400
	}
	if frame.Height <= 0 {
		frame.Height = 300
	}
	w.panelToExpose.SetFrameRect(frame)

	w.panelToExpose.DrawCallback = func(canvas *graphics.Canvas, rect graphics.Rect) {
		// Auto-detect display scale change
		display := platform.BestDisplayForRect(rect)
		newScale := float32(1.0)
		if display != nil {
			newScale = display.ScaleX
		}
		if newScale != w.scaleFactor {
			w.setDisplayScale(newScale)
		}

		// Update window size from the panel's draw rect (handles resize)
		w.BaseWidget.SetFrameRect(rect)
		w.markAllNeedsLayout(w)

		bgPaint := graphics.NewPaint()
		bgPaint.SetColor(theme.DefaultTheme.Background)

		if w.takeScreenshot != nil && w.renderHasHappend {
			chartImage, err := graphics.NewImageFromDrawing(canvas.Device(), int(rect.Width), int(rect.Height), 72, func(c *graphics.Canvas) {
				c.DrawRect(rect, bgPaint)
				w.Paint(c, rect)
			})
			canvas.DrawImageRectInRect(chartImage, rect, rect, nil, bgPaint)
			w.takeScreenshot(chartImage, err)
			w.takeScreenshot = nil
		} else {
			canvas.DrawRect(rect, bgPaint)
			w.Paint(canvas, rect)
			w.renderHasHappend = true
		}
	}
	w.panelToExpose.MouseDownCallback = func(where graphics.Point, button, clickCount int, mod platform.Modifiers) bool {
		w.lastModifiers = mod
		w.lastClickCount = clickCount
		return w.handleMouseDown(where.X, where.Y, button)
	}
	w.panelToExpose.MouseUpCallback = func(where graphics.Point, button int, mod platform.Modifiers) bool {
		w.lastModifiers = mod
		return w.handleMouseUp(where.X, where.Y, button)
	}
	w.panelToExpose.MouseMoveCallback = func(where graphics.Point, mod platform.Modifiers) bool {
		w.lastModifiers = mod
		w.handleMouseMove(where.X, where.Y)
		return false
	}
	w.panelToExpose.MouseDragCallback = func(where graphics.Point, button int, mod platform.Modifiers) bool {
		w.lastModifiers = mod
		return w.handleMouseDrag(where.X, where.Y, button)
	}
	w.panelToExpose.MouseWheelCallback = func(where, delta graphics.Point, mod platform.Modifiers) bool {
		w.lastModifiers = mod
		return w.handleMouseWheel(where.X, where.Y, delta.X, delta.Y)
	}
	w.panelToExpose.UpdateCursorCallback = func(where graphics.Point) *platform.Cursor {
		return w.handleUpdateCursor(where.X, where.Y)
	}
	w.panelToExpose.RuneTypedCallback = func(ch rune) bool {
		eventDebug("rune %q: focusedChild=%T", ch, w.focusedChild)
		if w.focusedChild != nil {
			if th, ok := w.focusedChild.(interface{ OnCharacter(rune) }); ok {
				th.OnCharacter(ch)
				w.panelToExpose.MarkForRedraw()
				return true
			}
			eventDebug("rune %q: focusedChild %T has no OnCharacter", ch, w.focusedChild)
		}
		if w.LayerManager != nil && w.LayerManager.HandleRune(ch) {
			w.panelToExpose.MarkForRedraw()
			return true
		}
		return true
	}
	windows = append(windows, w)
	log.Printf("Window is ready - user will close when done testing")
	return w
}

func (w *Window) TakeScreenShot(onImg func(i *graphics.Image, err error)) {
	w.takeScreenshot = onImg
}

func (w *Window) AddChild(child Widget) {
	w.children = append(w.children, child)
	if child != nil {
		child.SetParent(w)
	}
	w.needsLayout = true
	w.MarkForRedraw()
}

func (w *Window) MarkForRedraw() {
	w.BaseWidget.MarkForRedraw()
	if w.panelToExpose != nil {
		w.panelToExpose.MarkForRedraw()
	}
}

func (w *Window) handleUpdateCursor(x, y float32) *platform.Cursor {
	if w.LayerManager != nil {
		layer := w.LayerManager.HitTest(x, y)
		if layer != nil && layer.Widget != nil {
			if cp, ok := layer.Widget.(CursorProvider); ok {
				if c := cp.CursorAt(x-layer.X, y-layer.Y); c != nil {
					return c
				}
			}
		}
	}
	child := w.hitTest(x, y)
	for child != nil {
		// The hit-test can return the window itself (empty space) — the
		// window implements CursorAt for the shim's CursorSource query,
		// so re-entering it here would recurse forever.
		if cp0, isW := child.(*Window); isW && cp0 == w {
			break
		}
		if cp, ok := child.(CursorProvider); ok {
			localX, localY := x, y
			if pfr, ok := child.(interface {
				PointFromRoot(float32, float32) graphics.Point
			}); ok {
				pt := pfr.PointFromRoot(x, y)
				localX, localY = pt.X, pt.Y
			}
			if c := cp.CursorAt(localX, localY); c != nil {
				return c
			}
		}
		if p, ok := child.(interface{ Parent() Widget }); ok {
			child = p.Parent()
		} else {
			break
		}
	}
	return nil
}

func (w *Window) cancelTouchCapture() {
	if w.LayerManager != nil {
		w.LayerManager.CancelPress()
	}
	if cw, ok := w.capture.(Widget); ok {
		for p := Widget(cw); p != nil; p = parentOf(p) {
			if pc, ok := p.(PressCanceller); ok {
				pc.CancelPress()
				break
			}
		}
	}
	w.capture = nil
	w.mouseDownWidget = nil
}

// pressOwnerFor lets a container that implements PressOwner take the stream
// instead of the deepest hit. The nearest owner wins, so a nested scroll pane
// beats its outer pane. It is only used on touch-profile windows: desktop
// click/drag behaviour stays exactly as it was.
func pressOwnerFor(start Widget, x, y float32) Widget {
	for p := Widget(start); p != nil; p = parentOf(p) {
		owner, ok := p.(PressOwner)
		if !ok {
			continue
		}
		localX, localY := x, y
		if pfr, ok := p.(interface {
			PointFromRoot(float32, float32) graphics.Point
		}); ok {
			pt := pfr.PointFromRoot(x, y)
			localX, localY = pt.X, pt.Y
		}
		if owner.OwnsPressAt(localX, localY) {
			return p
		}
		// The NEAREST owner has first refusal. If it declines because the hit
		// target is a drag surface, the target owns the gesture; an outer
		// scroll pane must not steal it.
		return start
	}
	return start
}

// ensureArena lazily creates the gesture arena + trackers.
func (w *Window) ensureArena() {
	if w.arena == nil {
		w.arena = NewGestureArenaManager()
	}
	if w.velTrk == nil {
		w.velTrk = make(map[int]*VelocityTracker)
	}
	if w.pressAt == nil {
		w.pressAt = make(map[int]time.Time)
	}
	if w.pressPos == nil {
		w.pressPos = make(map[int]graphics.Point)
	}
}

func (w *Window) trackerFor(id int) *VelocityTracker {
	w.ensureArena()
	tr := w.velTrk[id]
	if tr == nil {
		tr = &VelocityTracker{}
		w.velTrk[id] = tr
	}
	return tr
}

// beginArenaPress opens a negotiation for a touch pointer: the hit
// widget proposes a tap member and (on touch profile, when a press
// owner or drag claimant is involved) a pan member. Long-press joins
// when the hit exposes GestureRecognizerSource with that kind. The
// pointer-down itself still flows through the existing capture path —
// the arena only decides cancellation and tap-vs-pan, it does not
// replace delivery. That layering is deliberate: every widget that
// works today keeps working; the arena adds the one missing piece,
// uniform arbitration when several recognizers could claim the stream.
func (w *Window) beginArenaPress(pointer int, hit Widget, x, y float32, t time.Time) {
	if hit == nil || !w.TouchProfile() {
		return
	}
	w.ensureArena()
	tr := w.trackerFor(pointer)
	tr.Reset()
	tr.AddPosition(t, x, y)
	w.pressAt[pointer] = t
	w.pressPos[pointer] = graphics.Point{X: x, Y: y}
	// Tap member on the hit widget (deferred activation arbitration).
	w.arena.Add(pointer, &arenaMember{w: hit, kind: GestureTap, win: w}, GestureTap)
	// Pan member when the hit (or its nearest press-owner ancestor) is a
	// scroll container: it wins eagerly past slop, rejecting the tap.
	for p := Widget(hit); p != nil; p = parentOf(p) {
		if _, ok := p.(PressOwner); ok {
			w.arena.Add(pointer, &arenaMember{w: p, kind: GesturePan, win: w}, GesturePan)
			break
		}
	}
	if src, ok := hit.(GestureRecognizerSource); ok {
		for _, pr := range src.ProposeGestures() {
			w.arena.Add(pointer, pr.Member, pr.Kind)
		}
	}
}

// arenaMove feeds a move: records velocity, and once displacement
// crosses slop the pan member wins eagerly (tap rejected -> pressed
// state cancelled exactly once, by the arena, not by each widget).
func (w *Window) arenaMove(pointer int, x, y float32, t time.Time) {
	if w.arena == nil || !w.TouchProfile() {
		return
	}
	w.trackerFor(pointer).AddPosition(t, x, y)
	st, ok := w.arena.arenas[pointer]
	if !ok || st.resolved {
		return
	}
	down := w.pressPos[pointer]
	dx, dy := x-down.X, y-down.Y
	if dx*dx+dy*dy > TouchSlop*TouchSlop {
		// Past slop the pan member (if any) claims eagerly. The arena
		// is NOT closed on ordinary moves: Flutter closes after the
		// down-event dispatch completes, and closing here resolved the
		// arena on the first sub-slop move (pan rejected or tap won
		// prematurely) — the device scroll regression. Resolution now
		// happens at eager-win (this branch) or at arenaUp sweep.
		for i, m := range st.members {
			if st.kinds[i] == GesturePan {
				w.arena.Resolve(pointer, m, GesturePan, true)
				break
			}
		}
		// Eager winner recorded: close now so the tap member is rejected
		// (press cancelled) on THIS move — Flutter closes after dispatch;
		// here the first past-slop move is the dispatch-complete point
		// for the pan claim. Sub-slop moves never reach here.
		w.arena.Close(pointer)
	}
	// No Close() here: see above. Close at beginArenaPress completion
	// would be the Flutter-faithful point, but delivery in this toolkit
	// interleaves down/move through the capture path, so the eager-win
	// and up-sweep are the two correct resolution moments.
}

// arenaUp closes and sweeps the negotiation after the release has been
// delivered: tap (if still standing) wins by default; a held arena
// (long-press recognizer) defers via Hold/Release.
func (w *Window) arenaUp(pointer int) {
	if w.arena == nil {
		return
	}
	w.arena.Close(pointer)
	w.arena.Sweep(pointer)
	delete(w.pressAt, pointer)
	delete(w.pressPos, pointer)
}

// ---------------------------------------------------------------------------
// Team recognizers: pinch (scale) + double-tap.
// ---------------------------------------------------------------------------

func (w *Window) ensureDownPointers() {
	if w.downPointers == nil {
		w.downPointers = make(map[int]graphics.Point)
	}
}

// nearestScaleTarget walks ancestors from hit for a ScaleTarget.
func nearestScaleTarget(hit Widget) (ScaleTarget, bool) {
	for p := Widget(hit); p != nil; p = parentOf(p) {
		if st, ok := p.(ScaleTarget); ok {
			return st, true
		}
	}
	return nil, false
}

// nearestDoubleTapTarget walks ancestors from hit for a DoubleTapTarget.
func nearestDoubleTapTarget(hit Widget) (DoubleTapTarget, bool) {
	for p := Widget(hit); p != nil; p = parentOf(p) {
		if dt, ok := p.(DoubleTapTarget); ok {
			return dt, true
		}
	}
	return nil, false
}

// trackPointerDown records a press and arms pinch when a second
// pointer lands over a ScaleTarget. Returns true if the press was
// consumed as the second double-tap (caller should still deliver the
// down through the normal path, but the arena has resolved).
func (w *Window) trackPointerDown(pointer int, hit Widget, x, y float32, t time.Time) {
	if !w.TouchProfile() {
		return
	}
	w.ensureDownPointers()
	w.downPointers[pointer] = graphics.Point{X: x, Y: y}

	// Double-tap: a fresh press inside the pending window + slop over
	// the same target fires OnDoubleTap and rejects the held tap.
	if w.doubleTap.Pending {
		dx, dy := x-w.doubleTap.X, y-w.doubleTap.Y
		if w.doubleTap.Pointer != pointer || t.Sub(w.doubleTap.DownAt) <= DoubleTapTimeout {
			if dx*dx+dy*dy <= TouchSlop*TouchSlop*4 {
				target := w.doubleTap.Target
				held := w.doubleTap.Pointer
				w.endDoubleTapPending(false)
				if w.arena != nil {
					if st, ok := w.arena.arenas[held]; ok {
						for _, m := range st.members {
							m.RejectGesture(GestureTap)
						}
						delete(w.arena.arenas, held)
					}
				}
				if target != nil {
					target.OnDoubleTap(x, y)
				}
			}
		}
	}

	// Pinch arming: second concurrent pointer over a ScaleTarget.
	if len(w.downPointers) == 2 && !w.scaleRec.Arming() {
		var ids [2]int
		var pts [2]graphics.Point
		i := 0
		for id, p := range w.downPointers {
			ids[i], pts[i] = id, p
			i++
		}
		if st, ok := nearestScaleTarget(hit); ok {
			w.scaleRec.Arm(st, ids[0], ids[1], pts[0], pts[1])
		}
	}
}

// trackPointerMove drives the scale recognizer; returns true when the
// move was claimed by pinch (caller skips normal routing).
func (w *Window) trackPointerMove(pointer int, x, y float32) bool {
	if !w.TouchProfile() || !w.scaleRec.Arming() && !w.scaleRec.Claimed() {
		if w.downPointers != nil {
			if _, ok := w.downPointers[pointer]; ok {
				w.downPointers[pointer] = graphics.Point{X: x, Y: y}
			}
		}
		return false
	}
	w.ensureDownPointers()
	p := graphics.Point{X: x, Y: y}
	w.downPointers[pointer] = p
	claimedNow := !w.scaleRec.Claimed()
	if w.scaleRec.PointerMoved(pointer, p) {
		if claimedNow && w.scaleRec.Claimed() {
			// Claim: reject both pointers' arenas so tap/pan stand down.
			if w.arena != nil {
				for _, id := range []int{w.scaleRec.p1, w.scaleRec.p2} {
					if st, ok := w.arena.arenas[id]; ok {
						for mi, m := range st.members {
							m.RejectGesture(st.kinds[mi])
						}
						delete(w.arena.arenas, id)
					}
				}
			}
		}
		return true
	}
	return false
}

// trackPointerUp releases pinch/double-tap bookkeeping. For double-tap
// targets the arena is held instead of swept until the window expires.
func (w *Window) trackPointerUp(pointer int, hit Widget, x, y float32, t time.Time) {
	if !w.TouchProfile() {
		return
	}
	w.ensureDownPointers()
	delete(w.downPointers, pointer)
	if w.pointerPressure != nil {
		delete(w.pointerPressure, pointer)
	}

	// Pinch end.
	if w.scaleRec.Involves(pointer) {
		w.scaleRec.PointerUp(pointer)
	}

	// Double-tap arming: a tap-release (arena still has the tap member
	// unresolved) over a DoubleTapTarget holds instead of sweeping.
	if w.arena != nil && !w.doubleTap.Pending {
		if st, ok := w.arena.arenas[pointer]; ok && !st.resolved {
			if dt, ok := nearestDoubleTapTarget(hit); ok {
				w.doubleTap.Target = dt
				w.doubleTap.Pointer = pointer
				w.doubleTap.X, w.doubleTap.Y = x, y
				w.doubleTap.DownAt = t
				w.doubleTap.Pending = true
				w.doubleTap.elapsed = 0
				w.arena.Hold(pointer)
				if w.doubleTap.cancel == nil {
					w.doubleTap.cancel = DefaultTicker.Subscribe(w.doubleTapTick)
				}
				EnsureTickerFrame()
			}
		}
	}
}

// endDoubleTapPending clears the pending state, firing expiry when
// expire is true (held arena sweeps → single tap wins).
func (w *Window) endDoubleTapPending(expire bool) {
	if !w.doubleTap.Pending {
		return
	}
	ptr := w.doubleTap.Pointer
	w.doubleTap.Pending = false
	w.doubleTap.Target = nil
	if w.doubleTap.cancel != nil {
		w.doubleTap.cancel()
		w.doubleTap.cancel = nil
	}
	if expire && w.arena != nil {
		w.arena.Release(ptr)
	}
}

func (w *Window) doubleTapTick(dt time.Duration) {
	if !w.doubleTap.Pending {
		return
	}
	w.doubleTap.elapsed += dt
	if w.doubleTap.elapsed >= DoubleTapTimeout {
		w.endDoubleTapPending(true)
	}
}

// PointerPressure returns the latest pressure (0..1) reported for a
// pointer (stylus/touch), and whether any pressure was reported this
// press. Pen widgets (drawing surfaces) read it during drags.
func (w *Window) PointerPressure(pointer int) (float32, bool) {
	if w == nil || w.pointerPressure == nil {
		return 0, false
	}
	p, ok := w.pointerPressure[pointer]
	return p, ok
}

// PointerKindOf returns the kind of the latest event for a pointer.
func (w *Window) PointerKindOf(pointer int) platform.PointerKind {
	if w == nil || w.pointerKind == nil {
		return platform.PointerMouse
	}
	if k, ok := w.pointerKind[pointer]; ok {
		return k
	}
	return platform.PointerMouse
}

func (w *Window) trackPointerProps(ev platform.Event) {
	if ev.PointerID == 0 && ev.Kind == platform.PointerMouse && ev.Pressure == 0 {
		return
	}
	if w.pointerPressure == nil {
		w.pointerPressure = make(map[int]float32)
	}
	if w.pointerKind == nil {
		w.pointerKind = make(map[int]platform.PointerKind)
	}
	w.pointerPressure[ev.PointerID] = ev.Pressure
	w.pointerKind[ev.PointerID] = ev.Kind
}

// PointerVelocity returns the tracked velocity for a pointer (px/s).
// Scroll widgets that migrated to the shared tracker read release
// velocity here instead of their own EMA.
func (w *Window) PointerVelocity(pointer int) (float32, float32) {
	w.ensureArena()
	return w.trackerFor(pointer).Velocity()
}

func (w *Window) handleMouseDrag(x, y float32, button int) bool {
	eventDebug("drag at (%.0f,%.0f) capture=%T", x, y, w.capture)
	// Route to layers first (popups, dropdowns, etc.)
	if w.LayerManager != nil && w.LayerManager.HandleMouseMove(x, y) {
		return true
	}
	if w.Drag.Active {
		w.Drag.Update(x, y, 0, 0)
		return true
	}
	// Check if we should start a drag
	if w.mouseDownWidget != nil {
		if w.Drag.StartCheck(w.mouseDownWidget, x, y) {
			return true
		}
	}
	if w.capture == nil {
		return false
	}
	target, ok := w.capture.(Widget)
	if !ok {
		w.capture = nil
		return false
	}
	if el, ok := target.(EventListener); ok {
		localX, localY := x, y
		if pfr, ok := target.(interface {
			PointFromRoot(float32, float32) graphics.Point
		}); ok {
			pt := pfr.PointFromRoot(x, y)
			localX, localY = pt.X, pt.Y
		}
		el.OnMouseMove(localX, localY)
		return true
	}
	return false
}

func (w *Window) handleMouseWheel(x, y float32, dx, dy float32) bool {
	LogEventf("Window", "MouseWheel at (%.0f,%.0f) delta=(%.1f,%.1f)", x, y, dx, dy)

	// Try LayerManager first (dropdowns/popups)
	if w.LayerManager != nil && w.LayerManager.HandleMouseWheel(x, y, dx, dy) {
		return true
	}

	// Walk up parent chain from deepest widget under cursor
	child := w.hitTest(x, y)
	for child != nil {
		if sh, ok := child.(ScrollHandler); ok {
			localX, localY := x, y
			if pfr, ok := child.(interface {
				PointFromRoot(float32, float32) graphics.Point
			}); ok {
				pt := pfr.PointFromRoot(x, y)
				localX, localY = pt.X, pt.Y
			}
			if sh.OnMouseWheel(localX, localY, dx, dy) {
				return true
			}
		}
		if p, ok := child.(interface{ Parent() Widget }); ok {
			child = p.Parent()
		} else {
			break
		}
	}
	return false
}

func (w *Window) handleMouseDown(x, y float32, button int) bool {
	SetKeyboardFocusVisible(false)
	// Window-level notification, delivered for every press regardless of which
	// widget consumes it. SetOnMouseDown stored this handler but nothing ever
	// called it, so the public hook was dead: a caller wiring it saw no presses
	// at all, which reads as "input is broken". It is a notification, not a
	// handler, so it must not change which child handles the press — hence it
	// runs here rather than in the fall-through below, which a hit child never
	// reaches.
	if w.onMouseDown != nil {
		w.onMouseDown(x, y, button)
	}

	// Check if any layer is hit
	layerPresent := w.LayerManager != nil && w.LayerManager.HitTest(x, y) != nil
	if layerPresent {
		handled := w.LayerManager.HandleMouseDown(x, y, button)
		if handled {
			return true
		}
	} else {
		w.dismissNonModalPopups()
	}

	child := w.hitTest(x, y)
	if child != nil && os.Getenv("MEUI_INSPECTOR") == "1" {
		// Inspector picking (DEV-3): remember the deepest hit for the
		// panel highlight. Observation only — routing proceeds.
		w.inspectorPicked = child
	}
	if child != nil {
		// Focus follows the widget the user aimed at, even when a scroll container
		// takes ownership of the pointer below.
		focusTarget := NearestFocusable(child)
		// A wrapper whose PanelAt returns ITSELF (PullToRefresh) hides the
		// deepest widget from hitTest: the field under the tap never becomes
		// the hit, so focus landed on a container ancestor and the soft
		// keyboard never appeared. Ask the hit container for its deepest
		// widget at this point and prefer a text-input there. The wrapper
		// still owns the gesture (capture below is unchanged); only focus
		// follows the field.
		// Only UPGRADE to a text-input found at the tap point: the probe
		// must never downgrade an already-correct focus target (when the
		// hit IS the field's container chain, PanelAt can return a plain
		// page panel whose NearestFocusable is worse than the original).
		// Wrappers like PullToRefresh return THEMSELVES from PanelAt, so
		// the descent follows Content()/Children() links, converting the
		// point at each level, until a real hit (or a text-input) appears.
		if deep := deepestTextInputAt(child, x, y); deep != nil {
			focusTarget = deep
		}
		if w.TouchProfile() {
			child = pressOwnerFor(child, x, y)
		}
		w.Drag.RecordStart(x, y)
		w.mouseDownWidget = child
		w.hoveredChild = child
		w.capture = child

		if focusTarget != nil {
			// The deepest hit is often a label or a cell INSIDE the control the user meant. Focus the
			// nearest focusable ancestor so a framed field, a table or a chart takes the keyboard when
			// the click lands on its face.
			w.setFocus(focusTarget)
		}

		handled := false
		if el, ok := child.(EventListener); ok {
			localX, localY := x, y
			if pfr, ok := child.(interface {
				PointFromRoot(float32, float32) graphics.Point
			}); ok {
				pt := pfr.PointFromRoot(x, y)
				localX, localY = pt.X, pt.Y
			}
			if !child.ContainsPoint(localX, localY) {
				return false
			}
			handled = el.OnMouseDown(localX, localY, button)
		}
		// A press the deepest hit DECLINES bubbles to its ancestors. A label is not
		// the card it sits in, and stopping at the label made every clickable box
		// with text in it inert — the classic "it looks like a button and does
		// nothing". Only a widget that explicitly offers the bubble is asked, so no
		// existing widget's input changes.
		if !handled {
			for p := parentOf(child); p != nil; p = parentOf(p) {
				bh, ok := p.(interface {
					OnBubbledMouseDown(float32, float32, int) bool
				})
				if !ok {
					continue
				}
				pt := bubblePoint(p, x, y)
				if !p.ContainsPoint(pt.X, pt.Y) {
					continue
				}
				if bh.OnBubbledMouseDown(pt.X, pt.Y, button) {
					w.mouseDownWidget = p
					w.capture = p
					break
				}
			}
		}
		return true
	}

	if w.LayerManager != nil && w.LayerManager.HandleMouseDown(x, y, button) {
		return true
	}

	return false
}

func (w *Window) handleMouseUp(x, y float32, button int) bool {
	LogEventf("Window", "MouseUp at (%.0f,%.0f) button=%d", x, y, button)

	if w.Drag.Active {
		w.Drag.End(x, y)
		return true
	}

	if w.LayerManager != nil && w.LayerManager.HandleMouseUp(x, y, button) {
		return true
	}

	handled := false
	if w.mouseDownWidget != nil {
		LogEventf(getDebugName(w.mouseDownWidget), "MouseUp dispatched")
		if el, ok := w.mouseDownWidget.(EventListener); ok {
			localX, localY := x, y
			if pfr, ok := w.mouseDownWidget.(interface {
				PointFromRoot(float32, float32) graphics.Point
			}); ok {
				pt := pfr.PointFromRoot(x, y)
				localX, localY = pt.X, pt.Y
			}
			el.OnMouseUp(localX, localY, button)
		}
		w.mouseDownWidget = nil
		handled = true
	}
	if w.capture != nil {
		w.capture = nil
		handled = true
	}
	// The layer manager was consulted ONCE, above. A second call here re-ran the layer's mouse-up —
	// a dialog's content forwards it to its child, so a control that returned false was released
	// twice for one click.
	return handled
}

// dispatchKeyDown is the ONE key-down path. The window's own handler and the panel's keymap callback both
// come through here, which is what keeps them from drifting apart — they had: one honoured the repeat flag
// and the other discarded it.
func (w *Window) dispatchKeyDown(keyCode platform.KeyCode, mod platform.Modifiers, repeat bool) bool {
	// A MODIFIER NEVER REPEATS. Holding Shift must not deliver Shift, Shift, Shift to a widget that
	// increments on a key press, and the OS will happily repeat it.
	if repeat && isModifierKey(keyCode) {
		return true
	}
	// A widget that wants the repeats gets them through its own interface, so the existing OnKeyDown
	// contract is untouched: changing that signature would break every widget in the tree, and the lesson
	// in AGENTS.md is that a listener whose signature drifts is a widget that compiles and is dead.
	if repeat && w.focusedChild != nil {
		if kr, ok := w.focusedChild.(interface {
			OnKeyRepeat(platform.KeyCode, platform.Modifiers) bool
		}); ok {
			if kr.OnKeyRepeat(keyCode, mod) {
				w.MarkForRedraw()
				return true
			}
		}
		// A widget with no interest in repeats is not asked twice: falling through to OnKeyDown would
		// turn every held key into a stream of fresh presses, which is the bug this all fixes. The
		// widgets that DO want repeats (the editors, the lists, the chart) implement OnKeyRepeat.
		return true
	}
	return w.handleKeyDown(keyCode, mod)
}

// KeyDown reports whether a key is currently held. It is the answer to "is the user holding shift RIGHT
// NOW", which an event's modifier bits cannot give: they describe the event that arrived, not the state
// the keyboard is in.
func (w *Window) KeyDown(k platform.KeyCode) bool { return w.keysDown[k] }

// isModifierKey reports whether a keycode is one of the eight modifier keys. A key-down for any of them
// is a state change, not an action, so it repeats never.
func isModifierKey(k platform.KeyCode) bool {
	switch k {
	case platform.KeyLeftShift, platform.KeyRightShift,
		platform.KeyLeftCtrl, platform.KeyRightCtrl,
		platform.KeyLeftAlt, platform.KeyRightAlt,
		platform.KeyLeftMeta, platform.KeyRightMeta:
		return true
	}
	return false
}

func (w *Window) handleKeyDown(keyCode platform.KeyCode, mod platform.Modifiers) bool {
	SetKeyboardFocusVisible(true)
	// ESCAPE IS THE WINDOW'S, BEFORE ANYTHING ELSE SEES IT. A UI framework has one universal "back" key:
	// it cancels a drag in progress, dismisses a context menu, dismisses the topmost DIALOG, closes any
	// other popup, and only then reaches a widget — and several widgets also handle Escape themselves (a
	// combo box, a menu bar), which is why this has to be FIRST rather than another case at the end.
	//
	// The dialog and the menu are each dismissed as a UNIT, bookkeeping included. This used to fall
	// through to LayerManager.CloseTopLayer, which removes ONE layer: a modal is two (the content at 9000
	// and the backdrop at 8999), so Escape left a dimmed, click-blocking backdrop with no dialog in it,
	// and Window.activeModals still listed a popup that was no longer there.
	if keyCode == platform.KeyEscape {
		if w.Drag != nil && w.Drag.Active {
			w.Drag.Cancel()
			w.MarkForRedraw()
			return true
		}
		// A context menu is a UNIT too: a menu plus its click-catching backdrop. Closing the top
		// layer alone left the backdrop over the window.
		if w.ctxMenuContent != nil {
			w.DismissPopupContextMenu()
			return true
		}
		if w.ctxMenuID != "" {
			w.DismissContextMenu(w.ctxMenuID)
			return true
		}
		if n := len(w.activeModals); n > 0 {
			w.DismissTopModal()
			return true
		}
		if w.LayerManager != nil && w.LayerManager.CloseTopLayer() {
			w.MarkForRedraw()
			return true
		}
	}

	// Tab / Shift+Tab — cycle through focusable widgets IN THE CURRENT SCOPE: a dialog keeps Tab inside
	// itself, and the window's own tree is the scope only when no dialog is open. Focus in a dialog lived
	// in a layer, and the walk started at the window's children, so Tab cycled the widgets BEHIND an open
	// modal while the modal stayed on top.
	if keyCode == platform.KeyTab {
		w.cycleFocus(w.focusScope(), mod.ShiftDown())
		return true
	}

	// A focus target that has LEFT THE TREE (a dismissed dialog, a rebuilt panel, a removed row) cannot
	// act; keeping it is how keys go nowhere at all.
	w.validateFocus()

	// The focused widget gets every key first — text widgets handle
	// Enter/Space themselves (newline, submit) and must not be hijacked
	// by the click-activation fallback below.
	if w.focusedChild != nil {
		if dispatchKeyTo(w.focusedChild, keyCode, mod) {
			return true
		}

		// Enter / Space — activate focused ClickHandler (buttons, etc.).
		// Deliberately no OnMouseDown fallback: synthesizing a press at (0,0)
		// corrupts text-cursor positions.
		if keyCode == platform.KeyReturn || keyCode == platform.KeyNumPadEnter || keyCode == platform.KeySpace {
			if ch, ok := w.focusedChild.(ClickHandler); ok {
				ch.OnClick(0, 0)
				return true
			}
		}

		// Then UP THE ANCESTORS. A widget's container is part of the same interaction: a tab panel owns
		// the page its content sits on, a panel owns its controls, a dialog owns its content. The walk
		// stops at the window, which has no key behaviour of its own. Without it a key could only ever
		// reach the focused widget and the window's direct children, so a nested widget's handler was
		// unreachable unless the app focused it by hand.
		for p := parentOf(w.focusedChild); p != nil && p != Widget(w); p = parentOf(p) {
			if dispatchKeyTo(p, keyCode, mod) {
				return true
			}
		}
		return false
	}

	// NOTHING FOCUSED — only possible before the first click, and the window still has to respond: offer
	// the key to the topmost layer (a dialog a host opened without taking focus), then to the window's
	// panels. Once something has focus this never runs, so an unfocused control cannot swallow a key
	// meant for the focused one.
	if w.LayerManager != nil && w.LayerManager.HandleKeyDown(keyCode, mod) {
		return true
	}
	for _, child := range w.children {
		if dispatchKeyTo(child, keyCode, mod) {
			return true
		}
	}
	return false
}

// dispatchKeyTo offers one key to one widget and reports whether it handled it.
func dispatchKeyTo(w Widget, keyCode platform.KeyCode, mod platform.Modifiers) bool {
	if kh, ok := w.(interface {
		OnKeyDown(platform.KeyCode, platform.Modifiers) bool
	}); ok {
		return kh.OnKeyDown(keyCode, mod)
	}
	return false
}

// parentOf is the parent link, or nil at a root.
func parentOf(w Widget) Widget {
	if p, ok := w.(interface{ Parent() Widget }); ok {
		return p.Parent()
	}
	return nil
}

// focusScope is where Tab cycles: the topmost dialog's content when one is open, otherwise the window.
func (w *Window) focusScope() Widget {
	if n := len(w.activeModals); n > 0 {
		if top := w.activeModals[n-1]; top != nil && top.ContentWidget != nil {
			return top.ContentWidget
		}
	}
	return w
}

// cycleFocus moves focus one step through the scope's focusable widgets, wrapping at both ends. A
// widget that is not in the scope (focus behind a dialog, or nothing focused at all) enters the cycle
// at its first — or last, going backwards — entry.
func (w *Window) cycleFocus(scope Widget, backwards bool) {
	list := FocusableWidgets(scope)
	if len(list) == 0 {
		return
	}
	if os.Getenv("MEUI_LAYOUT_DEBUG") != "" {
		names := make([]string, 0, len(list))
		for _, fw := range list {
			names = append(names, fmt.Sprintf("%T(%p)", fw, fw))
		}
		fmt.Printf("[tabFocus] scope=%T focusable=%d %v\n", scope, len(list), names)
	}
	idx := -1
	for i, fw := range list {
		if fw == w.focusedChild {
			idx = i
			break
		}
	}
	n := len(list)
	switch {
	case idx < 0 && backwards:
		idx = n - 1
	case idx < 0:
		idx = 0
	case backwards:
		idx = (idx - 1 + n) % n
	default:
		idx = (idx + 1) % n
	}
	w.setFocus(list[idx])
}

// validateFocus drops a focus target that has left the tree — a dialog that was dismissed, a panel that
// was rebuilt, a page that was switched away. Attachment is the test that catches all of them without
// guessing at widget kinds: a widget still in the tree keeps focus even if it declares itself
// unfocusable (a pane focused by a click), and one that is no longer reachable cannot act at all.
func (w *Window) validateFocus() {
	f := w.focusedChild
	if f == nil {
		return
	}
	for cur := Widget(f); cur != nil; cur = parentOf(cur) {
		if cur == Widget(w) {
			return
		}
	}
	w.setFocus(nil)
}

// FocusableWidgets returns the widgets in root's subtree that can take keyboard focus, in TabIndex
// order (tree order among equal indices).
//
// It is the ONE focus traversal: the window's Tab uses it, a dialog's Tab uses it with the dialog's
// content as the root, and a container's own Children() decides what is reachable — so a TabPanel
// offers only its active page and a layer's content (which is not in the window tree) is reachable
// at all.
// FocusOrder returns this window's focus traversal order: the same
// list Tab/Shift-Tab walks (see FocusableWidgets), exposed for hosts
// and tests that need to present or verify the order (e.g. screen-
// reader labels in traversal order). Deterministic: TabIndex
// ascending, tree order breaking ties, hidden subtrees excluded.
func (w *Window) FocusOrder() []Widget {
	if w == nil {
		return nil
	}
	return FocusableWidgets(w.focusScope())
}

func FocusableWidgets(root Widget) []Widget {
	var out []Widget
	collectFocusable(root, &out)
	sort.SliceStable(out, func(i, j int) bool {
		return tabIndexOf(out[i]) < tabIndexOf(out[j])
	})
	return out
}

func collectFocusable(root Widget, out *[]Widget) {
	if root == nil {
		return
	}
	if v, ok := root.(interface{ Visible() bool }); ok && !v.Visible() {
		return // hidden subtrees never take focus (Tab must not land invisibly)
	}
	if ts, ok := root.(TabIndexSetter); ok && ts.Focusable() {
		*out = append(*out, root)
	}
	if c, ok := root.(interface{ Children() []Widget }); ok {
		for _, child := range c.Children() {
			collectFocusable(child, out)
		}
	}
}

func tabIndexOf(w Widget) int {
	if ts, ok := w.(TabIndexSetter); ok {
		return ts.TabIndex()
	}
	return 0
}

// NearestFocusable returns w when it can take focus, otherwise the nearest ancestor that can. A click
// hits the DEEPEST widget — a label, a cell, an icon inside the control the user meant — and focusing
// that instead of the control is why a table row or a framed field was never focused by clicking it.
//
// One exception matters on mobile: a focusable CONTAINER ancestor (a TabPanel, a
// ScrollPane-wrapping panel) must not shadow a text-input descendant. The walk
// therefore prefers the deepest WantsTextInput widget at or below w over any
// focusable ancestor; without it, tapping a field inside a TabPanel focused the
// panel, TextInputArea stayed inactive, and the soft keyboard never appeared.
func NearestFocusable(w Widget) Widget {
	if ti, ok := w.(interface{ WantsTextInput() bool }); ok && ti.WantsTextInput() {
		return w
	}
	for cur := w; cur != nil; cur = parentOf(cur) {
		if ts, ok := cur.(TabIndexSetter); ok && ts.Focusable() {
			return cur
		}
	}
	return w
}

// deepestTextInputAt descends from hit at window point (x,y) through
// wrapper widgets whose PanelAt returns themselves (PullToRefresh) or
// whose content is reached only via Content()/Children(), looking for
// a WantsTextInput widget under the tap. Returns nil when none is
// found. Bounded by tree depth; each level converts the point once.
func deepestTextInputAt(hit Widget, x, y float32) Widget {
	cur := hit
	px, py := x, y
	for depth := 0; depth < 32 && cur != nil; depth++ {
		if ti, ok := cur.(interface{ WantsTextInput() bool }); ok && ti.WantsTextInput() {
			return cur
		}
		// Convert window point to cur-local.
		lx, ly := px, py
		if pfr, ok := cur.(interface {
			PointFromRoot(float32, float32) graphics.Point
		}); ok {
			pt := pfr.PointFromRoot(px, py)
			lx, ly = pt.X, pt.Y
		}
		var next Widget
		if pa, ok := cur.(interface{ PanelAt(float32, float32) Widget }); ok {
			if deep := pa.PanelAt(lx, ly); deep != nil && deep != cur {
				next = deep
			}
		}
		if next == nil {
			// Wrapper hides its content from PanelAt: follow the
			// single-content link (Content() preferred, then the
			// sole child) and re-hit inside it at the same point.
			var content Widget
			if ci, ok := cur.(interface{ Content() Widget }); ok {
				content = ci.Content()
			}
			if content == nil {
				if ch, ok := cur.(interface{ Children() []Widget }); ok {
					kids := ch.Children()
					if len(kids) == 1 {
						content = kids[0]
					}
				}
			}
			if content == nil || content == cur {
				return nil
			}
			next = content
			// Recompute the point in the content's space next round via
			// its own PointFromRoot; px,py stay window-space throughout.
			_ = lx
			_ = ly
		}
		cur = next
	}
	return nil
}

// ContainsWidget reports whether target is root or sits in root's subtree, using the same Children()
// the focus traversal uses.
func ContainsWidget(root, target Widget) bool {
	if root == nil || target == nil {
		return false
	}
	if root == target {
		return true
	}
	if c, ok := root.(interface{ Children() []Widget }); ok {
		for _, child := range c.Children() {
			if ContainsWidget(child, target) {
				return true
			}
		}
	}
	return false
}

// setFocus is the ONE way keyboard focus moves: the old widget is blurred BEFORE the new one is
// focused, so a control can never be left believing it still has focus (and painting the focus ring,
// and accepting the keyboard's characters).
func (w *Window) setFocus(child Widget) {
	old := w.focusedChild
	if old == child {
		return
	}
	w.focusedChild = child
	if old != nil {
		// A preedit belongs to the widget that was composing; leaving it behind would leave
		// uncommitted text in a field the user is no longer typing into.
		if ch, ok := old.(interface {
			OnComposition(text string, start, length int) bool
		}); ok {
			ch.OnComposition("", 0, 0)
		}
		if fh, ok := old.(FocusHandler); ok {
			fh.OnBlur()
		}
	}
	if child != nil {
		if fh, ok := child.(FocusHandler); ok {
			fh.OnFocus()
		}
	}
	w.MarkForRedraw()
}

func (w *Window) handleMouseMove(x, y float32) {
	LogEventf("Window", "MouseMove at (%.0f,%.0f)", x, y)
	if w.LayerManager != nil && w.LayerManager.HandleMouseMove(x, y) {
		w.MarkForRedraw()
		return
	}
	child := w.hitTest(x, y)

	// Tooltip management
	if child != w.hoveredChild {
		w.cancelTooltip()
		if child != nil {
			if tt, ok := child.(interface{ TooltipText() string }); ok {
				if text := tt.TooltipText(); text != "" {
					w.tooltipWidget = child
					w.tooltipText = text
					delay := 500 * time.Millisecond
					if td, ok := child.(interface{ TooltipDelay() time.Duration }); ok {
						delay = td.TooltipDelay()
					}
					w.tooltipTimer = time.AfterFunc(delay, func() {
						w.showTooltip(x, y, w.tooltipText)
					})
				}
			}
		}
	} else if w.tooltipLayer != nil {
		w.updateTooltipPosition(x, y)
	}

	if child != w.hoveredChild {
		if w.hoveredChild != nil {
			if hh, ok := w.hoveredChild.(HoverHandler); ok {
				hh.SetHoveredState(false)
			}
		}
		w.hoveredChild = child
		if child != nil {
			if hh, ok := child.(HoverHandler); ok {
				hh.SetHoveredState(true)
			}
		}
		w.MarkForRedraw()
	}
	target := child
	if w.capture != nil {
		if t, ok := w.capture.(Widget); ok {
			target = t
		} else {
			w.capture = nil
		}
	}
	if target != nil {
		if el, ok := target.(EventListener); ok {
			localX, localY := x, y
			if pfr, ok := target.(interface {
				PointFromRoot(float32, float32) graphics.Point
			}); ok {
				pt := pfr.PointFromRoot(x, y)
				localX, localY = pt.X, pt.Y
			}
			el.OnMouseMove(localX, localY)
		}
	}

	// HoverTarget walk: the deepest hit and then its parents, each in its own
	// coordinates. A widget holding a pointer position that is only part of
	// its area (a SplitView handle) needs the whole chain, because the hit is
	// normally a child of the panels and OnMouseMove alone would never tell it
	// the pointer left — which left the divider stuck in its hover ink. Same
	// widget-local contract as the cursor walk below.
	chain := make([]Widget, 0, 6)
	for h := child; h != nil; {
		if _, ok := h.(HoverTarget); ok {
			chain = append(chain, h)
		}
		p, ok := h.(interface{ Parent() Widget })
		if !ok || p == nil {
			break
		}
		if parent := p.Parent(); parent != h {
			h = parent
		} else {
			break // a widget parented to itself would loop forever
		}
	}
	// A target from the previous chain that the pointer has left is told so. The
	// walk cannot reach it: it is a sibling of the new hit, not an ancestor.
	for _, old := range w.hoverChain {
		if containsWidget(chain, old) {
			continue
		}
		if hh, ok := old.(HoverHandler); ok {
			hh.SetHoveredState(false)
		}
	}
	w.hoverChain = chain
	for _, h := range chain {
		ht := h.(HoverTarget)
		localX, localY := x, y
		if pfr, ok := h.(interface {
			PointFromRoot(float32, float32) graphics.Point
		}); ok {
			pt := pfr.PointFromRoot(x, y)
			localX, localY = pt.X, pt.Y
		}
		ht.HoverAt(localX, localY)
	}
}

// containsWidget reports whether w is in list (identity, not equality).
func containsWidget(list []Widget, w Widget) bool {
	for _, e := range list {
		if e == w {
			return true
		}
	}
	return false
}

// Children returns the window's content tree. It is the accessor that makes the window
// usable wherever a Container is — a tree walk, an audit, a debug dump — which it was
// not before: the window had AddChild and PanelAt but no way to enumerate what it held,
// so anything that walked a tree had to start somewhere else or give up.
func (w *Window) Children() []Widget { return w.children }

// childrenNeedLayout reports whether any direct child is waiting for a layout pass. It is
// a WINDOW-level question, asked once per paint: a deep descendant is reached through the
// walk ValidateLayout does, and a direct child is what says "there is work".
func (w *Window) childrenNeedLayout() bool {
	for _, c := range w.children {
		if n, ok := c.(interface{ NeedsLayout() bool }); ok && n.NeedsLayout() {
			return true
		}
	}
	return false
}

func (w *Window) hitTest(x, y float32) Widget {
	return w.PanelAt(x, y)
}

// PanelAt returns the deepest child widget containing the point (in local coordinates).
func (w *Window) PanelAt(x, y float32) Widget {
	for i := len(w.children) - 1; i >= 0; i-- {
		child := w.children[i]
		if v, ok := child.(interface{ Visible() bool }); ok {
			if !v.Visible() {
				continue
			}
		}
		localX, localY, inChild := ChildLocalAmongFor(child, x, y, w.children, w.TouchProfile())
		if inChild {
			scale := float32(1.0)
			if s, ok := child.(interface{ Scale() float32 }); ok {
				scale = s.Scale()
			}
			localX /= scale
			localY /= scale
			if container, ok := child.(Container); ok {
				if vc, ok := container.(interface{ NeedsLayout() bool }); ok {
					if vc.NeedsLayout() {
						container.ValidateLayout()
					}
				}
				if deeper := container.PanelAt(localX, localY); deeper != nil {
					return deeper
				}
			}
			return child
		}
	}
	return w
}

// ValidateLayout applies the layout if needed.
func (w *Window) ValidateLayout() {
	// FIX: Set ALL children's frame to Window's bounds BEFORE any layout calculation
	// This ensures children know their parent's size
	winFrame := w.FrameRect()
	for _, child := range w.children {
		if child == nil {
			continue
		}
		if sfr, ok := child.(interface{ SetFrameRect(graphics.Rect) }); ok {
			sfr.SetFrameRect(winFrame)
		}
	}

	if w.needsLayout && w.layout != nil && len(w.children) > 0 {
		padding := w.padding
		frame := w.FrameRect()
		innerRect := graphics.NewRect(
			frame.X+padding,
			frame.Y+padding,
			frame.Width-padding*2,
			frame.Height-padding*2,
		)
		if l, ok := w.layout.(interface {
			Layout(interface{}, graphics.Rect)
		}); ok {
			l.Layout(w, innerRect)
		}
		w.needsLayout = false
	}

	// Always recurse to children to validate their layouts (TabPanel, etc.)
	for _, child := range w.children {
		if vc, ok := child.(interface{ ValidateLayout() }); ok {
			vc.ValidateLayout()
		}
	}
}

func (w *Window) AsPanel() *Panel {
	return w.panelToExpose
}

// Dispose cleans up all resources held by the Window.
func (w *Window) Dispose() {
	// Clear event handlers
	w.onMouseDown = nil
	w.onMouseUp = nil
	w.onMouseMove = nil
	w.onKeyDown = nil
	w.onFocus = nil
	w.onBlur = nil

	// Clear widget references
	w.mouseDownWidget = nil
	w.hoveredChild = nil
	w.focusedChild = nil
	w.capture = nil

	// Dispose children
	w.ClearChildren()

	// Release the platform resources

	w.panelToExpose = nil

	// Dispose layer manager
	if w.LayerManager != nil {
		w.LayerManager.Dispose()
		w.LayerManager = nil
	}
}

func (w *Window) Layout() interface{} {
	return w.layout
}

func (w *Window) SetLayout(layout interface{}) {
	w.layout = layout
	w.needsLayout = true
}

// RemoveChild removes a child widget from the Window.
// Modifiers reports the modifiers of the LAST INPUT EVENT — which is what an event handler wants.
//
// It was changed at one point to compute from the keys that are down, on the theory that "is shift held"
// wants the current state. That broke the node graph's shift+wheel and ctrl+wheel, which are exactly the
// handlers that read this: a wheel event carries no modifiers, so the pump queries the OS and puts them
// on the event, and the widget reads them back here. Two different questions, one method:
//
//   - "what did THIS event carry" — Modifiers(), which is this
//   - "what is held right now"     — HeldModifiers(), which answers it from the keys
//
// Collapsing them broke a real caller for the sake of a case no caller had, which is the trade this
// project keeps learning: extending the contract is cheaper than redefining it.
func (w *Window) Modifiers() platform.Modifiers {
	return w.lastModifiers
}

// HeldModifiers reports what is held RIGHT NOW, computed from the keys themselves rather than from the
// last event's modifier field.
//
// It is the answer for a paint or a timer asking "is shift down" between two events, which
// `Modifiers()` cannot give: that describes the last event that arrived, and moving the mouse is an event
// carrying no modifiers — so a shift-held UI asked mid-drag would say no.
func (w *Window) HeldModifiers() platform.Modifiers {
	if len(w.keysDown) == 0 {
		return 0
	}
	var m platform.Modifiers
	for k, down := range w.keysDown {
		if !down {
			continue
		}
		switch k {
		case platform.KeyLeftShift, platform.KeyRightShift:
			m |= platform.ModShift
		case platform.KeyLeftCtrl, platform.KeyRightCtrl:
			m |= platform.ModCtrl
		case platform.KeyLeftAlt, platform.KeyRightAlt:
			m |= platform.ModAlt
		case platform.KeyLeftMeta, platform.KeyRightMeta:
			m |= platform.ModMeta
		}
	}
	return m
}

func (w *Window) ClickCount() int {
	return w.lastClickCount
}

func (w *Window) FocusedChild() Widget {
	return w.focusedChild
}

// SetFocusedChild moves keyboard focus to child (nil clears it). It is the only public way in, and it
// goes through the same blur-then-focus path as a click: assigning the field directly left the previous
// widget saying it was still focused, which is how two controls ended up both looking — and acting —
// focused.
func (w *Window) SetFocusedChild(child Widget) {
	w.setFocus(child)
}

func (w *Window) RemoveChild(child Widget) bool {
	for i, c := range w.children {
		if c == child {
			if w.focusedChild != nil && ContainsWidget(child, w.focusedChild) {
				w.setFocus(nil)
			}
			if child != nil {
				if d, ok := child.(interface{ Dispose() }); ok {
					d.Dispose()
				}
				child.SetParent(nil)
			}
			w.children = append(w.children[:i], w.children[i+1:]...)
			w.needsLayout = true
			w.MarkForRedraw()
			return true
		}
	}
	return false
}

// Additional methods needed by other code
func (w *Window) SetOnKeyDown(handler func(keyCode platform.KeyCode, modifiers platform.Modifiers)) *Window {
	w.onKeyDown = handler
	return w
}

// SetOnAction installs the app's handler for a semantic action resolved by the global keymap
// (platform.Event.Actions — window.close, app.exit-fullscreen, or an app-specific binding). It runs
// only when the widgets declined the key, so a shortcut never steals a key a text field needed; it is
// how an app binds a command without the toolkit learning every app's vocabulary.
func (w *Window) SetOnAction(handler func(action string) bool) *Window {
	w.onAction = handler
	return w
}

func (w *Window) SetOnMouseDown(handler func(x, y float32, button int)) *Window {
	w.onMouseDown = handler
	return w
}

func (w *Window) SetOnMouseUp(handler func(x, y float32, button int)) *Window {
	w.onMouseUp = handler
	return w
}

func (w *Window) SetOnMouseMove(handler func(x, y float32)) *Window {
	w.onMouseMove = handler
	return w
}

func (w *Window) SetBackground(ink graphics.Ink) *Window {
	w.background = ink
	return w
}

// BackgroundColor returns the window's explicit background ink as a
// solid color, or false when none was set (theme default applies).
// Hosts use it to seed their framebuffer clear colour so the area
// outside the painted scene matches the scene instead of a hardcoded
// platform default.
func (w *Window) BackgroundColor() (graphics.Color, bool) {
	if c, ok := w.background.(graphics.Color); ok {
		return c, true
	}
	return 0, false
}

func (w *Window) SetOpacity(opacity float32) *Window {
	w.opacity = opacity
	return w
}

func (w *Window) SetPadding(padding float32) *Window {
	w.padding = padding
	return w
}

// SetViewportFit makes this window a fixed-design viewport. The scene keeps
// its authored coordinates and is uniformly scaled and centred in the real
// surface. Use it for a custom, absolutely-positioned QML screen; responsive
// shells do not need it.
func (w *Window) SetViewportFit(designW, designH float32) {
	if designW <= 0 || designH <= 0 {
		return
	}
	w.fitW, w.fitH = designW, designH
	w.fitScale = 1
	w.MarkForRedraw()
}

// computeViewportFit recalculates the scale for the actual surface. The
// design is scaled to COVER the surface: a custom scene must never leave a
// letterbox gutter around the app. The clip in paintFitted keeps any overflow
// outside the window rather than letting it overlap the system bars.
//
// The crop is anchored to the TOP/LEFT (fitY/fitX clamp at 0, never
// centred): a phone scene authored top-down (title, app bar) must keep its
// top on screen when the surface is shorter than the design — centring
// cropped the title bar instead. Horizontal centre-crop is preserved for
// the common case where only width overflows.
func (w *Window) computeViewportFit(actual graphics.Rect) {
	if w.fitW <= 0 || w.fitH <= 0 {
		w.fitScale = 1
		return
	}
	if actual.Width <= 0 || actual.Height <= 0 {
		w.fitScale = 1
		return
	}
	scale := actual.Width / w.fitW
	if hs := actual.Height / w.fitH; hs > scale {
		scale = hs
	}
	w.fitActualW, w.fitActualH = actual.Width, actual.Height
	w.fitScale = scale
	w.fitX = (actual.Width - w.fitW*scale) / 2
	if w.fitX < 0 {
		w.fitX = 0
	}
	// Top-anchored crop: never push the design's top off-screen.
	w.fitY = 0
}

// ViewportFit reports the current fitted viewport scale and offset. It is zero
// for a normal, non-fitted window.
func (w *Window) ViewportFit() (scale, x, y float32) {
	if w.fitW <= 0 {
		return 0, 0, 0
	}
	return w.fitScale, w.fitX, w.fitY
}

// ActualSize returns the real surface size. For a fitted viewport this is the
// platform surface, not the design size.
func (w *Window) ActualSize() (float32, float32) {
	if w.fitW > 0 && w.fitActualW > 0 && w.fitActualH > 0 {
		return w.fitActualW, w.fitActualH
	}
	f := w.FrameRect()
	return f.Width, f.Height
}

// ContentToWindow maps a design-coordinate rect to actual window coordinates.
// Native overlays (the Android video surface) use this to line up with a QML
// placeholder inside a fitted scene.
func (w *Window) ContentToWindow(r graphics.Rect) graphics.Rect {
	if w.fitW <= 0 || w.fitScale <= 0 {
		return graphics.NewRect(r.X+w.contentOriginX, r.Y+w.contentOriginY, r.Width, r.Height)
	}
	return graphics.NewRect(r.X*w.fitScale+w.fitX, r.Y*w.fitScale+w.fitY, r.Width*w.fitScale, r.Height*w.fitScale)
}

func (w *Window) contentPoint(x, y float32) (float32, float32) {
	if w.fitW <= 0 || w.fitScale <= 0 || w.fitScale == 1 {
		return x, y
	}
	return (x - w.fitX) / w.fitScale, (y - w.fitY) / w.fitScale
}

// SetFrameRect overrides BaseWidget to trigger layout on resize.
func (w *Window) SetFrameRect(rect graphics.Rect) {
	w.BaseWidget.SetFrameRect(rect)
	w.markAllNeedsLayout(w)
}

func (w *Window) markAllNeedsLayout(widget Widget) {
	if vc, ok := widget.(interface{ SetNeedsLayout() }); ok {
		vc.SetNeedsLayout()
	}
	if container, ok := widget.(interface{ Children() []Widget }); ok {
		for _, child := range container.Children() {
			w.markAllNeedsLayout(child)
		}
	}
}

// SetOnResize installs the app's resize hook. It receives the CONTENT size, once per
// actual change, so a responsive scene can reflow without polling Width().
func (w *Window) SetOnResize(fn func(width, height float32)) {
	w.onResize = fn
}

// SetWindowSize resizes the OS window to the given content dimensions.
// The status bar size grip calls this to resize the window on drag.
func (w *Window) SetWindowSize(width, height float32) {
	if w.panelToExpose != nil {
		if uw := w.panelToExpose.Window(); uw != nil {
			uw.SetContentRect(graphics.NewRect(0, 0, width, height))
		}
	}
	w.BaseWidget.SetFrameRect(graphics.NewRect(w.x, w.y, width, height))
	w.markAllNeedsLayout(w)
	w.MarkForRedraw()
}

func (w *Window) SetBoundProperty(propName string, value interface{}) {
}

// RenderToImage renders the window contents to an offscreen image at the
// given pixel dimensions. Used by render_demo for screenshot capture.
func (w *Window) RenderToImage(wpx, hpx int) (*graphics.Image, error) {
	dev := graphics.NewDevice(float32(wpx), float32(hpx))
	if dev == nil {
		return nil, graphics.ErrNoOffscreen
	}
	img, err := dev.RenderOffscreen(wpx, hpx, func(canvas *graphics.Canvas) {
		rect := graphics.NewRect(0, 0, float32(wpx), float32(hpx))
		// Warm-up pass: a widget whose size depends on the layout width corrects
		// itself during Paint and asks its parents to relayout, too late for the
		// frame already being painted. Render once, clear, then render the frame
		// that is actually captured.
		warmDev := graphics.NewDevice(float32(wpx), float32(hpx))
		if warmDev == nil {
			return
		}
		w.Paint(graphics.NewCanvas(warmDev), rect)
		canvas.Clear(0)
		w.Paint(canvas, rect)
	})
	if err != nil || img == nil {
		return nil, graphics.ErrNoOffscreen
	}
	// GL readback is bottom-up, and this API returns an IMAGE: callers write it
	// out as a PNG or hand it to a display, so flip here.
	return graphics.NewImage(flipVertical(img.Pixels(), int32(wpx), int32(hpx)), int32(wpx), int32(hpx)), nil
}

// flipVertical reverses the rows of a bottom-up pixel buffer, so the result is
// top-down. It copies: the input may be a cached FBO readback.
func flipVertical(pix []uint32, w, h int32) []uint32 {
	if w <= 0 || h <= 0 || len(pix) < int(w*h) {
		return pix
	}
	out := make([]uint32, len(pix))
	for y := int32(0); y < h; y++ {
		src := (h - 1 - y) * w
		copy(out[y*w:(y+1)*w], pix[src:src+w])
	}
	return out
}

// TextInputArea reports whether a widget is editing text, and where it is, in
// WINDOW coordinates.
//
// It is the handover between the two halves of on-screen-keyboard support: the
// toolkit knows what has focus, the backend knows how to tell the OS, and neither
// can answer alone. A backend polls this and calls platform.Window.SetTextInput
// when it changes.
//
// Accepting a rune is not the same as being a text editor: tables, spinners
// and scroll panes also consume characters, and treating those as text inputs
// raised the Android keyboard on a non-text control. The widget must opt in and
// say it is currently editable.
func (w *Window) TextInputArea() (bool, graphics.Rect) {
	child := w.focusedChild
	if child == nil {
		return false, graphics.Rect{}
	}
	ti, ok := child.(interface{ WantsTextInput() bool })
	if !ok || !ti.WantsTextInput() {
		return false, graphics.Rect{}
	}
	fr := child.FrameRect()
	x, y := fr.X, fr.Y
	// FrameRect is parent-relative, so walk to the content root.
	if pfr, ok := child.(interface {
		PointToRoot(float32, float32) graphics.Point
	}); ok {
		pt := pfr.PointToRoot(0, 0)
		x, y = pt.X, pt.Y
	}
	// Content space -> window space: add where the content begins. On mobile
	// there is no title bar, so this is (0,0) and the two spaces coincide.
	area := graphics.NewRect(x+w.contentOriginX, y+w.contentOriginY, fr.Width, fr.Height)
	if w.fitW > 0 && w.fitScale > 0 && w.fitScale != 1 {
		area = graphics.NewRect(area.X*w.fitScale+w.fitX, area.Y*w.fitScale+w.fitY, area.Width*w.fitScale, area.Height*w.fitScale)
	}
	return true, area
}

// TextInputProps reports the keyboard properties the focused text
// widget requests (type/capitalization/autocorrect). The zero value
// (plain text, platform defaults) applies when nothing is editing or
// the focused widget does not declare props. Backends poll it beside
// TextInputArea and forward changes via platform.TextInputPropsSetter.
func (w *Window) TextInputProps() platform.TextInputProps {
	child := w.focusedChild
	if child == nil {
		return platform.TextInputProps{}
	}
	if tp, ok := child.(interface {
		TextInputProps() platform.TextInputProps
	}); ok {
		if ti, ok := child.(interface{ WantsTextInput() bool }); ok && ti.WantsTextInput() {
			return tp.TextInputProps()
		}
	}
	return platform.TextInputProps{}
}

// ── Modal Popup System ───────────────────────────────────────────

type ModalPopup struct {
	BackdropLayer *Layer
	ContentLayer  *Layer
	ContentWidget Widget
	window        *Window
	IsModal       bool

	// prevFocus is what held the keyboard before the dialog opened, so dismissing it puts the user
	// back where they were instead of leaving focus on a widget that is no longer on screen.
	prevFocus Widget
}

type ModalBackdrop struct {
	BaseWidget
	parentWindow   *Window
	dismissOnClick bool
}

func newModalBackdrop(win *Window, dismiss bool) *ModalBackdrop {
	return &ModalBackdrop{
		BaseWidget:     *NewBaseWidget(),
		parentWindow:   win,
		dismissOnClick: dismiss,
	}
}

func (mb *ModalBackdrop) ContainsPoint(x, y float32) bool {
	if !mb.Visible() {
		return false
	}
	return true
}

func (mb *ModalBackdrop) OnMouseDown(x, y float32, button int) bool {
	if mb.dismissOnClick && mb.parentWindow != nil {
		mb.parentWindow.DismissTopModal()
	}
	return true
}

func (mb *ModalBackdrop) OnMouseUp(x, y float32, button int) bool { return true }
func (mb *ModalBackdrop) OnMouseMove(x, y float32)                {}

func (mb *ModalBackdrop) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !mb.Visible() {
		return
	}
	canvas.Save()
	overlay := graphics.NewPaint()
	overlay.SetColor(graphics.Color(0xA0000000))
	canvas.DrawRect(rect, overlay)
	canvas.Restore()
}

func (w *Window) ShowModal(content Widget, pw, ph float32) *ModalPopup {
	mp := w.showPopup(content, pw, ph)
	if mp == nil {
		return nil
	}
	mp.IsModal = true
	w.finalizePopup(mp)
	return mp
}

func (w *Window) ShowNonModal(content Widget, pw, ph float32) *ModalPopup {
	mp := w.showPopup(content, pw, ph)
	if mp == nil {
		return nil
	}
	mp.IsModal = false
	w.finalizePopup(mp)
	return mp
}

func (w *Window) showPopup(content Widget, pw, ph float32) *ModalPopup {
	if w.LayerManager == nil {
		return nil
	}
	winFrame := w.FrameRect()
	cx := (winFrame.Width - pw) / 2
	cy := (winFrame.Height - ph) / 2
	if cx < 0 {
		cx = 0
	}
	if cy < 0 {
		cy = 0
	}
	content.SetFrameRect(graphics.NewRect(cx, cy, pw, ph))
	contentLayer := w.LayerManager.AddLayer(modalContentZ, content)
	contentLayer.SetFrameRect(graphics.NewRect(cx, cy, pw, ph))
	if sw, ok := content.(interface{ SetWindow(win *Window) }); ok {
		sw.SetWindow(w)
	}
	mp := &ModalPopup{
		ContentLayer:  contentLayer,
		ContentWidget: content,
		window:        w,
	}
	return mp
}

func (w *Window) finalizePopup(mp *ModalPopup) {
	if mp == nil || w.LayerManager == nil {
		return
	}
	if mp.IsModal {
		winFrame := w.FrameRect()
		backdrop := newModalBackdrop(w, false)
		backdrop.SetFrameRect(winFrame)
		backdropLayer := w.LayerManager.AddLayer(modalBackdropZ, backdrop)
		backdropLayer.Widget = backdrop
		backdropLayer.SetFrameRect(winFrame)
		mp.BackdropLayer = backdropLayer
	}
	mp.prevFocus = w.focusedChild
	w.activeModals = append(w.activeModals, mp)
	// A dialog TAKES the keyboard. It used to leave focus where it was, so the first characters typed
	// after it opened went into the window behind it — into whatever text field happened to be focused
	// — and a keyboard-only user could not reach it at all.
	if fw := FocusableWidgets(mp.ContentWidget); len(fw) > 0 {
		w.setFocus(fw[0])
	} else if mp.ContentWidget != nil {
		w.setFocus(mp.ContentWidget)
	}
	w.MarkForRedraw()
}

func (w *Window) DismissModal(mp *ModalPopup) {
	if mp == nil || w.LayerManager == nil {
		return
	}
	if mp.BackdropLayer != nil {
		w.LayerManager.RemoveLayer(mp.BackdropLayer)
	}
	if mp.ContentLayer != nil {
		w.LayerManager.RemoveLayer(mp.ContentLayer)
	}
	for i, m := range w.activeModals {
		if m == mp {
			w.activeModals = append(w.activeModals[:i], w.activeModals[i+1:]...)
			break
		}
	}
	// Give the keyboard back: focus inside the dialog is now focus on nothing.
	if w.focusedChild != nil && (w.focusedChild == mp.ContentWidget ||
		ContainsWidget(mp.ContentWidget, w.focusedChild)) {
		w.setFocus(mp.prevFocus)
	}
	mp.prevFocus = nil
	w.MarkForRedraw()
}

func (w *Window) DismissTopModal() {
	if len(w.activeModals) == 0 {
		return
	}
	w.DismissModal(w.activeModals[len(w.activeModals)-1])
}

func (w *Window) dismissNonModalPopups() {
	for i := len(w.activeModals) - 1; i >= 0; i-- {
		mp := w.activeModals[i]
		if !mp.IsModal {
			w.DismissModal(mp)
		}
	}
}

const (
	tooltipZ       = 8000
	modalBackdropZ = 8999
	modalContentZ  = 9000
)

// clampPopupPosition adjusts (x, y) so a popup of size (pw, ph) stays within
// the window (winW, winH). If the popup would overflow an edge, it flips to
// the opposite side of the trigger point (triggerX, triggerY). A small margin
// is preserved on all sides.
func clampPopupPosition(x, y, pw, ph, winW, winH, triggerX, triggerY, margin float32) (float32, float32) {
	// Clamp right edge — flip to left of trigger if overflowing
	if x+pw > winW-margin {
		x = triggerX - pw
		if x < margin {
			x = margin
		}
	}
	// Clamp bottom edge — flip above trigger if overflowing
	if y+ph > winH-margin {
		y = triggerY - ph
		if y < margin {
			y = margin
		}
	}
	// Clamp left/top edges
	if x < margin {
		x = margin
	}
	if y < margin {
		y = margin
	}
	return x, y
}

// ── Tooltip helpers ──────────────────────────────────────────────

func (w *Window) cancelTooltip() {
	if w.tooltipTimer != nil {
		w.tooltipTimer.Stop()
		w.tooltipTimer = nil
	}
	if w.tooltipLayer != nil {
		w.LayerManager.RemoveLayer(w.tooltipLayer)
		w.tooltipLayer = nil
	}
	w.tooltipWidget = nil
	w.tooltipText = ""
}

func (w *Window) showTooltip(x, y float32, text string) {
	if w.LayerManager == nil || text == "" {
		return
	}
	w.cancelTooltip()

	font := theme.DefaultTheme.BaseFont
	if font == nil {
		font = graphics.SystemFont
	}
	textWidth := font.SimpleWidth(text)
	fontHeight := font.LineHeight()
	padding := float32(6)
	tw := textWidth + padding*2
	th := fontHeight + padding*2

	winFrame := w.FrameRect()
	edgeMargin := float32(8)
	startX := x + 12
	startY := y + 12
	startX, startY = clampPopupPosition(startX, startY, tw, th, winFrame.Width, winFrame.Height, x, y, edgeMargin)

	w.tooltipLayer = w.LayerManager.AddLayerWithPaint(tooltipZ, func(canvas *graphics.Canvas, rect graphics.Rect) {
		ascent := font.Baseline()
		tx := startX
		ty := startY
		bgRect := graphics.NewRect(tx, ty, tw, th)
		bgPaint := graphics.NewPaint()
		bgPaint.SetColor(graphics.Color(0xFF333333))
		canvas.DrawRoundedRect(bgRect, 4, 4, bgPaint)
		borderPaint := graphics.NewPaint()
		borderPaint.SetColor(graphics.Color(0xFF555555))
		canvas.DrawRoundedRect(bgRect, 4, 4, borderPaint)
		textPaint := graphics.NewPaint()
		textPaint.SetColor(graphics.Color(0xFFE0E0E0))
		canvas.DrawSimpleString(text, tx+padding, ty+padding+ascent, font, textPaint)
	})
	w.tooltipLayer.X = 0
	w.tooltipLayer.Y = 0
	w.tooltipLayer.Width = 2000
	w.tooltipLayer.Height = 2000
	w.MarkForRedraw()
}

func (w *Window) updateTooltipPosition(x, y float32) {
	if w.tooltipLayer != nil {
		font := theme.DefaultTheme.BaseFont
		if font == nil {
			font = graphics.SystemFont
		}
		padding := float32(6)
		tw := font.SimpleWidth(w.tooltipText) + padding*2
		th := font.LineHeight() + padding*2

		winFrame := w.FrameRect()
		edgeMargin := float32(8)
		startX := x + 12
		startY := y + 12
		startX, startY = clampPopupPosition(startX, startY, tw, th, winFrame.Width, winFrame.Height, x, y, edgeMargin)

		w.tooltipLayer.X = startX
		w.tooltipLayer.Y = startY
		w.MarkForRedraw()
	}
}

// Paint renders the Window and all children
// auditPaintWindow walks the subtree a window is about to paint and reports any
// widget that resolves to a DIFFERENT window. A direct-child check is not enough:
// contamination nested deeper would pass it. Depth-capped so a cycle cannot hang
// the frame.
func auditPaintWindow(w *Window, node Widget, depth int) {
	if os.Getenv("MEUI_PAINT_AUDIT") == "" || node == nil || depth > 14 {
		return
	}
	if cw, ok := node.(interface{ Window() *Window }); ok {
		if got := cw.Window(); got != w {
			log.Printf("[paint] CROSS-WINDOW depth=%d %T Window()=%p painting=%p", depth, node, got, w)
		}
	}
	if c, ok := node.(interface{ Children() []Widget }); ok {
		for _, ch := range c.Children() {
			auditPaintWindow(w, ch, depth+1)
		}
	}
}

// Window returns the window itself.
//
// Without this, the promoted BaseWidget.Window() wins, and for a *Window it walks
// Parent() — which a Window does not have — so it returns nil. Any caller doing
// .Window() on a window then gets nil and can fall back to process-global state,
// which is how a window ends up using another window's values.
func (w *Window) Window() *Window { return w }

func (w *Window) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if w != nil && canvas != nil {
		w.lastDevice = canvas.Device()
	}
	frameStart := time.Now()
	// Frame clock first: animations/flings integrate with the real
	// frame delta before this frame paints, so motion lands on the
	// vsync that presents it (Flutter Ticker / Choreographer order).
	tickerStart := time.Now()
	driveTicker()
	tickerMs := float64(time.Since(tickerStart).Microseconds()) / 1000.0
	auditPaintWindow(w, w, 0)
	// Lay out anything that has been marked, BEFORE painting it.
	//
	// Without this a widget that changes its own size never moves: its ancestors are
	// marked needing layout, but nothing asks them for it until the next HIT TEST, and a
	// repaint triggered by the change paints the OLD frames. A Collapsible's toggle is
	// the case that exposed it — the state flipped and the row did not grow — and the
	// symptom is indistinguishable from the widget not working.
	layoutStart := time.Now()
	if w.NeedsLayout() || w.childrenNeedLayout() {
		w.ValidateLayout()
	}
	layoutMs := float64(time.Since(layoutStart).Microseconds()) / 1000.0
	// Update window frame to match the rect from the platform layer (without triggering redraw)
	w.x = rect.X
	w.y = rect.Y
	w.width = rect.Width
	w.height = rect.Height

	// Draw background (theme-driven — was hardcoded RGB(50,50,50))
	bgPaint := graphics.NewPaint()
	bgPaint.SetColor(theme.DefaultTheme.Background)
	if c, ok := w.background.(graphics.Color); ok {
		bgPaint.SetColor(c)
	}
	canvas.DrawRect(rect, bgPaint)

	paintStart := time.Now()
	if w.fitW > 0 && w.fitH > 0 {
		w.paintFitted(canvas, rect)
	} else {
		w.paintContent(canvas, rect)
	}
	paintMs := float64(time.Since(paintStart).Microseconds()) / 1000.0
	w.frameStats.record(tickerMs, layoutMs, paintMs, float64(time.Since(frameStart).Microseconds())/1000.0)
}

// paintContent paints the design-sized content tree and overlays. It is shared
// by the ordinary path and the fitted viewport path.
func (w *Window) paintContent(canvas *graphics.Canvas, rect graphics.Rect) {
	// Update children's frame rects to fill the window (without triggering redraw)
	for _, child := range w.children {
		if child != nil {
			// Paint-time audit: every child this window paints must resolve back
			// to this window. A child that resolves elsewhere means one window is
			// painting another window's widgets, which is the reported
			// contamination (Accounts showing the Analysis chart's panels).
			if os.Getenv("MEUI_LAYOUT_DEBUG") != "" {
				fmt.Printf("[windowPaintChild] %T (%p)\n", child, child)
			}
			// DEV-3 attribution (inspector only, zero cost when off):
			// time each top-level child's paint.
			paintT0 := time.Time{}
			if os.Getenv("MEUI_INSPECTOR") == "1" {
				paintT0 = time.Now()
			}
			if bw, ok := child.(interface{ SetFrameRectDirect(graphics.Rect) }); ok {
				bw.SetFrameRectDirect(rect)
			} else if bw, ok := child.(*BaseWidget); ok {
				if rect.Width != bw.width || rect.Height != bw.height {
					bw.needsLayout = true
				}
				bw.x = rect.X
				bw.y = rect.Y
				bw.width = rect.Width
				bw.height = rect.Height
			} else {
				child.SetFrameRect(rect)
			}
			child.Paint(canvas, rect)
			if !paintT0.IsZero() {
				ms := float64(time.Since(paintT0).Microseconds()) / 1000.0
				if w.paintTimes == nil {
					w.paintTimes = make(map[Widget]float64)
				}
				prev := w.paintTimes[child]
				if prev == 0 {
					w.paintTimes[child] = ms
				} else {
					w.paintTimes[child] = prev*0.8 + ms*0.2
				}
			}
		}
	}

	// Update modal backdrop frames to match window size
	for _, mp := range w.activeModals {
		if mp.BackdropLayer != nil {
			mp.BackdropLayer.SetFrameRect(rect)
			if mp.BackdropLayer.Widget != nil {
				mp.BackdropLayer.Widget.SetFrameRect(rect)
			}
		}
	}

	// Render LayerManager layers (dropdowns, popups). Skipped when the
	// host paints them externally (after the title bar, so overlays
	// cover the chrome — SetLayerPaintExternal).
	if w.LayerManager != nil && !w.layerPaintExternal {
		w.LayerManager.Paint(canvas)
	}

	w.paintInspectorTree(canvas)

	// Draw global drag overlay on top of everything
	if GlobalOverlay != nil && GlobalOverlay.Image != nil {
		orect := graphics.NewRect(GlobalOverlay.X, GlobalOverlay.Y, GlobalOverlay.W, GlobalOverlay.H)
		canvas.DrawImageInRect(GlobalOverlay.Image, orect, nil, nil)
	}
}

// paintFitted paints a fixed-design QML scene scaled into the real surface.
func (w *Window) paintFitted(canvas *graphics.Canvas, actual graphics.Rect) {
	w.computeViewportFit(actual)
	if w.NeedsLayout() || w.childrenNeedLayout() {
		w.ValidateLayout()
	}
	w.x, w.y = 0, 0
	w.width, w.height = w.fitW, w.fitH
	canvas.Save()
	canvas.ClipRect(actual, pathop.Intersect, false)
	// Paint the window/design background UNDER the scaled scene, before
	// the transform, over the whole surface. Without this the area the
	// cover-fit crops away at an edge shows the clear colour (default
	// navy #1a1a2e) instead of the scene's own background — on a phone
	// whose aspect is taller than the design, the top edge read as a
	// ~128px dark dead bar above the content even though the fit math
	// itself has no gutter there. Colour precedence matches Paint:
	// explicit SetBackground (the QML Window color) wins over theme.
	bgPaint := graphics.NewPaint()
	bgPaint.SetColor(theme.DefaultTheme.Background)
	if c, ok := w.background.(graphics.Color); ok {
		bgPaint.SetColor(c)
	}
	canvas.DrawRect(actual, bgPaint)
	canvas.Translate(w.fitX, w.fitY)
	canvas.Scale(w.fitScale, w.fitScale)
	w.paintContent(canvas, graphics.NewRect(0, 0, w.fitW, w.fitH))
	canvas.Restore()
}

// ShowContextMenuPositioned shows a registered context menu at the given position.

// SetContentOrigin records where the content tree's (0,0) sits in window
// space. It is non-zero when the host reserves a strip for window chrome — the
// custom title bar — and it is the *only* bar knowledge the toolkit needs:
// widgets keep speaking their own tree's coordinates.
func (w *Window) SetContentOrigin(x, y float32) {
	w.contentOriginX, w.contentOriginY = x, y
}

// ContentOrigin returns the content tree's origin in window space.
func (w *Window) ContentOrigin() (float32, float32) {
	return w.contentOriginX, w.contentOriginY
}

// chromeWidget is implemented by widgets hosted outside the content tree (the
// title bar's node): their coordinates start at the window's own origin, so
// they sit *above* the content origin.
type chromeWidget interface{ IsWindowChrome() bool }

// layerOriginFor returns the content-space origin of the tree `from` belongs
// to, so a layer created from a widget-local point lands in the space layers
// are painted in.
//
// A content widget belongs to the content tree, whose origin is the content
// origin itself; a widget hosted by the window's title bar belongs to the
// chrome, which sits a title bar above it. Neither the widget nor its caller
// computes this: the bar is chrome, exactly as a real window decoration is,
// and only the host declares where the content begins.
func (w *Window) layerOriginFor(from Widget) graphics.Point {
	for cur := from; cur != nil; {
		if cw, ok := cur.(chromeWidget); ok && cw.IsWindowChrome() {
			// Chrome space is window space: content y = window y - origin.
			return graphics.NewPoint(-w.contentOriginX, -w.contentOriginY)
		}
		p, ok := cur.(interface{ Parent() Widget })
		if !ok {
			break
		}
		cur = p.Parent()
	}
	return graphics.NewPoint(0, 0)
}

// AddLayerFor places a layer at a point given in `from`'s own local
// coordinates and returns it. Callers never convert spaces themselves: the
// window adds the position within the tree and the tree's origin.
func (w *Window) AddLayerFor(from Widget, x, y float32, paint func(canvas *graphics.Canvas, rect graphics.Rect)) *Layer {
	if w.LayerManager == nil || from == nil {
		return nil
	}
	pt := graphics.NewPoint(x, y)
	if pfr, ok := from.(interface {
		PointToRoot(float32, float32) graphics.Point
	}); ok {
		pt = pfr.PointToRoot(x, y)
	}
	origin := w.layerOriginFor(from)
	layer := w.LayerManager.AddLayerWithPaint(10000, paint, pt.X+origin.X, pt.Y+origin.Y)
	if layer != nil {
		// Paint-only layer: no widget to route input to, but its OPENER has to be told when it
		// closes (a combo box's dropdown, a menu drawn by a callback), so it is kept as the Owner.
		layer.Owner = from
	}
	return layer
}

// SetLayerPaintExternal switches layer painting off inside Window.Paint:
// the host paints them via PaintLayerOverlay AFTER the title bar, so
// dropdowns/popups overlay the chrome instead of being overpainted by it.
func (w *Window) SetLayerPaintExternal() { w.layerPaintExternal = true }

// PaintLayerOverlay paints all layers translated by translateY (the
// content-space offset the layers' coordinates are expressed in).
func (w *Window) PaintLayerOverlay(canvas *graphics.Canvas, translateY float32) {
	if w.LayerManager == nil {
		return
	}
	canvas.Save()
	canvas.Translate(0, translateY)
	w.LayerManager.Paint(canvas)
	canvas.Restore()
}

// The menu is displayed as a non-modal popup layer. The id must have been registered
// via RegisterNamedWidget during QML loading.
func (w *Window) ShowContextMenuPositioned(id string, x, y float32) {
	cm := GetNamedWidget(id)
	if cm == nil {
		return
	}
	// First dismiss any existing instance
	w.DismissContextMenu(id)
	// Make visible and set position
	if sv, ok := cm.(interface{ SetVisible(bool) }); ok {
		sv.SetVisible(true)
	}

	// Compute menu dimensions from its items
	pw := float32(200)
	ph := float32(200)
	if ps, ok := cm.(interface{ PreferredSize() (float32, float32) }); ok {
		w, h := ps.PreferredSize()
		if w > 0 {
			pw = w
		}
		if h > 0 {
			ph = h
		}
	}

	winFrame := w.FrameRect()
	edgeMargin := float32(8)
	x, y = clampPopupPosition(x, y, pw, ph, winFrame.Width, winFrame.Height, x, y, edgeMargin)

	cm.SetFrameRect(graphics.NewRect(x, y, pw, ph))
	if w.LayerManager == nil {
		return
	}
	w.ctxMenuID = id

	// Auto-dismiss when a menu item is selected
	if h, ok := cm.(ContextMenuHoster); ok {
		h.SetOnDismiss(func() {
			w.DismissContextMenu(id)
		})
	}

	// Add a transparent backdrop that dismisses the menu on click
	backdrop := &contextMenuBackdrop{
		parentWindow: w,
		dismissFn: func() {
			w.DismissContextMenu(id)
		},
	}
	backdrop.SetFrameRect(winFrame)
	w.ctxMenuBackdrop = w.LayerManager.AddLayer(modalBackdropZ, backdrop)
	w.ctxMenuBackdrop.SetFrameRect(winFrame)

	// Add the context menu content layer
	contentLayer := w.LayerManager.AddLayer(modalContentZ, cm)
	contentLayer.SetFrameRect(graphics.NewRect(x, y, pw, ph))
	cm.MarkForRedraw()
	w.MarkForRedraw()
}

// contextMenuBackdrop is a transparent overlay that captures clicks to dismiss a context menu.
type contextMenuBackdrop struct {
	BaseWidget
	parentWindow *Window
	dismissFn    func()
}

func (b *contextMenuBackdrop) ContainsPoint(x, y float32) bool {
	return true
}

func (b *contextMenuBackdrop) OnMouseDown(x, y float32, button int) bool {
	if b.dismissFn != nil {
		b.dismissFn()
	}
	// Consume the click: dismissing must not also re-trigger the widget
	// underneath (a menubar title would dismiss-then-reopen on the same
	// click, so the dropdown never closed).
	return true
}

func (b *contextMenuBackdrop) OnMouseUp(x, y float32, button int) bool { return true }

// MenuStripHost marks widgets (menu bars) that must keep receiving
// pointer moves while a popup menu is open: hovering another title
// hover-switches the open menu.
type MenuStripHost interface{ IsMenuStrip() bool }

// menuStripOf returns the menu bar at or above w, if any.
func menuStripOf(w Widget) Widget {
	for ; w != nil; w = w.Parent() {
		if ms, ok := w.(MenuStripHost); ok && ms.IsMenuStrip() {
			return w
		}
	}
	return nil
}

// OnMouseMove forwards moves over a MENU BAR (main or embedded — the
// old hardcoded y<=28 strip only covered the window-level one, so the
// embedded bar in the Menu & Context tab never hover-switched): without
// this the full-window backdrop eats every move while a menu is open.
// Elsewhere the popup owns the pointer — other widgets stay inert.
func (b *contextMenuBackdrop) OnMouseMove(x, y float32) {
	if b.parentWindow == nil {
		return
	}
	strip := menuStripOf(b.parentWindow.hitTest(x, y))
	if strip == nil {
		return
	}
	localX, localY := x, y
	if pfr, ok := strip.(interface {
		PointFromRoot(float32, float32) graphics.Point
	}); ok {
		pt := pfr.PointFromRoot(x, y)
		localX, localY = pt.X, pt.Y
	}
	if el, ok := strip.(EventListener); ok {
		el.OnMouseMove(localX, localY)
	}
}

func (b *contextMenuBackdrop) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	// Transparent — no drawing needed
}

// ShowPopupContextMenu shows a standalone context menu widget at the given position.
// The menu is displayed as a non-modal popup layer. The widget should be a *ContextMenu
// or any widget that implements PreferredSize() and ContextMenuHoster.
func (w *Window) ShowPopupContextMenu(cm Widget, x, y float32) {
	w.DismissPopupContextMenu()
	if sv, ok := cm.(interface{ SetVisible(bool) }); ok {
		sv.SetVisible(true)
	}

	pw := float32(200)
	ph := float32(200)
	if ps, ok := cm.(interface{ PreferredSize() (float32, float32) }); ok {
		cw, ch := ps.PreferredSize()
		if cw > 0 {
			pw = cw
		}
		if ch > 0 {
			ph = ch
		}
	}

	winFrame := w.FrameRect()
	edgeMargin := float32(8)
	x, y = clampPopupPosition(x, y, pw, ph, winFrame.Width, winFrame.Height, x, y, edgeMargin)

	cm.SetFrameRect(graphics.NewRect(x, y, pw, ph))
	if w.LayerManager == nil {
		return
	}

	backdrop := &contextMenuBackdrop{
		parentWindow: w,
		dismissFn: func() {
			if h, ok := cm.(ContextMenuHoster); ok {
				h.OnExternalDismiss()
			}
			w.DismissPopupContextMenu()
		},
	}
	backdrop.SetFrameRect(winFrame)
	w.ctxMenuBackdrop = w.LayerManager.AddLayer(modalBackdropZ, backdrop)
	w.ctxMenuBackdrop.SetFrameRect(winFrame)

	w.ctxMenuContent = w.LayerManager.AddLayer(modalContentZ, cm)
	w.ctxMenuContent.SetFrameRect(graphics.NewRect(x, y, pw, ph))
	cm.MarkForRedraw()
	w.MarkForRedraw()
}

// DismissPopupContextMenu dismisses the current popup context menu.
func (w *Window) DismissPopupContextMenu() {
	if w.LayerManager == nil {
		return
	}
	if w.ctxMenuBackdrop != nil {
		w.LayerManager.RemoveLayer(w.ctxMenuBackdrop)
		w.ctxMenuBackdrop = nil
	}
	if w.ctxMenuContent != nil {
		w.LayerManager.RemoveLayer(w.ctxMenuContent)
		w.ctxMenuContent = nil
	}
	w.ctxMenuID = ""
	w.MarkForRedraw()
}

// DismissContextMenu dismisses a named context menu popup.
func (w *Window) DismissContextMenu(id string) {
	cm := GetNamedWidget(id)
	if cm == nil {
		return
	}
	if w.LayerManager == nil {
		return
	}
	w.LayerManager.RemoveLayerByWidget(cm)
	if w.ctxMenuBackdrop != nil {
		w.LayerManager.RemoveLayer(w.ctxMenuBackdrop)
		w.ctxMenuBackdrop = nil
	}
	w.ctxMenuID = ""
	if sv, ok := cm.(interface{ SetVisible(bool) }); ok {
		sv.SetVisible(false)
	}
	w.MarkForRedraw()
}

// ── Input sink (platform.Sink) ───────────────────────────────────
//
// The platform layer (SDL on desktop, EGL/NativeActivity on Android later)
// delivers every input event through this single dispatch point. It routes
// to the same handle* machinery the reference-style panel callbacks use, so
// widget behavior is identical whether events arrive live or replayed.

// CursorAt implements meuishim.CursorSource — the hover cursor for the
// widget under (x, y), via the standard hit-test walk.
func (w *Window) CursorAt(x, y float32) *platform.Cursor {
	x, y = w.contentPoint(x, y)
	return w.handleUpdateCursor(x, y)
}

// SetOnBack installs the handler for the OS back gesture. It returns true when the
// app handled it — it popped its own navigation — and false to let the window close,
// which is what happens at the root of the stack. A nil handler always closes.
//
// This is the app's half of Android's back contract. Without it the gesture reaches
// nothing and the system closes the app, which is what happened before the back event
// existed at all.
func (w *Window) SetOnBack(fn func() bool) { w.onBack = fn }

// HandleEvent implements platform.Sink. Returns true when consumed.
func (w *Window) HandleEvent(ev *platform.Event) bool {
	if ev == nil {
		return false
	}
	w.trackPointerProps(*ev)
	switch ev.Type {
	case platform.EventBack:
		// A navigation gesture while a finger is down must not leave a control
		// armed or a scroll captured after the page changes.
		w.cancelTouchCapture()
		// Consumed only if the app handled it; false lets the adapter close the
		// window, which is the platform's behaviour at the root of the stack.
		if w.onBack != nil && w.onBack() {
			w.MarkForRedraw()
			return true
		}
		return false

	case platform.EventMouseDown:
		w.lastModifiers = ev.Mods
		w.lastClickCount = ev.ClickCount
		x, y := w.contentPoint(ev.Pos.X, ev.Pos.Y)
		handled := w.handleMouseDown(x, y, ev.Button)
		if w.TouchProfile() {
			at := ev.When
			if at.IsZero() {
				at = time.Now()
			}
			hit := w.mouseDownWidget
			w.beginArenaPress(ev.PointerID, hit, x, y, at)
			w.trackPointerDown(ev.PointerID, hit, x, y, at)
		}
		return handled

	case platform.EventMouseUp:
		w.lastModifiers = ev.Mods
		x, y := w.contentPoint(ev.Pos.X, ev.Pos.Y)
		at := ev.When
		if at.IsZero() {
			at = time.Now()
		}
		// Capture the press target BEFORE handleMouseUp clears it:
		// trackPointerUp's double-tap arming walks ancestors from
		// the hit, and passing the just-cleared nil meant touch
		// double-taps never armed through the real event path
		// (unit tests called trackPointerUp directly and missed it).
		upHit := w.mouseDownWidget
		handled := w.handleMouseUp(x, y, ev.Button)
		// Arm double-tap hold before the sweep; trackPointerUp decides.
		w.trackPointerUp(ev.PointerID, upHit, x, y, at)
		w.arenaUp(ev.PointerID)
		return handled

	case platform.EventTouchCancel:
		w.cancelTouchCapture()
		w.scaleRec.Reset()
		w.endDoubleTapPending(false)
		w.downPointers = nil
		w.MarkForRedraw()
		return true

	case platform.EventMouseMove:
		w.lastModifiers = ev.Mods
		x, y := w.contentPoint(ev.Pos.X, ev.Pos.Y)
		at := ev.When
		if at.IsZero() {
			at = time.Now()
		}
		if w.pressAt != nil {
			if _, down := w.pressAt[ev.PointerID]; down {
				w.arenaMove(ev.PointerID, x, y, at)
			}
		}
		if w.trackPointerMove(ev.PointerID, x, y) {
			return true
		}
		w.handleMouseMove(x, y)
		return false

	case platform.EventMouseDrag:
		w.lastModifiers = ev.Mods
		x, y := w.contentPoint(ev.Pos.X, ev.Pos.Y)
		at := ev.When
		if at.IsZero() {
			at = time.Now()
		}
		w.arenaMove(ev.PointerID, x, y, at)
		if w.trackPointerMove(ev.PointerID, x, y) {
			return true
		}
		return w.handleMouseDrag(x, y, ev.Button)

	case platform.EventMouseWheel:
		w.lastModifiers = ev.Mods
		x, y := w.contentPoint(ev.Pos.X, ev.Pos.Y)
		return w.handleMouseWheel(x, y, ev.DeltaX, ev.DeltaY)

	case platform.EventKeyDown:
		w.lastModifiers = ev.Mods
		w.keysDown[ev.Key] = true
		handled := w.dispatchKeyDown(ev.Key, ev.Mods, ev.Repeat)
		// Semantic actions come LAST, and never on a repeat: a shortcut is a command, and a key held
		// down must not fire it over and over. The adapter puts the keymap's matches on the event
		// (EVENT ACTIONS), which is how an app binds its own commands without hardcoding keys — and
		// nothing in the toolkit used to read that field at all.
		if !handled && !ev.Repeat && len(ev.Actions) > 0 && w.onAction != nil {
			for _, action := range ev.Actions {
				if w.onAction(action) {
					w.MarkForRedraw()
					handled = true
					break
				}
			}
		}
		return handled

	case platform.EventKeyUp:
		w.lastModifiers = ev.Mods
		delete(w.keysDown, ev.Key)
		// A KEY-UP IS DELIVERED. It used to be dropped with a note saying so, and that is not a small gap:
		// a widget cannot tell "the user let go of the arrow" from "the arrow was never pressed", which is
		// the whole of a key-held interaction, a slider scrub, a spinner, or a canvas pan.
		if w.focusedChild != nil {
			if ku, ok := w.focusedChild.(interface {
				OnKeyUp(platform.KeyCode, platform.Modifiers) bool
			}); ok {
				if ku.OnKeyUp(ev.Key, ev.Mods) {
					w.MarkForRedraw()
					return true
				}
			}
			for p := parentOf(w.focusedChild); p != nil && p != Widget(w); p = parentOf(p) {
				if ku, ok := p.(interface {
					OnKeyUp(platform.KeyCode, platform.Modifiers) bool
				}); ok {
					if ku.OnKeyUp(ev.Key, ev.Mods) {
						w.MarkForRedraw()
						return true
					}
				}
			}
		}
		if w.LayerManager != nil && w.LayerManager.HandleKeyUp(ev.Key, ev.Mods) {
			w.MarkForRedraw()
			return true
		}
		return false

	case platform.EventTextEditing:
		// The IME's in-progress text. It is NOT input yet: the focused widget shows it (underlined)
		// and replaces it as the composition changes; the committed characters arrive as
		// EventRuneTyped. A widget that cannot compose declines, and the top layer gets its chance.
		if w.focusedChild != nil {
			if th, ok := w.focusedChild.(interface {
				OnComposition(text string, start, length int) bool
			}); ok {
				if th.OnComposition(ev.Text, ev.CompStart, ev.CompLength) {
					w.MarkForRedraw()
					return true
				}
			}
		}
		if w.LayerManager != nil && w.LayerManager.HandleTextEditing(ev.Text, ev.CompStart, ev.CompLength) {
			w.MarkForRedraw()
			return true
		}
		return true

	case platform.EventRuneTyped:
		if w.focusedChild != nil {
			if th, ok := w.focusedChild.(interface{ OnCharacter(rune) }); ok {
				th.OnCharacter(ev.Rune)
				w.MarkForRedraw()
				return true
			}
		}
		if w.LayerManager != nil && w.LayerManager.HandleRune(ev.Rune) {
			w.MarkForRedraw()
			return true
		}
		return true

	case platform.EventResize:
		// The draw path re-reads the frame rect and re-lays-out every
		// frame; resizing the widget tree here is enough.
		oldW, oldH := w.width, w.height
		w.SetFrameRect(graphics.NewRect(w.x, w.y, float32(ev.W), float32(ev.H)))
		if w.onResize != nil && (oldW != float32(ev.W) || oldH != float32(ev.H)) {
			w.onResize(float32(ev.W), float32(ev.H))
		}
		// A window whose floor was DERIVED from its size follows a resize; one the app configured
		// explicitly keeps its setting. Either way it is this window's floor, not the process's.
		if w.touchProfileAuto {
			w.setDerivedTouchProfile(platform.FormFactorFor(float32(ev.W), float32(ev.H), w.Scale()) != platform.FormFactorDesktop)
		}
		w.MarkForRedraw()
		return false
	}
	return false
}

// eventDebug logs input-dispatch details when MEUI_EVENT_DEBUG is set.
func eventDebug(format string, args ...any) {
	if envFlag("MEUI_EVENT_DEBUG") != "" {
		log.Printf("[meui-dispatch] "+format, args...)
	}
}

// Device returns the device the window last painted through, or nil if it has
// not painted yet. Offscreen work outside a paint pass uses this.
func (w *Window) Device() graphics.Device {
	if w == nil {
		return nil
	}
	return w.lastDevice
}

// bubblePoint converts a root-space point into w's own coordinates for a bubbled
// press. A widget that does not implement PointFromRoot is not a bubbling target.
func bubblePoint(w Widget, x, y float32) graphics.Point {
	if pfr, ok := w.(interface {
		PointFromRoot(float32, float32) graphics.Point
	}); ok {
		return pfr.PointFromRoot(x, y)
	}
	return graphics.Point{X: x, Y: y}
}

// DispatchMouseDown routes a synthetic press through the same path as a
// backend pointer event. It is intended for UI automation and tests; the
// backend remains the normal source of input.
func (w *Window) DispatchMouseDown(x, y float32, button int) bool {
	return w.handleMouseDown(x, y, button)
}

// DispatchTouchCancel routes a synthetic touch cancellation through the same
// path as a platform cancel. It is for automation and tests.
func (w *Window) DispatchTouchCancel() bool {
	ev := &platform.Event{Type: platform.EventTouchCancel}
	return w.HandleEvent(ev)
}

// DispatchMouseUp routes a synthetic release.
func (w *Window) DispatchMouseUp(x, y float32, button int) bool {
	return w.handleMouseUp(x, y, button)
}

// DispatchMouseMove routes a synthetic pointer move.
func (w *Window) DispatchMouseMove(x, y float32) {
	w.handleMouseMove(x, y)
}

// DispatchKeyDown routes a synthetic key press.
func (w *Window) DispatchKeyDown(key platform.KeyCode, mod platform.Modifiers) bool {
	return w.handleKeyDown(key, mod)
}

// DispatchRune routes a synthetic text rune.
func (w *Window) DispatchRune(r rune) bool {
	if w.focusedChild != nil {
		if th, ok := w.focusedChild.(interface{ OnCharacter(rune) }); ok {
			th.OnCharacter(r)
			w.panelToExpose.MarkForRedraw()
			return true
		}
	}
	return false
}

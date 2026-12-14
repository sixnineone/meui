package widgets

import (
	"math"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/graphics/enums/paintstyle"
	"github.com/sixnineone/meui/graphics/enums/pathop"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

func scrollPhysicsFromName(name string) (meui.ScrollPhysics, bool) {
	switch name {
	case "bouncing", "BouncingScrollPhysics", "elastic":
		return meui.BouncingScrollPhysics(), true
	case "clamping", "ClampingScrollPhysics":
		return meui.ClampingScrollPhysics(), true
	case "never", "NeverScrollablePhysics":
		return meui.NeverScrollablePhysics(), true
	}
	return nil, false
}

// ScrollPane clips a single content widget and overlays scrollbars when
// the content exceeds the viewport. Scrollbar geometry, wheel, drag
// tracking and clamping are delegated to ScrollbarHost.
type ScrollPane struct {
	meui.BaseContainer
	*theme.ScrollPaneTheme
	Content       meui.Widget
	ContentWidth  float32
	ContentHeight float32
	// VScroll/HScroll alias the host's bars (same pointers) so external
	// code can inspect scrollbar state.
	VScroll     *ScrollBar
	HScroll     *ScrollBar
	ShowHScroll bool
	ShowVScroll bool
	// frameless paints no plate and no edge: the pane is a viewport onto its content,
	// which is what a web page inside a shell wants (the page owns its background).
	frameless bool
	// Press arbitration. A touch press is forwarded to the content so it can
	// show pressed state, but the pane keeps the stream. Moving beyond slop
	// cancels the content press and turns the gesture into a scroll; releasing
	// below slop replays the release as a tap.
	pressActive   bool
	panning       bool
	dragForward   bool
	dragClaimed   bool
	panAxis       int
	pressX        float32
	pressY        float32
	pressContentX float32
	pressContentY float32
	pressButton   int
	pressTarget   meui.Widget
	dragLastX     float32
	dragLastY     float32
	// Inertial scrolling after a pan. A tick only mutates offsets after
	// checking the generation, so a new press cancels an old fling.
	flingActive bool
	flingGen    int
	flingVel    float32
	flingAxis   int
	flingTravel float32
	flingLimit  float32
	lastPanAt   time.Time
	velSmoothed float32
	// Unified gesture state (arena overhaul): shared pan recognizer +
	// frame-clock fling. The legacy fields above stay for the drag-
	// forward path; velocity now comes from the recognizer's tracker.
	pan     meui.PanRecognizer
	fling   meui.Fling
	tickOff func()
	// stickyY remembers each sticky descendant's position in the CONTENT's flow, so a
	// pass can tell "at its natural place" from "pinned". The pane owns it rather than
	// the widget: the widget's frame is what moves, so it cannot also be the record.
	stickyY map[meui.Widget]float32
	// hitTestContent lets the WINDOW's hit test see the content tree. Without it a
	// press anywhere in the viewport goes to the pane, so clickable children inside a
	// scrolling page (message rows, article links) are unreachable — the pane is a
	// viewport, not a control. Off by default: the enterprise panes rely on the pane
	// receiving presses for drag-scrolling, and the web ScrollView opts in.
	hitTestContent bool
	host           *ScrollbarHost
}

func NewScrollPane() *ScrollPane {
	sp := &ScrollPane{
		BaseContainer:   meui.BaseContainer{BaseWidget: *meui.NewBaseWidget()},
		ScrollPaneTheme: theme.DefaultScrollPaneTheme,
		ShowHScroll:     true,
		ShowVScroll:     true,
	}
	sp.stickyY = make(map[meui.Widget]float32)
	sp.host = NewScrollbarHost()
	sp.host.ShowH = true
	sp.host.ShowV = true
	sp.host.SetOnChange(sp.MarkForRedraw)
	sp.VScroll = sp.host.VScroll
	sp.HScroll = sp.host.HScroll
	sp.VScroll.SetParent(sp)
	sp.HScroll.SetParent(sp)
	return sp
}

// SetShowBars syncs the public policy flags with the host.
func (sp *ScrollPane) syncShowPolicies() {
	sp.host.ShowH = sp.ShowHScroll
	sp.host.ShowV = sp.ShowVScroll
}

func (sp *ScrollPane) SetContent(content meui.Widget) *ScrollPane {
	sp.Content = content
	if content != nil {
		content.SetParent(sp)
	}
	sp.SetNeedsLayout()
	sp.MarkForRedraw()
	return sp
}

// SetScrollPhysics sets the edge behaviour for user drags
// (meui.ClampingScrollPhysics / BouncingScrollPhysics). Default clamping.
func (sp *ScrollPane) SetScrollPhysics(p meui.ScrollPhysics) *ScrollPane {
	sp.host.SetPhysics(p)
	sp.MarkForRedraw()
	return sp
}

// SetFrameless draws no background plate and no edge line: the pane is a viewport
// onto its content, which is what a web page inside a shell wants.
func (sp *ScrollPane) SetFrameless(on bool) *ScrollPane {
	sp.frameless = on
	sp.MarkForRedraw()
	return sp
}

func (sp *ScrollPane) SetContentSize(w, h float32) *ScrollPane {
	sp.ContentWidth = w
	sp.ContentHeight = h
	sp.SetNeedsLayout()
	sp.MarkForRedraw()
	return sp
}

func (sp *ScrollPane) ValidateLayout() {
	if !sp.NeedsLayout() {
		return
	}
	frame := sp.FrameRect()
	if frame.Width < 10 || frame.Height < 10 {
		sp.ClearNeedsLayout()
		return
	}

	sp.syncShowPolicies()

	// Effective content size: ContentWidth → content.FrameRect → viewport
	effW := sp.ContentWidth
	if effW == 0 && sp.Content != nil {
		effW = sp.Content.FrameRect().Width
	}
	if effW == 0 {
		effW = frame.Width
	}
	effH := sp.ContentHeight
	if effH == 0 && sp.Content != nil {
		effH = sp.Content.FrameRect().Height
	}
	if effH == 0 {
		effH = frame.Height
	}

	// Bars: extents, visibility, positions, offset clamping — all in the host.
	// Bar geometry is laid out from sizes in the widget's LOCAL space.
	sp.host.SetExtents(effW, effH, frame.Width, frame.Height)
	sp.host.LayoutBars(frame.Width, frame.Height)

	contentW, contentH := sp.host.ContentSize(frame.Width, frame.Height)
	contentRect := graphics.NewRect(0, 0, contentW, contentH)

	if sp.Content != nil {
		contentW := sp.ContentWidth
		contentH := sp.ContentHeight
		if contentW == 0 {
			contentW = sp.Content.FrameRect().Width
		}
		if contentW == 0 {
			contentW = contentRect.Width
		}
		if contentH == 0 {
			contentH = sp.Content.FrameRect().Height
		}
		if contentH == 0 {
			contentH = contentRect.Height
		}
		sp.Content.SetFrameRect(graphics.NewRect(0, 0, contentW, contentH))
		if vc, ok := sp.Content.(interface{ ValidateLayout() }); ok {
			vc.ValidateLayout()
		}
	}

	sp.ClearNeedsLayout()
}

func (sp *ScrollPane) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !sp.Visible() {
		return
	}

	canvas.Save()

	disabled := !sp.Enabled()

	if !sp.frameless {
		bgPaint := graphics.NewPaint()
		if disabled {
			bgPaint.SetColor(theme.DefaultTheme.DisabledBg)
		} else {
			bgPaint.SetColor(sp.ScrollPaneTheme.BackgroundInk)
		}
		canvas.DrawRoundedRect(rect, sp.ScrollPaneTheme.CornerRadius, sp.ScrollPaneTheme.CornerRadius, bgPaint)

		borderPaint := graphics.NewPaint()
		borderPaint.SetStyle(paintstyle.Stroke)
		borderPaint.SetStrokeWidth(theme.BorderStrokeWidth)
		if disabled {
			borderPaint.SetColor(theme.DefaultTheme.DisabledBorder)
		} else {
			borderPaint.SetColor(sp.ScrollPaneTheme.EdgeInk)
		}
		canvas.DrawRoundedRect(rect, sp.ScrollPaneTheme.CornerRadius, sp.ScrollPaneTheme.CornerRadius, borderPaint)
	}

	canvas.ClipRect(rect, pathop.Intersect, false)

	// Translate to ScrollPane's local coordinate system (top-left of ScrollPane is now 0,0)
	canvas.Translate(rect.X, rect.Y)

	// Keep bar geometry in sync with the current frame (cheap; host
	// dedupes notifications).
	sp.syncShowPolicies()
	sp.host.SetExtents(sp.effectiveContentW(rect), sp.effectiveContentH(rect), rect.Width, rect.Height)
	sp.host.LayoutBars(rect.Width, rect.Height)
	// Sticky boxes move with the scroll; do it before painting the content so this frame
	// and every later hit test see the same rectangles.
	sp.RefreshSticky()

	cw, ch := sp.host.ContentSize(rect.Width, rect.Height)
	contentRect := graphics.NewRect(0, 0, cw, ch)
	offX, offY := sp.host.Offsets()

	// Paint content
	if sp.Content != nil {
		canvas.Save()
		canvas.ClipRect(contentRect, pathop.Intersect, false)
		canvas.Translate(-offX, -offY)
		contentFrame := sp.Content.FrameRect()
		localContent := graphics.NewRect(0, 0, contentFrame.Width, contentFrame.Height)
		sp.Content.Paint(canvas, localContent)
		canvas.Restore()
	}

	// Paint scrollbars (host knows their laid-out rects)
	sp.host.PaintBars(canvas)

	// Edge glow while overscrolled (bouncing physics): a translucent
	// band at the violated edge, alpha proportional to the overscroll.
	if ox, oy := sp.host.Overscroll(); ox != 0 || oy != 0 {
		sp.paintEdgeGlow(canvas, cw, ch, ox, oy)
	}

	canvas.Restore()
}

// paintEdgeGlow draws the overscroll affordance gradient band. Alpha
// ramps with overscroll amount and saturates, mirroring Android's
// edge glow / iOS stretch highlight.
func (sp *ScrollPane) paintEdgeGlow(canvas *graphics.Canvas, w, h, ox, oy float32) {
	const band = 24.0
	paint := graphics.NewPaint()
	base := theme.DefaultTheme.Accent
	alphaFor := func(over float32) float32 {
		a := over / 90.0
		if a > 1 {
			a = 1
		}
		return a * 0.45
	}
	setA := func(frac float32) {
		a := uint32(frac * 255)
		if a > 255 {
			a = 255
		}
		c := (base & 0x00FFFFFF) | graphics.Color(a<<24)
		paint.SetColor(c)
	}
	if oy < 0 {
		setA(alphaFor(-oy))
		canvas.DrawRect(graphics.NewRect(0, 0, w, band), paint)
	} else if oy > 0 {
		setA(alphaFor(oy))
		canvas.DrawRect(graphics.NewRect(0, h-band, w, band), paint)
	}
	if ox < 0 {
		setA(alphaFor(-ox))
		canvas.DrawRect(graphics.NewRect(0, 0, band, h), paint)
	} else if ox > 0 {
		setA(alphaFor(ox))
		canvas.DrawRect(graphics.NewRect(w-band, 0, band, h), paint)
	}
}

func (sp *ScrollPane) effectiveContentW(frame graphics.Rect) float32 {
	if sp.ContentWidth > 0 {
		return sp.ContentWidth
	}
	if sp.Content != nil && sp.Content.FrameRect().Width > 0 {
		return sp.Content.FrameRect().Width
	}
	return frame.Width
}

func (sp *ScrollPane) effectiveContentH(frame graphics.Rect) float32 {
	if sp.ContentHeight > 0 {
		return sp.ContentHeight
	}
	if sp.Content != nil && sp.Content.FrameRect().Height > 0 {
		return sp.Content.FrameRect().Height
	}
	return frame.Height
}

func (sp *ScrollPane) OnMouseDown(x, y float32, button int) bool {
	if !sp.Enabled() {
		return false
	}

	// Bars first (widget-local press).
	if fr := sp.FrameRect(); sp.host.HandleMouseDown(fr.Width, fr.Height, x, y, button) {
		return true
	}

	if sp.Content == nil {
		return false
	}
	offX, offY := sp.host.Offsets()
	cx, cy := x+offX, y+offY
	target := sp.contentTargetAt(cx, cy)
	sp.pressActive = true
	sp.panning = false
	sp.dragForward = false
	sp.dragClaimed = sp.targetWantsDrag(target, cx, cy)
	sp.panAxis = 0
	sp.pan.Reset(x, y, time.Now())
	sp.pressX, sp.pressY = x, y
	sp.pressContentX, sp.pressContentY = cx, cy
	sp.pressButton = button
	sp.pressTarget = target
	sp.dragLastX, sp.dragLastY = x, y
	sp.stopFling()
	sp.host.StopSpringBack()
	sp.host.BeginUserDrag()

	// Forward the press so the content paints its pressed state. The pane still
	// owns the stream: a later move beyond slop cancels this press.
	if el, ok := sp.Content.(interface {
		OnMouseDown(float32, float32, int) bool
	}); ok {
		el.OnMouseDown(cx, cy, button)
	}
	if fh, ok := sp.Content.(interface{ OnFocus() }); ok {
		fh.OnFocus()
	}
	return true
}

// OwnsPressAt implements meui.PressOwner. It returns false when the hit target
// is an explicit drag surface (slider, swipe row) so the window keeps that
// widget as the pointer owner.
func (sp *ScrollPane) OwnsPressAt(x, y float32) bool {
	if sp == nil || !sp.Enabled() {
		return false
	}
	offX, offY := sp.host.Offsets()
	cx, cy := x+offX, y+offY
	if sp.Content == nil {
		return true
	}
	cf := sp.Content.FrameRect()
	if cx < 0 || cy < 0 || cx > cf.Width || cy > cf.Height {
		return true
	}
	target := sp.contentTargetAt(cx, cy)
	return !sp.targetWantsDrag(target, cx, cy)
}

func (sp *ScrollPane) contentTargetAt(cx, cy float32) meui.Widget {
	if sp.Content == nil {
		return nil
	}
	if c, ok := sp.Content.(meui.Container); ok {
		if h := c.PanelAt(cx, cy); h != nil && h != sp.Content {
			return h
		}
	}
	return sp.Content
}

func parentWidget(w meui.Widget) meui.Widget {
	if p, ok := w.(interface{ Parent() meui.Widget }); ok {
		return p.Parent()
	}
	return nil
}

func widgetLocal(w meui.Widget, rootX, rootY float32) (float32, float32) {
	if p, ok := w.(interface {
		PointFromRoot(float32, float32) graphics.Point
	}); ok {
		pt := p.PointFromRoot(rootX, rootY)
		return pt.X, pt.Y
	}
	return rootX, rootY
}

func (sp *ScrollPane) targetWantsDrag(target meui.Widget, cx, cy float32) bool {
	if target == nil || sp.Content == nil {
		return false
	}
	// Convert the content point once to root space, then to each candidate's
	// local space. WantsDrag is a local-coordinate contract.
	rootX, rootY := cx, cy
	if p, ok := sp.Content.(interface {
		PointToRoot(float32, float32) graphics.Point
	}); ok {
		pt := p.PointToRoot(cx, cy)
		rootX, rootY = pt.X, pt.Y
	}
	for p := target; p != nil; p = parentWidget(p) {
		if d, ok := p.(meui.DragClaimant); ok {
			lx, ly := widgetLocal(p, rootX, rootY)
			if d.WantsDrag(lx, ly) {
				return true
			}
		}
		if p == sp.Content {
			break
		}
	}
	return false
}

func (sp *ScrollPane) cancelPress() {
	if sp.Content == nil {
		return
	}
	// Walk from the deepest target outward. Most widgets reset their pressed
	// flag before checking containment; the far-out point guarantees that no
	// click is emitted.
	for p := sp.pressTarget; p != nil; p = parentWidget(p) {
		if el, ok := p.(interface {
			OnMouseUp(float32, float32, int) bool
		}); ok {
			el.OnMouseUp(-1e6, -1e6, sp.pressButton)
		}
		if p == sp.Content {
			break
		}
	}
}

func (sp *ScrollPane) OnMouseUp(x, y float32, button int) bool {
	sp.host.HandleMouseUp(x, y, button)
	if sp.dragForward {
		if el, ok := sp.Content.(interface {
			OnMouseUp(float32, float32, int) bool
		}); ok {
			offX, offY := sp.host.Offsets()
			el.OnMouseUp(x+offX, y+offY, button)
		}
		sp.pressActive = false
		sp.dragForward = false
		sp.host.EndUserDrag()
		return true
	}
	if sp.panning {
		sp.panning = false
		sp.pressActive = false
		sp.flingAxis = sp.panAxis
		vx, vy := sp.pan.Velocity()
		vel := vx
		if sp.panAxis == 2 {
			vel = vy
		} else if sp.panAxis == 1 {
			vel = vx
		}
		// An overscrolled pane springs back instead of flinging:
		// ballistic motion into a clamped range would fight the spring.
		ox, oy := sp.host.Overscroll()
		over := oy != 0
		if sp.panAxis == 1 {
			over = ox != 0
		}
		if over {
			sp.startSpringIfNeeded()
		} else {
			sp.startFling(vel)
			sp.startSpringIfNeeded()
		}
		return true
	}
	if sp.pressActive {
		sp.pressActive = false
		sp.host.EndUserDrag()
		if el, ok := sp.Content.(interface {
			OnMouseUp(float32, float32, int) bool
		}); ok {
			offX, offY := sp.host.Offsets()
			el.OnMouseUp(x+offX, y+offY, button)
		}
		return true
	}
	if sp.Content != nil {
		offX, offY := sp.host.Offsets()
		if el, ok := sp.Content.(interface {
			OnMouseUp(float32, float32, int) bool
		}); ok {
			return el.OnMouseUp(x+offX, y+offY, button)
		}
	}
	return false
}

// CancelPress implements meui.PressCanceller. A platform touch cancel must
// clear the child's pressed state and stop any running fling without firing a
// click.
func (sp *ScrollPane) CancelPress() {
	sp.stopFling()
	sp.host.StopSpringBack()
	sp.host.EndUserDrag()
	// A platform cancel during a scrollbar drag must release the bar too, or
	// the next pointer move keeps scrubbing the list.
	sp.host.HandleMouseUp(0, 0, 0)
	if sp.pressActive && !sp.panning && !sp.dragForward {
		sp.cancelPress()
	}
	sp.pressActive = false
	sp.panning = false
	sp.dragForward = false
}

func (sp *ScrollPane) OnKeyDown(keyCode platform.KeyCode, mod platform.Modifiers) bool {
	if sp.Content != nil {
		if kh, ok := sp.Content.(interface {
			OnKeyDown(platform.KeyCode, platform.Modifiers) bool
		}); ok {
			return kh.OnKeyDown(keyCode, mod)
		}
	}
	return false
}

func (sp *ScrollPane) OnCharacter(ch rune) {
	if sp.Content != nil {
		if th, ok := sp.Content.(interface{ OnCharacter(rune) }); ok {
			th.OnCharacter(ch)
		}
	}
}

func (sp *ScrollPane) OnFocus() {
	if sp.Content != nil {
		if fh, ok := sp.Content.(interface{ OnFocus() }); ok {
			fh.OnFocus()
		}
	}
}

func (sp *ScrollPane) OnBlur() {
	if sp.Content != nil {
		if fh, ok := sp.Content.(interface{ OnBlur() }); ok {
			fh.OnBlur()
		}
	}
}

func (sp *ScrollPane) OnMouseMove(x, y float32) {
	sp.host.UpdateHover(x, y) // overlay pills reveal on strip hover
	// A press on a bar is routed by OnMouseDown; the drag half has to be
	// routed here or the thumb never follows the pointer.
	sp.host.HandleMouseMove(x, y)

	if sp.pressActive {
		if sp.panning {
			now := time.Now()
			_, dx, dy := sp.pan.Update(x, y, now, meui.TouchSlop)
			sp.lastPanAt = now
			sp.dragLastX, sp.dragLastY = x, y
			usedX, usedY := sp.scrollBy(dx, dy)
			sp.handoff(dx-usedX, dy-usedY)
			return
		}
		if sp.dragForward {
			if sp.Content != nil {
				offX, offY := sp.host.Offsets()
				if el, ok := sp.Content.(interface {
					OnMouseMove(float32, float32)
				}); ok {
					el.OnMouseMove(x+offX, y+offY)
				}
			}
			return
		}
		dx := x - sp.pressX
		dy := y - sp.pressY
		const slop = float32(8)
		if dx*dx+dy*dy > slop*slop {
			if sp.dragClaimed {
				sp.pressActive = false
				sp.dragForward = true
				if sp.Content != nil {
					offX, offY := sp.host.Offsets()
					if el, ok := sp.Content.(interface {
						OnMouseMove(float32, float32)
					}); ok {
						el.OnMouseMove(x+offX, y+offY)
					}
				}
				return
			}
			sp.panning = true
			if dx*dx > dy*dy {
				sp.panAxis = 1
			} else {
				sp.panAxis = 2
			}
			sp.pan.Axis = sp.panAxis
			sp.pan.Active = true
			sp.pan.LastX, sp.pan.LastY = x, y
			sp.lastPanAt = time.Now()
			sp.velSmoothed = 0
			sp.cancelPress()
			// Apply the movement accumulated so far so the first pixel of the
			// scroll is not lost; subsequent moves are incremental.
			dx, dy = sp.pressX-x, sp.pressY-y
			if sp.panAxis == 1 {
				dy = 0
			} else if sp.panAxis == 2 {
				dx = 0
			}
			usedX, usedY := sp.scrollBy(dx, dy)
			sp.handoff(dx-usedX, dy-usedY)
			sp.dragLastX, sp.dragLastY = x, y
			return
		}
		// Below slop: keep forwarding movement so a child that needs hover or
		// a small nudge still sees it; no scroll happens.
		if sp.Content != nil {
			offX, offY := sp.host.Offsets()
			if el, ok := sp.Content.(interface {
				OnMouseMove(float32, float32)
			}); ok {
				el.OnMouseMove(x+offX, y+offY)
			}
		}
		return
	}

	if !sp.panning {
		// Existing hover/content routing.
		if sp.Content != nil {
			offX, offY := sp.host.Offsets()
			if el, ok := sp.Content.(interface {
				OnMouseMove(float32, float32)
			}); ok {
				el.OnMouseMove(x+offX, y+offY)
			}
		}
	}
}

func (sp *ScrollPane) stopFling() {
	sp.flingActive = false
	sp.flingGen++
	sp.fling.Stop()
	if sp.tickOff != nil {
		sp.tickOff()
		sp.tickOff = nil
	}
}

func (sp *ScrollPane) startFling(vel float32) {
	if math.Abs(float64(vel)) < 300 || sp.panAxis == 0 || !flingVelocityIsFresh(sp.lastPanAt) {
		return
	}
	sp.flingActive = true
	sp.flingVel = vel
	sp.flingTravel = 0
	sp.flingLimit = flingDistanceLimit(sp, sp.FrameRect().Height)
	sp.flingGen++
	// Unified physics: frame-clock exponential decay, travel-capped.
	// Sign: tracker velocity is finger-space (down/right positive);
	// content scrolls opposite, matching the old velSmoothed sign.
	sp.fling.Start(-vel, meui.DefaultFlingConfig(sp.FrameRect().Height))
	if sp.tickOff == nil {
		sp.tickOff = meui.DefaultTicker.Subscribe(sp.flingTick)
	}
	meui.EnsureTickerFrame()
}

// flingStep advances one 16ms frame (test/legacy shim over flingTick).
func (sp *ScrollPane) flingStep(gen int) {
	if gen != sp.flingGen {
		return
	}
	sp.flingTick(16 * time.Millisecond)
}

func (sp *ScrollPane) flingTick(dt time.Duration) {
	if !sp.flingActive {
		return
	}
	delta := sp.fling.Step(dt)
	sp.flingVel = sp.fling.Velocity()
	if delta == 0 || !sp.fling.Active() {
		sp.stopFling()
		sp.MarkForRedraw()
		return
	}
	var dx, dy float32
	if sp.flingAxis == 1 {
		dx = delta
	} else if sp.flingAxis == 2 {
		dy = delta
	}
	usedX, usedY := sp.flingScrollBy(dx, dy)
	sp.handoff(dx-usedX, dy-usedY)
	sp.flingTravel += float32(math.Abs(float64(dx)) + math.Abs(float64(dy)))
	sp.MarkForRedraw()
}

// scrollBy applies a user-drag delta through the scroll physics and
// reports how much the pane actually consumed. The remainder (physics
// excess) is handed to an enclosing ScrollPane, which is what lets a
// nested list reach its edge and then move the page behind it instead
// of dead-stopping.
func (sp *ScrollPane) scrollBy(dx, dy float32) (float32, float32) {
	usedX, usedY, _, _ := sp.host.ApplyUserDrag(dx, dy)
	return usedX, usedY
}

// flingScrollBy applies a fling delta with hard clamping: ballistic
// motion never overscrolls (bouncing content springs back instead).
func (sp *ScrollPane) flingScrollBy(dx, dy float32) (float32, float32) {
	beforeX, beforeY := sp.host.Offsets()
	sp.host.SetOffsets(beforeX+dx, beforeY+dy)
	afterX, afterY := sp.host.Offsets()
	return afterX - beforeX, afterY - beforeY
}

// startSpringIfNeeded ends the user drag and begins spring-back when
// the pane was left overscrolled under bouncing physics.
func (sp *ScrollPane) startSpringIfNeeded() {
	if sp.host.EndUserDrag() {
		sp.host.StartSpringBack()
	}
}

func ancestorScrollPane(w meui.Widget) *ScrollPane {
	for p := parentWidget(w); p != nil; p = parentWidget(p) {
		if sp, ok := p.(*ScrollPane); ok {
			return sp
		}
	}
	return nil
}

func (sp *ScrollPane) handoff(dx, dy float32) {
	if dx == 0 && dy == 0 {
		return
	}
	if outer := ancestorScrollPane(sp); outer != nil {
		outer.host.NoteExternalDrag(true)
		outer.scrollBy(dx, dy)
		outer.host.NoteExternalDrag(false)
		if outer.host.EndUserDrag() {
			outer.host.StartSpringBack()
		}
	}
}

func (sp *ScrollPane) OnMouseWheel(x, y float32, dx, dy float32) bool {
	if !sp.Enabled() {
		return false
	}
	sp.stopFling()
	beforeX, beforeY := sp.host.Offsets()
	handled := sp.host.HandleWheel(dx, dy)
	afterX, afterY := sp.host.Offsets()
	if handled && dx == 0 && dy != 0 && beforeY == afterY {
		if outer := ancestorScrollPane(sp); outer != nil {
			return outer.OnMouseWheel(x, y, dx, dy)
		}
	}
	if handled && dy == 0 && dx != 0 && beforeX == afterX {
		if outer := ancestorScrollPane(sp); outer != nil {
			return outer.OnMouseWheel(x, y, dx, dy)
		}
	}
	return handled
}

// SetHitTestContent makes the pane's content tree visible to hit testing, so a widget
// inside a scrolling viewport can be clicked. See the field's comment for why this is
// opt-in.
func (sp *ScrollPane) SetHitTestContent(on bool) *ScrollPane {
	sp.hitTestContent = on
	return sp
}

// HitTestsContent reports whether the content is hit-tested.
func (sp *ScrollPane) HitTestsContent() bool { return sp.hitTestContent }

func (sp *ScrollPane) PanelAt(x, y float32) meui.Widget {
	// Always return ScrollPane itself — scrollbars are handled internally
	// via OnMouseDown which correctly converts coordinates. Returning
	// scrollbars here gives them wrong local coordinates via PointFromRoot
	// (their FrameRect is in parent space, same Y as ScrollPane).
	if !sp.hitTestContent || sp.Content == nil {
		return sp
	}
	// A press on a visible bar belongs to the pane, which routes it. A bar is the pane's
	// only where it actually IS. Testing "x is past the bar's left
	// edge" swallowed the whole viewport while the bars' frames were still zero (before
	// the first layout), which hid every clickable child behind the pane.
	if sp.host != nil && sp.host.VisibleV() && sp.VScroll != nil {
		if r := sp.VScroll.FrameRect(); r.Width > 0 && r.Height > 0 &&
			x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height {
			return sp
		}
	}
	if sp.host != nil && sp.host.VisibleH() && sp.HScroll != nil {
		if r := sp.HScroll.FrameRect(); r.Width > 0 && r.Height > 0 &&
			x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height {
			return sp
		}
	}
	offX, offY := sp.host.Offsets()
	cx, cy := x+offX, y+offY
	// The CONTENT's extent, not the viewport's: host.ContentSize is the usable viewport
	// (frame minus bars), and comparing a content-space point against it rejected every
	// click below the fold — the whole list was unclickable past the first screen.
	cf := sp.Content.FrameRect()
	if cx < 0 || cy < 0 || cx > cf.Width || cy > cf.Height {
		return sp
	}
	if container, ok := sp.Content.(meui.Container); ok {
		if deeper := container.PanelAt(cx, cy); deeper != nil && deeper != sp.Content {
			return deeper
		}
	}
	return sp
}

func (sp *ScrollPane) Children() []meui.Widget {
	// Only return content — scrollbars are painted and hit-tested internally
	// by the host's bar routing.
	if sp.Content != nil {
		return []meui.Widget{sp.Content}
	}
	return nil
}

func (sp *ScrollPane) AddChild(child meui.Widget) {
	sp.SetContent(child)
}

// RefreshSticky pins every sticky descendant against the current scroll offset. Paint
// calls it, so the frames a hit test sees are the ones that were drawn; call it directly
// only when something needs the frames before the next frame (a click that arrives in the
// same tick as a programmatic scroll).
func (sp *ScrollPane) RefreshSticky() {
	if sp.Content == nil {
		return
	}
	off := sp.ScrollY()
	sp.layoutSticky(sp.Content, 0, 0, off)
}

// layoutSticky walks the content tree, moving each sticky box's frame to the viewport top
// (plus its inset) once the scroll is past its natural position, and clamping it to its
// parent's bottom. MOVING the frame is the point: painting, the hit test, hover and the
// cursor walk all read frames, so a paint-time translate would leave input behind.
func (sp *ScrollPane) layoutSticky(w meui.Widget, originX, originY, off float32) {
	container, ok := w.(interface{ Children() []meui.Widget })
	if !ok {
		return
	}
	fr := w.FrameRect()
	for _, ch := range container.Children() {
		cfr := ch.FrameRect()
		absX := originX + cfr.X
		absY := originY + cfr.Y
		if st, ok := ch.(interface {
			Sticky() bool
			StickyInset() float32
		}); ok && st.Sticky() {
			// Below the pin line it is where the flow PUT it — unless it is sitting on its
			// section's bottom clamp, which is where the last pass left it.
			clampAbs := originY + fr.Height - cfr.Height
			if absY > off+st.StickyInset() && absY < clampAbs {
				sp.stickyY[ch] = absY
			}
			natural, known := sp.stickyY[ch]
			if !known {
				natural = absY
				sp.stickyY[ch] = natural
			}
			target := off + st.StickyInset()
			if target < natural {
				target = natural
			}
			// Never past its section: the parent's bottom in content space.
			if target > clampAbs {
				target = clampAbs
			}
			// target is in CONTENT space; the frame is in the parent's.
			localTarget := target - originY
			if localTarget != cfr.Y {
				ch.SetFrameRect(graphics.NewRect(cfr.X, localTarget, cfr.Width, cfr.Height))
				cfr = ch.FrameRect()
				absY = originY + cfr.Y
			}
			absX, absY = originX+cfr.X, originY+cfr.Y
		}
		sp.layoutSticky(ch, absX, absY, off)
	}
}

// ScrollTo scrolls so content y is at the viewport's top edge, clamped by the host's
// extents. It is how "choose a row and the list reveals it" is written: ScrollTo the
// row's top, or the bottom minus the viewport when the row is below the fold.
func (sp *ScrollPane) ScrollTo(y float32) *ScrollPane {
	// Make sure the extents exist before clamping: a reveal can run before the pane's
	// first paint (a scene that selects a row as it loads), and clamping against zero
	// extents silently does nothing.
	fr := sp.FrameRect()
	sp.host.SetExtents(sp.effectiveContentW(fr), sp.effectiveContentH(fr), fr.Width, fr.Height)
	sp.host.LayoutBars(fr.Width, fr.Height)
	_, offY := sp.host.Offsets()
	sp.host.SetOffsets(0, y)
	if _, n := sp.host.Offsets(); n != offY {
		sp.MarkForRedraw()
	}
	return sp
}

// ScrollY is the current vertical offset.
func (sp *ScrollPane) ScrollY() float32 {
	_, y := sp.host.Offsets()
	return y
}

// ViewportHeight is the visible content height (the pane minus its scrollbars).
func (sp *ScrollPane) ViewportHeight() float32 {
	_, vh := sp.host.ContentSize(sp.ContentWidth, sp.ContentHeight)
	return vh
}

// ScrollOffsets implements the scrollAdjuster interface used by Panel.PointToRoot.
func (sp *ScrollPane) ScrollOffsets() (float32, float32) {
	return sp.host.Offsets()
}

func (sp *ScrollPane) SetBoundProperty(propName string, value interface{}) {
	switch propName {
	case "contentWidth":
		if f, ok := asFloat(value); ok {
			sp.SetContentSize(f, sp.ContentHeight)
		}
	case "contentHeight":
		if f, ok := asFloat(value); ok {
			sp.SetContentSize(sp.ContentWidth, f)
		}
	case "horizontalScrollBarPolicy":
		if s, ok := value.(string); ok {
			sp.ShowHScroll = s != "never"
			sp.syncShowPolicies()
		}
	case "verticalScrollBarPolicy":
		if s, ok := value.(string); ok {
			sp.ShowVScroll = s != "never"
			sp.syncShowPolicies()
		}
	case "scrollPhysics", "Physics":
		if str, ok := value.(string); ok {
			if phys, ok := scrollPhysicsFromName(str); ok {
				sp.SetScrollPhysics(phys)
			}
		}
	}
}

// asFloat coerces numeric QML property values (int, float64) to float32.
func asFloat(v interface{}) (float32, bool) {
	switch n := v.(type) {
	case int:
		return float32(n), true
	case float64:
		return float32(n), true
	case float32:
		return n, true
	}
	return 0, false
}

func (sp *ScrollPane) AccessibilityNode() platform.AccessibilityNode {
	return platform.AccessibilityNode{Role: "group", Label: "Scrollable content", Bounds: sp.FrameRect()}
}

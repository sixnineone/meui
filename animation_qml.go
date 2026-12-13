package meui

import (
	"math"
	"time"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/theme"
)

// ---------------------------------------------------------------------------
// Qt QML animation types on the frame ticker.
//
// Qt Quick Animation hierarchy (Animation -> AbstractAnimation ->
// PropertyAnimation/NumberAnimation/ColorAnimation/PauseAnimation/
// SequentialAnimation/ParallelAnimation) + Behavior (implicit property
// animations) + State/Transition. This file is the Go-side engine the QML
// parser drives; every animation integrates on DefaultTicker (one
// callback per presented frame, real dt), never on wall-clock polls
// inside Paint.
//
// PropertyAnimation targets any widget property by name via the same
// bound-property surface QML uses (x, y, width, height, opacity, scale,
// rotation). Transforms (scale/rotation about transformOrigin) live on
// BaseWidget and are applied in PaintChildren around the child's frame.
// ---------------------------------------------------------------------------

// Animatable is an Animation node. Start begins (or restarts) it.
type Animatable interface {
	Start()
	Stop()
	Running() bool
}

// PropertyAnimSpec describes one property animation declaratively — the
// shape QML `PropertyAnimation { target: x; property: "width"; to: 100 }`
// desugars to.
type PropertyAnimSpec struct {
	Target            Widget
	Property          string
	From              float32
	HasFrom           bool
	To                float32
	DurationMS        float32
	Easing            theme.Easing
	Loops             int // 0 = once, -1 = infinite, N = N extra loops
	AlwaysRunToEnd    bool
	RunningOnComplete func()
}

// PropertyAnimation is a Qt-style PropertyAnimation/NumberAnimation.
type PropertyAnimation struct {
	Target     Widget
	Property   string
	From       float32
	HasFrom    bool
	To         float32
	Duration   time.Duration
	Easing     theme.Easing
	Loops      int
	OnFinished func()

	running bool
	start   time.Time
	elapsed time.Duration
	loop0   float32
	cancel  func()
	paused  bool
}

// Start begins the animation from From (or the property's current value).
func (a *PropertyAnimation) Start() {
	if a.Target == nil {
		return
	}
	if a.Duration <= 0 {
		a.Duration = 250 * time.Millisecond
	}
	if !a.HasFrom {
		a.From = animGetFloat(a.Target, a.Property)
	}
	a.start = time.Now()
	a.elapsed = 0
	a.running = true
	a.paused = false
	if a.cancel != nil {
		a.cancel()
	}
	a.cancel = DefaultTicker.Subscribe(a.tick)
	// Apply the from-value immediately so the first presented frame is
	// already the animation's first frame (Qt starts on next frame too,
	// but immediate is never wrong when From was explicit).
	animSetFloat(a.Target, a.Property, a.From)
	EnsureTickerFrame()
}

// Stop cancels without jumping to the end.
func (a *PropertyAnimation) Stop() {
	a.running = false
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
}

// Running reports whether the animation is active.
func (a *PropertyAnimation) Running() bool { return a.running }

// Pause freezes the animation (Qt pause()); Resume continues.
func (a *PropertyAnimation) Pause()  { a.paused = true }
func (a *PropertyAnimation) Resume() { a.paused = false }

func (a *PropertyAnimation) tick(dt time.Duration) {
	if !a.running || a.paused {
		return
	}
	a.elapsed += dt
	dur := a.Duration
	if dur <= 0 {
		dur = 250 * time.Millisecond
	}
	if a.elapsed >= dur {
		// Loop or finish.
		if a.Loops != 0 {
			a.elapsed %= dur
			if a.Loops > 0 {
				a.Loops--
				if a.Loops == 0 && a.elapsed != 0 {
					// consumed last loop boundary this tick
				}
			}
			t := float32(a.elapsed) / float32(dur)
			animSetFloat(a.Target, a.Property, a.From+(a.To-a.From)*Ease(a.Easing, t))
			EnsureTickerFrame()
			return
		}
		animSetFloat(a.Target, a.Property, a.To)
		a.Stop()
		if a.OnFinished != nil {
			a.OnFinished()
		}
		a.Target.MarkForRedraw()
		return
	}
	t := float32(a.elapsed) / float32(dur)
	animSetFloat(a.Target, a.Property, a.From+(a.To-a.From)*Ease(a.Easing, t))
	a.Target.MarkForRedraw()
	EnsureTickerFrame()
}

// NumberAnimation is a PropertyAnimation for numeric properties (alias kept
// for the QML type name).
type NumberAnimation = PropertyAnimation

// ColorAnimation animates a graphics.Color property via ColorLerp.
type ColorAnimation struct {
	Target   Widget
	Property string
	From     graphics.Color
	HasFrom  bool
	To       graphics.Color
	Duration time.Duration
	Easing   theme.Easing

	running bool
	elapsed time.Duration
	cancel  func()
}

// Start begins the color animation.
func (a *ColorAnimation) Start() {
	if a.Target == nil {
		return
	}
	if a.Duration <= 0 {
		a.Duration = 250 * time.Millisecond
	}
	if !a.HasFrom {
		if c, ok := animGetColor(a.Target, a.Property); ok {
			a.From = c
		}
	}
	a.elapsed = 0
	a.running = true
	if a.cancel != nil {
		a.cancel()
	}
	a.cancel = DefaultTicker.Subscribe(a.tick)
	EnsureTickerFrame()
}

// Stop cancels the color animation.
func (a *ColorAnimation) Stop() {
	a.running = false
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
}

// Running reports whether active.
func (a *ColorAnimation) Running() bool { return a.running }

func (a *ColorAnimation) tick(dt time.Duration) {
	if !a.running {
		return
	}
	a.elapsed += dt
	dur := a.Duration
	if dur <= 0 {
		dur = 250 * time.Millisecond
	}
	if a.elapsed >= dur {
		animSetColor(a.Target, a.Property, a.To)
		a.Stop()
		a.Target.MarkForRedraw()
		return
	}
	t := float32(a.elapsed) / float32(dur)
	animSetColor(a.Target, a.Property, ColorLerp(a.From, a.To, Ease(a.Easing, t)))
	a.Target.MarkForRedraw()
	EnsureTickerFrame()
}

// PauseAnimation waits without touching anything (Qt PauseAnimation).
type PauseAnimation struct {
	Duration time.Duration
	running  bool
	elapsed  time.Duration
	cancel   func()
	done     chan struct{}
}

// Start begins the pause.
func (a *PauseAnimation) Start() {
	a.elapsed = 0
	a.running = true
	a.done = make(chan struct{})
	if a.cancel != nil {
		a.cancel()
	}
	a.cancel = DefaultTicker.Subscribe(a.tick)
	EnsureTickerFrame()
}

// Stop cancels the pause.
func (a *PauseAnimation) Stop() {
	a.running = false
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	if a.done != nil {
		close(a.done)
		a.done = nil
	}
}

// Running reports whether active.
func (a *PauseAnimation) Running() bool { return a.running }

func (a *PauseAnimation) tick(dt time.Duration) {
	if !a.running {
		return
	}
	a.elapsed += dt
	if a.elapsed >= a.Duration {
		ch := a.done
		a.Stop()
		if ch != nil {
			close(ch)
		}
		return
	}
	EnsureTickerFrame()
}

// SequentialAnimation runs children one after another (Qt).
type SequentialAnimation struct {
	Animations []Animatable
	OnFinished func()
	running    bool
	idx        int
}

// Start begins the first child.
func (s *SequentialAnimation) Start() {
	if len(s.Animations) == 0 {
		return
	}
	s.running = true
	s.idx = 0
	s.startCurrent()
}

func (s *SequentialAnimation) startCurrent() {
	child := s.Animations[s.idx]
	// Chain completion: poll Running on the ticker.
	cancel := DefaultTicker.Subscribe(func(dt time.Duration) {
		if !s.running {
			return
		}
		if !child.Running() {
			s.idx++
			if s.idx >= len(s.Animations) {
				s.running = false
				if s.OnFinished != nil {
					s.OnFinished()
				}
				return
			}
			s.startCurrent()
		}
	})
	_ = cancel
	child.Start()
}

// Stop cancels the sequence and the current child.
func (s *SequentialAnimation) Stop() {
	s.running = false
	if s.idx >= 0 && s.idx < len(s.Animations) {
		s.Animations[s.idx].Stop()
	}
}

// Running reports whether active.
func (s *SequentialAnimation) Running() bool { return s.running }

// ParallelAnimation runs all children together (Qt).
type ParallelAnimation struct {
	Animations []Animatable
	OnFinished func()
}

// Start begins all children.
func (p *ParallelAnimation) Start() {
	for _, c := range p.Animations {
		c.Start()
	}
	if p.OnFinished != nil {
		// Completion is observed by callers via child Running(); fire
		// once when all stop, polled on the ticker.
		var cancel func()
		cancel = DefaultTicker.Subscribe(func(dt time.Duration) {
			for _, c := range p.Animations {
				if c.Running() {
					return
				}
			}
			if cancel != nil {
				cancel()
			}
			p.OnFinished()
		})
		EnsureTickerFrame()
	}
}

// Stop cancels all children.
func (p *ParallelAnimation) Stop() {
	for _, c := range p.Animations {
		c.Stop()
	}
}

// Running reports whether any child runs.
func (p *ParallelAnimation) Running() bool {
	for _, c := range p.Animations {
		if c.Running() {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Property accessors shared by animations, Behavior and State.
// Float properties: x, y, width, height, opacity, scale, rotation.
// Color properties: color (Panel background), background.
// Setting an unknown property is a no-op (returns false) so QML
// declarations for properties this toolkit version lacks degrade
// silently at runtime instead of erroring the scene build — matching
// how the loader treats unknown properties today.
// ---------------------------------------------------------------------------

func animGetFloat(w Widget, prop string) float32 {
	switch prop {
	case "x":
		return w.FrameRect().X
	case "y":
		return w.FrameRect().Y
	case "width":
		return w.FrameRect().Width
	case "height":
		return w.FrameRect().Height
	case "opacity":
		if o, ok := w.(interface{ Opacity() float32 }); ok {
			return o.Opacity()
		}
		return 1
	case "scale":
		if s, ok := w.(interface{ ScaleFactor() float32 }); ok {
			return s.ScaleFactor()
		}
		return 1
	case "rotation":
		if r, ok := w.(interface{ Rotation() float32 }); ok {
			return r.Rotation()
		}
		return 0
	}
	return 0
}

// animSetFloat sets a float property; returns false if unsupported.
func animSetFloat(w Widget, prop string, v float32) bool {
	switch prop {
	case "x":
		f := w.FrameRect()
		w.SetFrameRect(graphics.NewRect(v, f.Y, f.Width, f.Height))
	case "y":
		f := w.FrameRect()
		w.SetFrameRect(graphics.NewRect(f.X, v, f.Width, f.Height))
	case "width":
		f := w.FrameRect()
		w.SetFrameRect(graphics.NewRect(f.X, f.Y, v, f.Height))
	case "height":
		f := w.FrameRect()
		w.SetFrameRect(graphics.NewRect(f.X, f.Y, f.Width, v))
	case "opacity":
		if s, ok := w.(interface{ SetOpacity(float32) }); ok {
			s.SetOpacity(v)
		} else if p, ok := w.(*Panel); ok {
			p.SetOpacity(v)
		} else {
			return false
		}
	case "scale":
		if s, ok := w.(interface{ SetScaleFactor(float32) }); ok {
			s.SetScaleFactor(v)
		} else {
			return false
		}
	case "rotation":
		if s, ok := w.(interface{ SetRotation(float32) }); ok {
			s.SetRotation(v)
		} else {
			return false
		}
	default:
		// Bound-property fallback (widgets with SetBoundProperty).
		if bp, ok := w.(interface{ SetBoundProperty(string, interface{}) }); ok {
			bp.SetBoundProperty(prop, v)
			return true
		}
		return false
	}
	w.MarkForRedraw()
	return true
}

func animGetColor(w Widget, prop string) (graphics.Color, bool) {
	if p, ok := w.(*Panel); ok {
		return p.BackgroundColorValue()
	}
	return 0, false
}

func animSetColor(w Widget, prop string, c graphics.Color) bool {
	if p, ok := w.(*Panel); ok {
		p.SetBackground(graphics.Ink(c))
		w.MarkForRedraw()
		return true
	}
	if bp, ok := w.(interface{ SetBoundProperty(string, interface{}) }); ok {
		bp.SetBoundProperty(prop, c)
		return true
	}
	return false
}

// ---------------------------------------------------------------------------
// Behavior: implicit animation. When the property changes (programmatic
// set through animSetFloat or the bound-property path the QML loader
// uses), a Behavior for that property animates instead of jumping.
// Qt semantics: `Behavior on width { NumberAnimation { duration: 200 } }`.
// ---------------------------------------------------------------------------

// Behavior holds one implicit animation template.
type Behavior struct {
	Property string
	Duration time.Duration
	Easing   theme.Easing
}

// BehaviorHost is implemented by widgets that carry Behaviors.
type BehaviorHost interface {
	Behaviors() []*Behavior
}

// ApplyBehavior animates prop from its current value to `to` if a
// behavior exists for it; otherwise sets instantly. Returns true when
// an animation was started.
func ApplyBehavior(w Widget, prop string, to float32) bool {
	if bh, ok := w.(BehaviorHost); ok {
		for _, b := range bh.Behaviors() {
			if b.Property == prop {
				a := &PropertyAnimation{
					Target:   w,
					Property: prop,
					To:       to,
					Duration: b.Duration,
					Easing:   b.Easing,
				}
				a.Start()
				return true
			}
		}
	}
	return animSetFloat(w, prop, to)
}

// ---------------------------------------------------------------------------
// State + Transition (Qt QML): a State assigns property values on a
// target set; a Transition animates the change when the state changes.
// ---------------------------------------------------------------------------

// StateChange is one property assignment inside a State.
type StateChange struct {
	Target   Widget
	Property string
	Value    float32
}

// State is a named set of property values (Qt State).
type State struct {
	Name    string
	Changes []StateChange
}

// Transition animates state changes (Qt Transition).
type Transition struct {
	Duration time.Duration
	Easing   theme.Easing
	// Properties restricts animation to these names; empty = all.
	Properties []string
}

// ApplyState applies st to its targets, animating through tr when given.
func ApplyState(st *State, tr *Transition) {
	if st == nil {
		return
	}
	for _, ch := range st.Changes {
		animate := tr != nil && tr.Duration > 0 &&
			(len(tr.Properties) == 0 || containsStr(tr.Properties, ch.Property))
		if animate {
			a := &PropertyAnimation{
				Target:   ch.Target,
				Property: ch.Property,
				To:       ch.Value,
				Duration: tr.Duration,
				Easing:   tr.Easing,
			}
			a.Start()
		} else {
			animSetFloat(ch.Target, ch.Property, ch.Value)
		}
		ch.Target.MarkForRedraw()
	}
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

var _ = math.Abs

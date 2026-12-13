// Package mobile is the reusable phone shell: one widget that gives a scene the
// platform navigation, a large title or app bar, a bottom bar or rail, a FAB, a
// snackbar and safe-area layout.
//
// It is deliberately a widget, not a layout helper, so QML and Go callers get
// the same thing:
//
//	Window {
//	  MobileShell {
//	    id: shell
//	    title: "Portfolio"
//	    style: "auto"
//	    MobilePage { title: "Portfolio"; label: "Home"; icon: "grid"
//	      ScrollView { ... }
//	    }
//	  }
//	}
//
// The shell lays the active page out between the header and the navigation bar,
// applies the platform's safe-area insets, and switches pages when a destination
// is chosen. The application supplies pages and behaviour; it never positions
// the shell.
package mobile

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
	"github.com/sixnineone/meui/widgets"
)

// Style selects the shell idiom. The theme preset is chosen separately (see
// Preset) because colors are resolved when QML is parsed.
type Style int

const (
	Auto Style = iota
	Android
	IOS
)

// Resolve turns Auto into the host platform's idiom.
func (s Style) Resolve() Style {
	if s != Auto {
		return s
	}
	if runtime.GOOS == "ios" {
		return IOS
	}
	return Android
}

func (s Style) String() string {
	switch s.Resolve() {
	case IOS:
		return "ios"
	default:
		return "android"
	}
}

// Preset returns the matching theme preset name.
func Preset(style Style, dark bool) string {
	mode := "light"
	if dark {
		mode = "dark"
	}
	return style.String() + "-" + mode
}

// ParseStyle reads the QML string form.
func ParseStyle(s string) Style {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "ios":
		return IOS
	case "android":
		return Android
	default:
		return Auto
	}
}

// Action is one app-bar or large-title action. The large title shows at most
// three; the Android app bar can show all of them.
type Action struct {
	ID      string
	Icon    string
	Tooltip string
}

// Page is one destination. Its content is the QML/Go child.
type Page struct {
	meui.BaseContainer
	Title    string
	Subtitle string
	Label    string
	Icon     string

	OnShow func()
}

// NewPage builds an empty page. Label falls back to Title and Icon to "grid"
// when the destination list is built.
func NewPage(title, label, icon string) *Page {
	return &Page{
		BaseContainer: meui.BaseContainer{BaseWidget: *meui.NewBaseWidget()},
		Title:         title,
		Label:         label,
		Icon:          icon,
	}
}

// SetBoundProperty implements the QML binding hook.
func (p *Page) SetBoundProperty(name string, value interface{}) {
	switch name {
	case "title":
		p.Title = toString(value)
	case "subtitle":
		p.Subtitle = toString(value)
	case "label":
		p.Label = toString(value)
	case "icon":
		p.Icon = toString(value)
	}
}

// AddChild adds the page's content. A page normally owns one scroll view.
func (p *Page) AddChild(child meui.Widget) {
	p.BaseContainer.AddChild(child)
	p.MarkForRedraw()
}

// SetVisible propagates visibility to the content: QML often declares the
// scroll view with visible:false, and the shell owns page visibility.
func (p *Page) SetVisible(visible bool) *Page {
	p.BaseWidget.SetVisible(visible)
	for _, c := range p.Children() {
		if v, ok := c.(interface{ SetVisible(bool) *meui.BaseWidget }); ok {
			v.SetVisible(visible)
		}
	}
	return p
}

// ValidateLayout makes the content fill the page.
func (p *Page) ValidateLayout() {
	f := p.FrameRect()
	for _, c := range p.Children() {
		if c == nil {
			continue
		}
		if s, ok := c.(interface{ SetFrameRect(graphics.Rect) }); ok {
			s.SetFrameRect(graphics.NewRect(0, 0, f.Width, f.Height))
		}
		if v, ok := c.(interface{ ValidateLayout() }); ok {
			v.ValidateLayout()
		}
	}
}

// PanelAt routes a tap to the page content.
func (p *Page) PanelAt(x, y float32) meui.Widget {
	f := p.FrameRect()
	lx, ly := x-f.X, y-f.Y
	for i := len(p.Children()) - 1; i >= 0; i-- {
		c := p.Children()[i]
		if c == nil || !visible(c) {
			continue
		}
		cf := c.FrameRect()
		if lx >= cf.X && ly >= cf.Y && lx < cf.X+cf.Width && ly < cf.Y+cf.Height {
			if cont, ok := c.(meui.Container); ok {
				if deeper := cont.PanelAt(lx-cf.X, ly-cf.Y); deeper != nil {
					return deeper
				}
			}
			return c
		}
	}
	return p
}

// Paint draws the page background; the content paints over it.
func (p *Page) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	bg := graphics.NewPaint()
	bg.SetColor(theme.DefaultTheme.Background)
	canvas.DrawRect(rect, bg)
	p.PaintChildren(canvas)
}

// Shell is the mobile scaffold. See the package comment for the QML shape.
type Shell struct {
	meui.BaseContainer

	style         Style
	title         string
	subtitle      string
	actions       []Action
	pages         []*Page
	active        int
	insets        platform.Insets
	window        *meui.Window
	fabVisible    bool
	fabLabel      string
	avatarText    string
	avoidKeyboard bool
	keyboardInset float32
	applyOutsets  bool
	compactWidth  float32
	navSignature  string

	appBar      *widgets.TopAppBar
	header      *meui.Panel
	headerTitle *widgets.Label
	headerSub   *widgets.Label
	headerActs  []*widgets.Button
	avatar      *meui.Panel
	avatarLabel *widgets.Label
	nav         *widgets.NavigationBar
	rail        *widgets.NavigationRail
	snack       *widgets.Snackbar
	fab         *meui.Panel
	fabLabelW   *widgets.Label

	contentRect graphics.Rect

	// OnAction fires for an app-bar/large-title action.
	OnAction func(string)
	// OnAvatar fires when the large-title avatar is tapped.
	OnAvatar func()
	// OnPageChanged fires after a destination changes.
	OnPageChanged func(int)
	// OnLayout is called after every reflow, with the page viewport in page-local
	// coordinates. Put inner card frames here.
	OnLayout func(graphics.Rect)
	// OnFAB fires when the floating button is tapped.
	OnFAB func()
	// OnBack runs before the shell's own back behaviour. Return true when the
	// app handled the gesture; returning false lets the shell pop a page and,
	// at the first page, lets the platform close the window.
	OnBack func() bool
}

// NewShell builds an empty shell. QML calls this; Go callers normally use New.
func NewShell() *Shell {
	s := &Shell{
		BaseContainer: meui.BaseContainer{BaseWidget: *meui.NewBaseWidget()},
		active:        0,
		fabLabel:      "+",
		avoidKeyboard: true,
		applyOutsets:  true,
		compactWidth:  700,
	}
	s.appBar = widgets.NewTopAppBar()
	s.appBar.OnAction = func(id string) { s.fireAction(id) }
	s.BaseContainer.AddChild(s.appBar)

	s.header = meui.NewPanel()
	s.header.SetBackgroundToken("background")
	s.headerTitle = widgets.NewLabel()
	s.headerTitle.SetFontSize(32)
	s.headerTitle.SetFontBold(true)
	s.headerTitle.SetColorToken("text")
	s.headerSub = widgets.NewLabel()
	s.headerSub.SetFontSize(12)
	s.headerSub.SetColorToken("secondary")
	s.header.AddChild(s.headerTitle)
	s.header.AddChild(s.headerSub)
	s.BaseContainer.AddChild(s.header)

	s.avatar = meui.NewPanel()
	s.avatar.SetBackgroundToken("accent")
	s.avatar.SetCornerRadius(22)
	s.avatar.SetOnClick(func() {
		if s.OnAvatar != nil {
			s.OnAvatar()
		}
	})
	s.avatarLabel = widgets.NewLabel()
	s.avatarLabel.SetFontSize(15)
	s.avatarLabel.SetFontBold(true)
	s.avatarLabel.SetColor(0xFFFFFFFF)
	s.avatarLabel.SetText("S")
	s.avatarLabel.SetHAlign("center")
	s.avatarLabel.SetVAlign("middle")
	s.avatar.AddChild(s.avatarLabel)
	s.header.AddChild(s.avatar)

	s.nav = widgets.NewNavigationBar()
	s.nav.OnSelectionChanged = func(i int) { s.ShowPage(i) }
	s.BaseContainer.AddChild(s.nav)

	s.rail = widgets.NewNavigationRail()
	s.rail.OnSelectionChanged = func(i int) { s.ShowPage(i) }
	s.BaseContainer.AddChild(s.rail)

	s.snack = widgets.NewSnackbar()
	s.BaseContainer.AddChild(s.snack)

	s.fab = meui.NewPanel()
	s.fab.SetBackgroundToken("accent")
	s.fab.SetCornerRadius(18)
	s.fab.SetShadowToken("card")
	s.fab.SetOnClick(func() {
		if s.OnFAB != nil {
			s.OnFAB()
		}
	})
	s.fabLabelW = widgets.NewLabel()
	s.fabLabelW.SetText(s.fabLabel)
	s.fabLabelW.SetFontSize(24)
	s.fabLabelW.SetColor(0xFFFFFFFF)
	s.fabLabelW.SetHAlign("center")
	s.fabLabelW.SetVAlign("middle")
	s.fab.AddChild(s.fabLabelW)
	s.BaseContainer.AddChild(s.fab)
	s.fab.SetVisible(false)
	return s
}

// New builds a shell with common options filled in.
type Options struct {
	Style    Style
	Title    string
	Subtitle string
	Actions  []Action
	FAB      bool
	Avatar   string
}

func New(opts Options) *Shell {
	s := NewShell()
	s.style = opts.Style
	s.title = opts.Title
	s.subtitle = opts.Subtitle
	s.SetActions(opts.Actions)
	if opts.Avatar != "" {
		s.SetAvatar(opts.Avatar, nil)
	}
	s.SetFABVisible(opts.FAB)
	return s
}

// Style reports the resolved idiom.
func (s *Shell) Style() Style { return s.style.Resolve() }

// SetBoundProperty implements the QML binding hook.
func (s *Shell) SetBoundProperty(name string, value interface{}) {
	switch name {
	case "title":
		s.SetTitle(toString(value))
	case "subtitle":
		s.SetSubtitle(toString(value))
	case "style":
		s.SetStyle(ParseStyle(toString(value)))
	}
}

// SetStyle sets the shell idiom. Normally called by QML before the first layout.
func (s *Shell) SetStyle(style Style) *Shell {
	s.style = style
	s.changed()
	return s
}

// SetTitle sets the fallback title used when a page has none.
func (s *Shell) SetTitle(title string) *Shell {
	s.title = title
	s.changed()
	return s
}

// SetSubtitle sets the fallback subtitle.
func (s *Shell) SetSubtitle(subtitle string) *Shell {
	s.subtitle = subtitle
	s.changed()
	return s
}

// SetActions replaces the header actions.
func (s *Shell) SetActions(actions []Action) *Shell {
	s.actions = append([]Action(nil), actions...)
	appbar := make([]widgets.TopAppBarAction, 0, len(actions))
	for _, a := range actions {
		appbar = append(appbar, widgets.TopAppBarAction{ID: a.ID, Icon: a.Icon, Tooltip: a.Tooltip})
	}
	s.appBar.SetActions(appbar)
	for _, b := range s.headerActs {
		b.SetVisible(false)
	}
	for _, a := range actions {
		if len(s.headerActs) >= 3 {
			break
		}
		b := widgets.NewButton()
		b.ButtonType = "round"
		b.SetIcon(a.Icon)
		b.SetTooltip(a.Tooltip)
		b.SetOnClicked(func() { s.fireAction(a.ID) })
		s.header.AddChild(b)
		s.headerActs = append(s.headerActs, b)
	}
	s.changed()
	return s
}

// SetAvatar shows the large-title avatar. An empty text hides it.
func (s *Shell) SetAvatar(text string, onClick func()) *Shell {
	s.avatarText = text
	s.avatarLabel.SetText(text)
	s.avatar.SetVisible(text != "")
	if onClick != nil {
		s.avatar.SetOnClick(func() {
			onClick()
			if s.OnAvatar != nil {
				s.OnAvatar()
			}
		})
	}
	s.changed()
	return s
}

// SetSafeArea controls whether the shell subtracts the platform's top/right/
// bottom/left insets. It is on by default for headless layouts. Bind turns it
// off automatically when the content root is already the safe-area rectangle,
// which is what the Android adapter paints; applying the insets twice is what
// made a 1080px phone look like a double-inset tablet.
func (s *Shell) SetSafeArea(on bool) *Shell {
	s.applyOutsets = on
	s.Relayout()
	return s
}

// SafeArea reports the setting.
func (s *Shell) SafeArea() bool { return s.applyOutsets }

// SetCompactWidth changes the width below which the bottom bar is used
// instead of the rail. The default is 700. Mobile hosts whose window units are
// physical pixels can raise it; a 1080px phone with density 2.75 is 393dp.
func (s *Shell) SetCompactWidth(width float32) *Shell {
	if width <= 0 {
		width = 700
	}
	s.compactWidth = width
	s.Relayout()
	return s
}

// CompactWidth reports the threshold.
func (s *Shell) CompactWidth() float32 { return s.compactWidth }

// SetKeyboardAvoidance controls whether the shell reserves the IME height. It is
// on by default: the navigation bar is lifted above the keyboard and the page
// viewport ends above it. Turn it off when the page intentionally paints behind
// the keyboard.
func (s *Shell) SetKeyboardAvoidance(on bool) *Shell {
	s.avoidKeyboard = on
	s.changed()
	return s
}

// KeyboardAvoidance reports the setting.
func (s *Shell) KeyboardAvoidance() bool { return s.avoidKeyboard }

// KeyboardInset reports the keyboard height used by the last layout.
func (s *Shell) KeyboardInset() float32 { return s.keyboardInset }

// RevealFocused scrolls the nearest ScrollPane ancestor of the focused widget so
// the widget is inside the visible height above the keyboard. It returns true
// when the scroll moved.
func (s *Shell) RevealFocused() bool {
	if s.window == nil {
		return false
	}
	focused := s.window.FocusedChild()
	if focused == nil {
		return false
	}
	var pane *widgets.ScrollPane
	for cur := focused.Parent(); cur != nil; cur = cur.Parent() {
		if p, ok := cur.(*widgets.ScrollPane); ok {
			pane = p
			break
		}
	}
	if pane == nil {
		return false
	}
	// Focused's frame is parent-relative. Sum the frames up to the pane so the
	// position is in content coordinates (the content root sits at 0,0).
	x, y := focused.FrameRect().X, focused.FrameRect().Y
	for cur := focused.Parent(); cur != nil && cur != meui.Widget(pane); cur = cur.Parent() {
		f := cur.FrameRect()
		x += f.X
		y += f.Y
	}
	fh := focused.FrameRect().Height
	viewport := pane.FrameRect().Height
	if viewport <= 0 {
		return false
	}
	const margin float32 = 12
	off := pane.ScrollY()
	want := off
	switch {
	case y-off < margin:
		want = y - margin
	case y+fh > off+viewport-margin:
		want = y + fh - viewport + margin
	}
	if want < 0 {
		want = 0
	}
	if want == off {
		return false
	}
	pane.ScrollTo(want)
	s.mark()
	return true
}

// SetFABVisible shows or hides the floating action button.
func (s *Shell) SetFABVisible(on bool) *Shell {
	s.fabVisible = on
	s.fab.SetVisible(on)
	s.changed()
	return s
}

// FABVisible reports whether the floating button is shown.
func (s *Shell) FABVisible() bool { return s.fabVisible }

// SetFABLabel sets the floating button's glyph.
func (s *Shell) SetFABLabel(label string) *Shell {
	s.fabLabel = label
	s.fabLabelW.SetText(label)
	s.changed()
	return s
}

// AddChild adds a MobilePage (or any other widget). Non-page children are
// tracked but not made destinations.
func (s *Shell) AddChild(child meui.Widget) {
	if child == nil {
		return
	}
	s.BaseContainer.AddChild(child)
	if p, ok := child.(*Page); ok {
		s.pages = append(s.pages, p)
	}
	s.mark()
}

// Pages returns the destinations in declaration order.
func (s *Shell) Pages() []*Page { return append([]*Page(nil), s.pages...) }

// PageCount reports the number of destinations.
func (s *Shell) PageCount() int { return len(s.pages) }

// Current reports the active destination.
func (s *Shell) Current() int { return s.active }

// ShowPage makes a destination active and notifies the window.
func (s *Shell) ShowPage(i int) {
	if len(s.pages) == 0 {
		return
	}
	if i < 0 || i >= len(s.pages) {
		return
	}
	if s.active == i && s.pages[i].Visible() {
		return
	}
	s.active = i
	for j, p := range s.pages {
		p.SetVisible(j == i)
		if j == i && p.OnShow != nil {
			p.OnShow()
		}
	}
	if s.OnPageChanged != nil {
		s.OnPageChanged(i)
	}
	s.ValidateLayout()
	if s.window != nil {
		s.window.MarkForRedraw()
	}
	s.mark()
}

// Back moves to the previous destination and reports whether it did. Bind wires
// the window's back gesture to it when the root supports SetOnBack.
func (s *Shell) Back() bool {
	if s.active <= 0 {
		return false
	}
	s.ShowPage(s.active - 1)
	return true
}

// Snackbar exposes the message strip.
func (s *Shell) Snackbar() *widgets.Snackbar { return s.snack }

// Toast shows a snackbar message.
func (s *Shell) Toast(text string) {
	if s.snack != nil {
		s.snack.Show(text)
	}
}

// SetRoot attaches the modal root without a platform window. Shot harnesses use
// it before showing an overlay; Bind also sets it.
func (s *Shell) SetRoot(root *meui.Window) {
	s.window = root
	if root != nil {
		s.SetFrameRect(root.FrameRect())
	}
}

// Bind attaches the shell to its platform window and its root. The root is the
// content window used for modals; the platform window supplies resize, insets
// and size. Call it after App.AddWindow.
func (s *Shell) Bind(w platform.Window, root *meui.Window) {
	if w == nil {
		return
	}
	s.window = root
	s.SetFrameRect(graphics.NewRect(0, 0, float32(w.Width()), float32(w.Height())))
	s.insets = w.Insets()
	// The frame the adapter hands the shell is already the full
	// logical surface on Android (content rect == window rect), so
	// the root-frame size heuristic below cannot tell "adapter already
	// inset" from "headless full-bleed": both report the full size.
	// Applying the insets then offsets the app bar by the cutout height
	// a second time — measured as a dead ~256px (2x cutout) band above
	// the title on a 1080px emulator. Detect the already-inset case
	// properly: when the platform window's ContentRect matches the
	// window size AND the backend reports non-zero insets, the adapter
	// has already reserved them (see sdl3 safeInsets + SetContentRect
	// in app.AddWindow) — do not apply them again. Headless/test
	// windows report a zero content rect, keeping the old behaviour.
	s.applyOutsets = true
	if cr := w.ContentRect(); cr.Width > 0 && cr.Height > 0 &&
		float32(w.Width())-cr.Width < 1 && float32(w.Height())-cr.Height < 1 &&
		(s.insets.Top > 0 || s.insets.Left > 0 || s.insets.Right > 0 || s.insets.Bottom > 0) {
		s.applyOutsets = false
	}
	if root != nil {
		rf := root.FrameRect()
		if rf.Width > 0 && rf.Height > 0 &&
			(rf.Width < float32(w.Width())-1 || rf.Height < float32(w.Height())-1) {
			s.applyOutsets = false
		}
	}
	if s.insets.Keyboard > 0 {
		defer s.RevealFocused()
	}
	if root != nil {
		root.SetOnBack(func() bool {
			if s.OnBack != nil && s.OnBack() {
				return true
			}
			return s.Back()
		})
	}
	w.SetOnResize(func(size graphics.Size) {
		s.SetFrameRect(graphics.NewRect(0, 0, size.Width, size.Height))
		s.insets = w.Insets()
		s.Relayout()
	})
	w.SetOnInsets(func(in platform.Insets) {
		old := s.insets
		s.insets = in
		s.Relayout()
		if in.Keyboard > old.Keyboard && in.Keyboard > 0 {
			s.RevealFocused()
		}
	})
	s.Relayout()
}

// SetInsets sets the safe-area insets. Bind does this automatically.
func (s *Shell) SetInsets(in platform.Insets) *Shell {
	old := s.insets
	s.insets = in
	s.Relayout()
	if in.Keyboard > old.Keyboard && in.Keyboard > 0 {
		s.RevealFocused()
	}
	return s
}

// Insets returns the current safe-area insets.
func (s *Shell) Insets() platform.Insets { return s.insets }

// ContentRect returns the page viewport in page-local coordinates.
func (s *Shell) ContentRect() graphics.Rect { return s.contentRect }

// Relayout reflows and asks for a paint.
func (s *Shell) Relayout() {
	s.ValidateLayout()
	s.MarkForRedraw()
	if s.window != nil {
		s.window.MarkForRedraw()
	}
}

func (s *Shell) mark() {
	s.MarkForRedraw()
}

// changed repaints and reflows when the shell is already attached; setters can be
// called before Bind as well, in which case the first layout picks them up.
func (s *Shell) changed() {
	s.mark()
	if s.window != nil {
		s.Relayout()
	}
}

func (s *Shell) fireAction(id string) {
	if s.OnAction != nil {
		s.OnAction(id)
	}
}

// Paint draws the shell background, the page, the chrome and the overlays.
func (s *Shell) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	bg := graphics.NewPaint()
	bg.SetColor(theme.DefaultTheme.Background)
	canvas.DrawRect(rect, bg)

	if s.active >= 0 && s.active < len(s.pages) && s.pages[s.active].Visible() {
		paintWidget(canvas, s.pages[s.active])
	}
	for _, w := range []meui.Widget{s.appBar, s.header, s.rail, s.nav} {
		if w != nil && visible(w) {
			paintWidget(canvas, w)
		}
	}
	if s.snack != nil && s.snack.Visible() {
		paintWidget(canvas, s.snack)
	}
	if s.fab != nil && s.fab.Visible() {
		paintWidget(canvas, s.fab)
	}
}

// paintWidget is the container convention: translate to the child's frame, hand it
// a local rect, and restore. Passing its parent-relative frame as the rect instead
// makes nested children paint at the parent's origin.
func paintWidget(canvas *graphics.Canvas, w meui.Widget) {
	f := w.FrameRect()
	canvas.Save()
	canvas.Translate(f.X, f.Y)
	w.Paint(canvas, graphics.NewRect(0, 0, f.Width, f.Height))
	canvas.Restore()
}

// PanelAt routes to the chrome first, then the active page.
func (s *Shell) PanelAt(x, y float32) meui.Widget {
	f := s.FrameRect()
	x -= f.X
	y -= f.Y
	for _, w := range []meui.Widget{s.snack, s.fab, s.header, s.appBar, s.nav, s.rail} {
		if w == nil || !visible(w) {
			continue
		}
		if r := w.FrameRect(); x >= r.X && y >= r.Y && x < r.X+r.Width && y < r.Y+r.Height {
			if c, ok := w.(meui.Container); ok {
				if hit := c.PanelAt(x-r.X, y-r.Y); hit != nil {
					return hit
				}
			}
			return w
		}
	}
	if s.active >= 0 && s.active < len(s.pages) {
		p := s.pages[s.active]
		if p.Visible() {
			return p.PanelAt(x, y)
		}
	}
	return s
}

// ValidateLayout places the chrome, the pages and the overlays. It is called by
// the window after every resize and by Relayout.
func (s *Shell) ValidateLayout() {
	f := s.FrameRect()
	if f.Width <= 0 || f.Height <= 0 {
		return
	}
	style := s.style.Resolve()
	android := style != IOS

	left, right := float32(0), float32(0)
	top, bottom := float32(0), float32(0)
	if s.applyOutsets {
		left, right = s.insets.Left, s.insets.Right
		top, bottom = s.insets.Top, s.insets.Bottom
	}
	// Keep three logical pixels between the bottom chrome/content and the
	// screen edge; flush navigation is hard to hit and looks clipped against
	// gesture bars.
	const bottomBreathe = float32(3)
	w := f.Width - left - right
	h := f.Height - top - bottom - bottomBreathe
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}

	keyboard := float32(0)
	if s.avoidKeyboard {
		keyboard = s.insets.Keyboard
		if keyboard < 0 {
			keyboard = 0
		}
		if keyboard > h {
			keyboard = h
		}
	}
	s.keyboardInset = keyboard

	compact := w < s.compactWidth
	headerH := float32(56)
	if !android {
		headerH = 116
	}
	navH := float32(0)
	railW := float32(0)
	if compact {
		navH = 64
	} else {
		railW = 80
	}

	// Page viewport.
	pageX := left + railW
	pageY := top + headerH
	pageW := w - railW
	pageH := h - headerH - navH - keyboard
	if pageW < 0 {
		pageW = 0
	}
	if pageH < 0 {
		pageH = 0
	}

	// Title falls back to the shell's, page values win.
	title, subtitle := s.title, s.subtitle
	if s.active >= 0 && s.active < len(s.pages) {
		if s.pages[s.active].Title != "" {
			title = s.pages[s.active].Title
		}
		if s.pages[s.active].Subtitle != "" {
			subtitle = s.pages[s.active].Subtitle
		}
	}
	s.appBar.SetTitle(title)
	s.headerTitle.SetText(title)
	s.headerSub.SetText(subtitle)

	// App bar / large title. Frames are relative to the shell; the insets are
	// part of that frame, so the chrome is offset from the left/top inset.
	s.appBar.SetVisible(android)
	s.header.SetVisible(!android)
	if android {
		s.appBar.SetFrameRect(graphics.NewRect(left, top, w, headerH))
	} else {
		s.header.SetFrameRect(graphics.NewRect(left, top, w, headerH))
		s.layoutHeader(w, headerH)
	}

	// Navigation.
	s.nav.SetVisible(compact)
	s.rail.SetVisible(!compact)
	if compact {
		navY := top + h - keyboard - navH
		if navY < top+headerH {
			navY = top + headerH
		}
		s.nav.SetFrameRect(graphics.NewRect(left, navY, w, navH))
	} else {
		railH := h - headerH - keyboard
		if railH < 0 {
			railH = 0
		}
		s.rail.SetFrameRect(graphics.NewRect(left, top+headerH, railW, railH))
	}

	// Pages.
	s.syncDestinations()
	for i, p := range s.pages {
		p.SetFrameRect(graphics.NewRect(pageX, pageY, pageW, pageH))
		p.SetVisible(i == s.active)
		p.ValidateLayout()
	}

	// Snackbar and FAB sit above the keyboard and the navigation bar.
	snackY := top + h - keyboard - navH - 64
	s.snack.SetFrameRect(graphics.NewRect(left+16, snackY, w-32, 48))
	s.fab.SetVisible(s.fabVisible && keyboard == 0)
	if s.fab.Visible() {
		s.fab.SetFrameRect(graphics.NewRect(left+w-72, top+h-navH-72, 56, 56))
		s.fabLabelW.SetFrameRect(graphics.NewRect(0, 0, 56, 56))
		s.fabLabelW.SetFontSize(24)
	}

	rect := graphics.NewRect(0, 0, pageW, pageH)
	if rect != s.contentRect {
		s.contentRect = rect
		if s.OnLayout != nil {
			s.OnLayout(rect)
		}
	}
	if s.window != nil {
		s.window.MarkForRedraw()
	}
}

func (s *Shell) layoutHeader(w, h float32) {
	s.headerTitle.SetFrameRect(graphics.NewRect(20, 8, w-120, 40))
	s.headerSub.SetFrameRect(graphics.NewRect(20, 52, w-120, 18))
	right := float32(60)
	for i := len(s.headerActs) - 1; i >= 0; i-- {
		b := s.headerActs[i]
		if !b.Visible() {
			continue
		}
		b.SetFrameRect(graphics.NewRect(w-right-40, 22, 40, 40))
		right += 44
	}
	if s.avatar.Visible() {
		s.avatar.SetFrameRect(graphics.NewRect(w-60, 18, 44, 44))
		s.avatarLabel.SetFrameRect(graphics.NewRect(0, 0, 44, 44))
	}
	// Keep the title clear of the avatar/actions.
	clear := w - right - 20
	if clear < 120 {
		clear = 120
	}
	s.headerTitle.SetFrameRect(graphics.NewRect(20, 8, clear, 40))
	s.headerSub.SetFrameRect(graphics.NewRect(20, 52, clear, 18))
}

func (s *Shell) syncDestinations() {
	signature := fmt.Sprintf("%d/%d", len(s.pages), s.active)
	for _, p := range s.pages {
		signature += "|" + p.Label + "/" + p.Title + "/" + p.Icon
	}
	if signature == s.navSignature {
		return
	}
	s.navSignature = signature
	items := make([]widgets.NavigationBarItem, 0, len(s.pages))
	for i, p := range s.pages {
		label := p.Label
		if label == "" {
			label = p.Title
		}
		icon := p.Icon
		if icon == "" {
			icon = "grid"
		}
		items = append(items, widgets.NavigationBarItem{ID: fmt.Sprint(i), Label: label, Icon: icon})
	}
	s.nav.SetItems(items)
	s.rail.SetItems(items)
	s.nav.SetSelected(s.active)
	s.rail.SetSelected(s.active)
}

// ShowSheet opens a bottom sheet with a wrapped body. It returns the widget so
// a caller can set OnDismissed.
func (s *Shell) ShowSheet(title, body string) *widgets.BottomSheet {
	if s.window == nil {
		return nil
	}
	sheet := widgets.NewBottomSheet()
	sheet.HeadingTextInk = theme.DefaultTheme.TextPrimary
	sheet.SetTitle(title)
	sheet.SetModal(true)
	sheet.SetSheetHeight(300)
	label := widgets.NewLabel()
	label.SetText(body)
	label.SetWrapMode(widgets.WrapWordWrap)
	label.SetVAlign("top")
	sheet.SetContent(label)
	f := s.window.FrameRect()
	s.window.ShowModal(sheet, f.Width, f.Height)
	s.window.MarkForRedraw()
	return sheet
}

// ShowActionSheet opens an action sheet and reports choices through onChoose.
func (s *Shell) ShowActionSheet(header, message string, items []widgets.ActionSheetItem, onChoose func(string)) *widgets.ActionSheet {
	if s.window == nil {
		return nil
	}
	a := widgets.NewActionSheet()
	a.HeadingTextInk = theme.DefaultTheme.TextPrimary
	a.SetHeader(header, message)
	a.SetItems(items)
	a.SetCancel("Cancel")
	a.OnChoose = onChoose
	f := s.window.FrameRect()
	s.window.ShowModal(a, f.Width, f.Height)
	s.window.MarkForRedraw()
	return a
}

// ShowAlert opens the adaptive alert dialog.
func (s *Shell) ShowAlert(title, message string, actions []widgets.DialogAction, onAction func(string)) *widgets.AlertDialog {
	if s.window == nil {
		return nil
	}
	d := widgets.NewAlertDialog()
	d.HeadingTextInk = theme.DefaultTheme.TextPrimary
	d.SetTitle(title)
	d.SetMessage(message)
	d.SetActions(actions)
	d.OnAction = onAction
	f := s.window.FrameRect()
	s.window.ShowModal(d, f.Width, f.Height)
	s.window.MarkForRedraw()
	return d
}

// ShowSearch opens a full-screen search view.
func (s *Shell) ShowSearch(placeholder string, results []widgets.SearchViewResult, onChoose func(string)) *widgets.SearchView {
	if s.window == nil {
		return nil
	}
	sv := widgets.NewSearchView()
	sv.HeadingTextInk = theme.DefaultTheme.TextPrimary
	sv.SetPlaceholder(placeholder)
	sv.SetResults(results)
	sv.OnChoose = onChoose
	f := s.window.FrameRect()
	s.window.ShowModal(sv, f.Width, f.Height)
	s.window.MarkForRedraw()
	return sv
}

func visible(w meui.Widget) bool {
	v, ok := w.(interface{ Visible() bool })
	return !ok || v.Visible()
}

func toString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

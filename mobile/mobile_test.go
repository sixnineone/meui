package mobile

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/widgets"
)

func build(t *testing.T, style Style, w, h int, ins platform.Insets) *Shell {
	t.Helper()
	s := New(Options{Style: style, Title: "App", Subtitle: "Today", FAB: true})
	for _, d := range []struct{ title, label, icon string }{
		{"Home", "Home", "grid"},
		{"Explore", "Explore", "search"},
		{"Profile", "Profile", "user"},
		{"Kit", "Kit", "folder"},
	} {
		p := NewPage(d.title, d.label, d.icon)
		p.AddChild(meui.NewPanel())
		s.AddChild(p)
	}
	s.SetFrameRect(graphics.NewRect(0, 0, float32(w), float32(h)))
	s.SetInsets(ins)
	s.ValidateLayout()
	return s
}

func TestPhoneShellLayout(t *testing.T) {
	s := build(t, Android, 360, 640, platform.Insets{})
	if got := s.ContentRect(); got.Width != 360 || got.Height != 520 {
		t.Fatalf("content = %.0fx%.0f, want 360x520", got.Width, got.Height)
	}
	if got := s.Pages()[0].FrameRect(); got.Y != 56 || got.Height != 520 {
		t.Fatalf("page = %+v, want y=56 h=520", got)
	}
}

func TestSafeArea(t *testing.T) {
	s := build(t, Android, 360, 640, platform.Insets{Top: 24, Right: 16, Bottom: 20, Left: 16})
	if got := s.ContentRect(); got.Width != 328 || got.Height != 476 {
		t.Fatalf("content = %.0fx%.0f, want 328x476", got.Width, got.Height)
	}
	if got := s.Pages()[0].FrameRect(); got.X != 16 || got.Y != 80 {
		t.Fatalf("page = %+v, want x=16 y=80", got)
	}
}

func TestTabletRail(t *testing.T) {
	s := build(t, Android, 800, 900, platform.Insets{})
	if got := s.ContentRect().Width; got != 720 {
		t.Fatalf("content width = %.0f, want 720", got)
	}
	if got := s.Pages()[0].FrameRect(); got.X != 80 {
		t.Fatalf("page x = %.0f, want 80 (rail)", got.X)
	}
}

func TestIOSLargeTitle(t *testing.T) {
	s := build(t, IOS, 360, 640, platform.Insets{})
	if got := s.ContentRect().Height; got != 460 {
		t.Fatalf("iOS content height = %.0f, want 460", got)
	}
	if got := s.Pages()[0].FrameRect().Y; got != 116 {
		t.Fatalf("iOS page y = %.0f, want 116", got)
	}
}

func TestPagesAndFAB(t *testing.T) {
	s := build(t, Android, 360, 640, platform.Insets{})
	if s.PageCount() != 4 || s.Current() != 0 {
		t.Fatalf("pages=%d current=%d", s.PageCount(), s.Current())
	}
	s.ShowPage(2)
	if !s.Pages()[2].Visible() || s.Pages()[0].Visible() {
		t.Fatal("page visibility did not move")
	}
	if !s.FABVisible() {
		t.Fatal("FAB should be visible")
	}
	s.SetFABVisible(false)
	if s.FABVisible() {
		t.Fatal("FAB did not hide")
	}
}

func TestPresetNames(t *testing.T) {
	if got := Preset(Android, false); got != "android-light" {
		t.Fatalf("preset = %q", got)
	}
	if got := Preset(IOS, true); got != "ios-dark" {
		t.Fatalf("preset = %q", got)
	}
	if Auto.Resolve() != Android && Auto.Resolve() != IOS {
		t.Fatal("Auto did not resolve")
	}
}

func TestPageVisibilityReachesContent(t *testing.T) {
	s := build(t, Android, 360, 640, platform.Insets{})
	content := s.Pages()[0].Children()[0]
	visible := func() bool {
		v, ok := content.(interface{ Visible() bool })
		return ok && v.Visible()
	}
	if !visible() {
		t.Fatal("content should start visible")
	}
	s.ShowPage(1)
	if visible() {
		t.Fatal("inactive page content should be hidden")
	}
	s.ShowPage(0)
	if !visible() {
		t.Fatal("content should come back")
	}
}

func TestBackPopsPages(t *testing.T) {
	s := build(t, Android, 360, 640, platform.Insets{})
	if s.Back() {
		t.Fatal("back on the first page should fall through")
	}
	s.ShowPage(2)
	if !s.Back() || s.Current() != 1 {
		t.Fatalf("back should pop to page 1, current=%d", s.Current())
	}
}

func TestKeyboardAvoidance(t *testing.T) {
	s := build(t, Android, 360, 640, platform.Insets{})
	s.SetInsets(platform.Insets{Keyboard: 200})
	if got := s.ContentRect().Height; got != 320 {
		t.Fatalf("content height with keyboard = %.0f, want 320", got)
	}
	if got := s.KeyboardInset(); got != 200 {
		t.Fatalf("keyboard inset = %.0f, want 200", got)
	}
	s.SetKeyboardAvoidance(false)
	s.ValidateLayout()
	if got := s.ContentRect().Height; got != 520 {
		t.Fatalf("content height after disabling avoidance = %.0f, want 520", got)
	}
}

func TestKeyboardRevealsFocusedField(t *testing.T) {
	s := New(Options{Style: Android, Title: "App"})
	p := NewPage("Home", "Home", "grid")
	pane := widgets.NewScrollPane()
	content := meui.NewPanel()
	pane.SetContent(content)
	pane.SetContentSize(300, 1000)
	p.AddChild(pane)
	s.AddChild(p)
	s.SetFrameRect(graphics.NewRect(0, 0, 360, 640))
	s.ValidateLayout()

	field := widgets.NewTextField()
	content.AddChild(field)
	field.SetFrameRect(graphics.NewRect(0, 500, 240, 40))

	root := meui.NewWindow()
	root.SetFrameRect(graphics.NewRect(0, 0, 360, 640))
	s.SetRoot(root)
	root.SetFocusedChild(field)
	s.SetInsets(platform.Insets{Keyboard: 200})

	if got := pane.ScrollY(); got < 200 || got > 260 {
		t.Fatalf("focused field scroll = %.0f, want about 232", got)
	}
}

func TestSafeAreaCanBeDisabled(t *testing.T) {
	s := build(t, Android, 360, 640, platform.Insets{Top: 24, Right: 16, Bottom: 20, Left: 16})
	s.SetSafeArea(false)
	if got := s.ContentRect().Width; got != 360 {
		t.Fatalf("content width without safe area = %.0f, want 360", got)
	}
	if got := s.Pages()[0].FrameRect().X; got != 0 {
		t.Fatalf("page x without safe area = %.0f, want 0", got)
	}
}

func TestCompactWidth(t *testing.T) {
	s := build(t, Android, 800, 900, platform.Insets{})
	if got := s.Pages()[0].FrameRect().X; got != 80 {
		t.Fatalf("default tablet page x = %.0f, want rail at 80", got)
	}
	s.SetCompactWidth(1000)
	if got := s.Pages()[0].FrameRect().X; got != 0 {
		t.Fatalf("page x after compact override = %.0f, want 0", got)
	}
	if got := s.ContentRect().Width; got != 800 {
		t.Fatalf("content width after compact override = %.0f, want 800", got)
	}
}

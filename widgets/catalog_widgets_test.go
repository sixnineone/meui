package widgets

import (
	"testing"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/theme"
)

func catalogCanvas(w, h int) *graphics.Canvas {
	return graphics.NewCanvas(graphics.NewSoftDevice(w, h))
}

func TestCatalogSimpleControls(t *testing.T) {
	canvas := catalogCanvas(600, 400)
	rect := graphics.NewRect(0, 0, 600, 400)

	crumb := NewBreadcrumbBar()
	crumb.SetItems("Home", "Projects", "MeUI")
	crumb.SetFrameRect(graphics.NewRect(10, 10, 300, 28))
	picked := -1
	crumb.OnSelect = func(i int) { picked = i }
	crumb.Paint(canvas, crumb.FrameRect())
	crumb.OnMouseDown(30, 20, 0)
	if picked != 0 {
		t.Fatalf("breadcrumb selected %d", picked)
	}

	seg := NewSegmentedControl()
	seg.SetItems("Day", "Week", "Month")
	seg.SetFrameRect(graphics.NewRect(10, 50, 300, 32))
	got := -1
	seg.OnChange = func(i int) { got = i }
	seg.Paint(canvas, seg.FrameRect())
	seg.OnMouseDown(210, 60, 0)
	if got != 2 {
		t.Fatalf("segment selected %d", got)
	}

	pager := NewPagination()
	pager.SetPages(10)
	pager.SetFrameRect(graphics.NewRect(10, 90, 320, 32))
	page := 0
	pager.OnChange = func(n int) { page = n }
	pager.Paint(canvas, pager.FrameRect())
	pager.OnKeyDown(platform.KeyRight, 0)
	if page != 2 && pager.Page != 2 {
		t.Fatalf("pagination page=%d", pager.Page)
	}

	split := NewSplitButton()
	split.SetText("Deploy")
	split.SetFrameRect(graphics.NewRect(10, 130, 160, 32))
	clicked, menu := false, false
	split.OnClick = func() { clicked = true }
	split.OnDropdown = func() { menu = true }
	split.Paint(canvas, split.FrameRect())
	split.OnMouseDown(20, 140, 0)
	split.OnMouseUp(20, 140, 0)
	if !clicked {
		t.Fatal("split main click missing")
	}
	split.OnMouseDown(155, 140, 0)
	split.OnMouseUp(155, 140, 0)
	if !menu {
		t.Fatal("split dropdown click missing")
	}

	banner := NewBanner()
	banner.Text = "Saved"
	banner.Action = "Undo"
	banner.SetFrameRect(graphics.NewRect(10, 170, 400, 40))
	acted := false
	banner.OnAction = func() { acted = true }
	banner.Paint(canvas, banner.FrameRect())
	ar := banner.actionRect()
	banner.OnMouseDown(ar.X+ar.Width/2, ar.Y+ar.Height/2, 0)
	if !acted {
		t.Fatal("banner action missing")
	}

	empty := NewEmptyState()
	empty.Title = "Nothing here"
	empty.Description = "Create the first item"
	empty.Action = "Create"
	empty.SetFrameRect(graphics.NewRect(10, 220, 400, 160))
	empty.Paint(canvas, empty.FrameRect())
	empty.OnAction = func() { acted = true }
	empty.OnMouseDown(200, 220+empty.FrameRect().Height/2+36, 0)
	if !acted {
		t.Fatal("empty state action missing")
	}

	skel := NewSkeleton()
	skel.Lines = 3
	skel.SetFrameRect(graphics.NewRect(10, 390, 300, 60))
	skel.Paint(canvas, skel.FrameRect())
	_ = rect
}

func TestCatalogTagInput(t *testing.T) {
	tag := NewTagInput()
	tag.SetFrameRect(graphics.NewRect(0, 0, 400, 36))
	tag.SetFocused(true)
	var tags []string
	tag.OnChange = func(v []string) { tags = v }
	tag.OnCharacter('r')
	tag.OnCharacter('e')
	tag.OnCharacter('d')
	tag.OnKeyDown(platform.KeyReturn, 0)
	if len(tags) != 1 || tags[0] != "red" {
		t.Fatalf("tags=%v", tags)
	}
	tag.SetTags([]string{"red", "blue"})
	f := catalogFont(theme.DefaultTheme.FontSizeSmall, false)
	tag.OnMouseDown(6+tag.chipWidth("red", f)-10, 10, 0)
	if len(tag.Tags()) != 1 || tag.Tags()[0] != "blue" {
		t.Fatalf("after remove=%v", tag.Tags())
	}
}

func TestCatalogNotifications(t *testing.T) {
	n := NewNotificationCenter()
	n.SetFrameRect(graphics.NewRect(0, 0, 500, 300))
	n.Push("Build", "Finished", "success")
	n.Push("Warning", "Disk almost full", "warning")
	dismissed := -1
	n.OnDismiss = func(i int) { dismissed = i }
	n.OnMouseDown(470, 20, 0)
	if len(n.Notifications) != 1 || dismissed != 0 {
		t.Fatalf("notifications=%d dismissed=%d", len(n.Notifications), dismissed)
	}
}

func TestCatalogCommandPalette(t *testing.T) {
	c := NewCommandPalette()
	c.SetFrameRect(graphics.NewRect(0, 0, 800, 600))
	ran := ""
	c.SetItems([]CommandPaletteItem{
		{Title: "Open file", Detail: "Ctrl+O", Run: func() { ran = "open" }},
		{Title: "New window", Detail: "Ctrl+N", Run: func() { ran = "new" }},
	})
	c.Open()
	c.OnCharacter('n')
	c.OnCharacter('e')
	c.OnCharacter('w')
	c.OnKeyDown(platform.KeyReturn, 0)
	if ran != "new" {
		t.Fatalf("palette ran %q", ran)
	}
	if c.IsOpen() {
		t.Fatal("palette did not close")
	}
}

func TestCatalogStepperDateRangeAndForms(t *testing.T) {
	step := NewStepper("Account", "Billing", "Review")
	step.SetFrameRect(graphics.NewRect(0, 0, 500, 60))
	got := -1
	step.OnChange = func(i int) { got = i }
	step.Next()
	if step.Current != 1 || got != 1 {
		t.Fatalf("stepper current=%d got=%d", step.Current, got)
	}

	dr := NewDateRangePicker()
	dr.SetFrameRect(graphics.NewRect(0, 0, 300, 280))
	dr.SetRange(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local), time.Time{})
	dr.selecting = true
	r := dr.dayRect(10)
	dr.OnMouseDown(r.X+r.Width/2, r.Y+r.Height/2, 0)
	if !dr.HasEnd || dr.End.Day() != 10 {
		t.Fatalf("range end=%v has=%v", dr.End, dr.HasEnd)
	}

	field := NewFormFieldGroup("Email")
	field.Required = true
	tf := NewTextField()
	tf.SetFrameRect(graphics.NewRect(0, 0, 200, 28))
	field.SetFrameRect(graphics.NewRect(0, 0, 240, 80))
	field.SetContent(tf)
	if field.Validate() {
		t.Fatal("empty required field validated")
	}
	tf.SetText("a@b.c")
	if !field.Validate() {
		t.Fatal("filled field failed validation")
	}

	summary := NewValidationSummary()
	summary.SetErrors("Email is required", "Password too short")
	summary.SetFrameRect(graphics.NewRect(0, 0, 300, 80))
	picked := -1
	summary.OnSelect = func(i int) { picked = i }
	summary.OnMouseDown(20, 30, 0)
	if picked != 0 {
		t.Fatalf("validation row=%d", picked)
	}
}

func TestCatalogMultiSelectAndTransfer(t *testing.T) {
	ms := NewMultiSelectComboBox("Alpha", "Beta", "Gamma")
	ms.SetFrameRect(graphics.NewRect(0, 0, 240, ms.PreferredHeight()+80))
	ms.OnMouseDown(20, 10, 0)
	ms.OnMouseDown(20, 38+24+10, 0)
	vals := ms.SelectedValues()
	if len(vals) != 1 || vals[0] != "Beta" {
		t.Fatalf("multiselect=%v", vals)
	}

	tr := NewTransferList()
	tr.Available = []string{"one", "two"}
	tr.Chosen = []string{"three"}
	tr.SetFrameRect(graphics.NewRect(0, 0, 500, 200))
	tr.selLeft = 0
	tr.OnMouseDown(240, 100, 0)
	if len(tr.Available) != 1 || len(tr.Chosen) != 2 {
		t.Fatalf("transfer available=%v chosen=%v", tr.Available, tr.Chosen)
	}
}

func TestCatalogLocalGeometry(t *testing.T) {
	dr := NewDateRangePicker()
	dr.SetFrameRect(graphics.NewRect(0, 0, 300, 240))
	if r := dr.dayRect(1); r.X < 0 || r.Y < 0 || r.X > 300 || r.Y > 240 {
		t.Fatalf("date day rect escaped local frame: %+v", r)
	}
	cp := NewCommandPalette()
	cp.SetFrameRect(graphics.NewRect(0, 0, 800, 600))
	if r := cp.panelRect(); r.X < 0 || r.Y < 0 || r.X+r.Width > 800 || r.Y+r.Height > 600 {
		t.Fatalf("palette panel escaped local frame: %+v", r)
	}
}

func TestCommandPaletteHiddenWhenClosed(t *testing.T) {
	c := NewCommandPalette()
	if c.Visible() {
		t.Fatal("closed palette must not cover or swallow pointer input")
	}
	c.Open()
	if !c.Visible() {
		t.Fatal("open palette must be visible")
	}
	c.Close()
	if c.Visible() {
		t.Fatal("closed palette stayed visible")
	}
}

func TestCatalogMultiSelectExpandsAndCycles(t *testing.T) {
	ms := NewMultiSelectComboBox("Alpha", "Beta")
	ms.SetFrameRect(graphics.NewRect(0, 0, 240, 34))
	ms.OnMouseDown(20, 10, 0)
	if !ms.Open || ms.FrameRect().Height <= 34 {
		t.Fatalf("multiselect did not expand: open=%v h=%.0f", ms.Open, ms.FrameRect().Height)
	}
	ms.OnMouseDown(20, 38+12, 0)
	if vals := ms.SelectedValues(); len(vals) != 1 || vals[0] != "Alpha" {
		t.Fatalf("multiselect option=%v", vals)
	}
	ms.OnKeyDown(platform.KeyEscape, 0)
	if ms.FrameRect().Height != 34 {
		t.Fatalf("multiselect did not collapse: %.0f", ms.FrameRect().Height)
	}
}

func TestCatalogPointerDragsAndClicks(t *testing.T) {
	rs := NewRangeSlider()
	rs.SetRange(0, 100, 20, 80)
	rs.SetFrameRect(graphics.NewRect(0, 0, 300, 40))
	rs.OnMouseDown(rs.thumbX(rs.High, rs.FrameRect()), 20, 0)
	rs.OnMouseMove(rs.thumbX(90, rs.FrameRect()), 20)
	rs.OnMouseUp(0, 0, 0)
	if rs.High < 85 || rs.High > 95 {
		t.Fatalf("range high=%.1f", rs.High)
	}
	p := NewPagination()
	p.SetPages(10)
	p.SetFrameRect(graphics.NewRect(0, 0, 320, 32))
	items := p.pageList()
	cell := float32(34)
	startX := p.FrameRect().X + (p.FrameRect().Width-float32(len(items))*cell)/2
	last := len(items) - 1
	p.OnMouseDown(startX+float32(last)*cell+12, 16, 0)
	if p.Page != 2 {
		t.Fatalf("pagination page=%d", p.Page)
	}
	cp := NewCommandPalette()
	cp.SetFrameRect(graphics.NewRect(0, 0, 800, 600))
	ran := ""
	cp.SetItems([]CommandPaletteItem{{Title: "One", Run: func() { ran = "one" }}})
	cp.Open()
	pr := cp.panelRect()
	cp.OnMouseDown(pr.X+20, pr.Y+60, 0)
	if ran != "one" {
		t.Fatalf("palette click run=%q", ran)
	}
}

func TestCatalogOffsetParentHitCoordinates(t *testing.T) {
	vs := NewValidationSummary()
	vs.SetErrors("one", "two")
	vs.SetFrameRect(graphics.NewRect(100, 80, 300, 80))
	picked := -1
	vs.OnSelect = func(i int) { picked = i }
	vs.OnMouseDown(20, 30, 0)
	if picked != 0 {
		t.Fatalf("offset validation picked=%d", picked)
	}
}

func TestCatalogOffsetMenusAndCards(t *testing.T) {
	ms := NewMultiSelectComboBox("A", "B")
	ms.SetFrameRect(graphics.NewRect(200, 100, 240, 34))
	ms.OnMouseDown(20, 10, 0)
	if ms.FrameRect().X != 200 || ms.FrameRect().Y != 100 {
		t.Fatalf("multiselect moved on open: %+v", ms.FrameRect())
	}
	ms.OnMouseDown(20, 50, 0)
	if len(ms.SelectedValues()) != 1 {
		t.Fatalf("offset multiselect selection=%v", ms.SelectedValues())
	}
	nc := NewNotificationCenter()
	nc.SetFrameRect(graphics.NewRect(100, 80, 500, 300))
	nc.Push("T", "B", "info")
	nc.OnMouseDown(500-12, 18, 0)
	if len(nc.Notifications) != 0 {
		t.Fatal("offset notification did not dismiss")
	}
}

func TestMultiSelectOverlayPopup(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 600, 400))
	ms := NewMultiSelectComboBox("A", "B")
	ms.SetFrameRect(graphics.NewRect(40, 30, 240, 34))
	win.AddChild(ms)
	ms.OnMouseDown(20, 10, 0)
	if ms.popupWidget == nil || ms.FrameRect().Height != 34 {
		t.Fatalf("overlay missing or field expanded: %v h=%.0f", ms.popupWidget, ms.FrameRect().Height)
	}
	if len(win.LayerManager.Layers) != 2 {
		t.Fatalf("layers=%d", len(win.LayerManager.Layers))
	}
	ms.popupWidget.OnMouseDown(10, 14, 0)
	if len(ms.SelectedValues()) != 1 || ms.SelectedValues()[0] != "A" {
		t.Fatalf("overlay selection=%v", ms.SelectedValues())
	}
	ms.closePopup()
	if len(win.LayerManager.Layers) != 0 {
		t.Fatalf("layers after close=%d", len(win.LayerManager.Layers))
	}
}

func TestMultiSelectPopupInsideScrollPane(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 700, 500))
	page := meui.NewPanel()
	page.SetFrameRect(graphics.NewRect(0, 0, 700, 500))
	win.AddChild(page)
	sp := NewScrollPane()
	sp.SetFrameless(true)
	sp.SetHitTestContent(true)
	sp.SetFrameRect(graphics.NewRect(20, 20, 660, 460))
	page.AddChild(sp)
	content := meui.NewPanel()
	content.SetFrameRect(graphics.NewRect(0, 0, 640, 900))
	sp.SetContent(content)
	sp.SetContentSize(640, 900)
	ms := NewMultiSelectComboBox("A", "B")
	ms.SetFrameRect(graphics.NewRect(300, 200, 240, 34))
	content.AddChild(ms)
	win.ValidateLayout()
	ms.OnMouseDown(20, 10, 0)
	if ms.popupWidget == nil || len(win.LayerManager.Layers) != 2 {
		t.Fatalf("popup=%v layers=%d", ms.popupWidget, len(win.LayerManager.Layers))
	}
	fr := ms.popupWidget.FrameRect()
	if fr.X < 0 || fr.Y < 0 || fr.X > 700 || fr.Y > 500 {
		t.Fatalf("popup frame outside window: %+v", fr)
	}
}

func TestSplitButtonPopup(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 600, 400))
	sb := NewSplitButton()
	sb.SetText("Deploy")
	sb.Items = []string{"Staging", "Production"}
	sb.SetFrameRect(graphics.NewRect(100, 50, 160, 32))
	win.AddChild(sb)
	sb.SetFrameRect(graphics.NewRect(100, 50, 160, 32))
	sb.OnMouseDown(250, 66, 0)
	sb.OnMouseUp(250, 66, 0)
	if sb.popupWidget == nil || len(win.LayerManager.Layers) != 2 {
		t.Fatalf("split popup=%v layers=%d", sb.popupWidget, len(win.LayerManager.Layers))
	}
	if fr := sb.popupWidget.FrameRect(); fr.Y < 80 || fr.X != 100 {
		t.Fatalf("split popup frame=%+v", fr)
	}
	selected := -1
	sb.OnSelect = func(i int) { selected = i }
	sb.popupWidget.OnMouseDown(10, 14, 0)
	if selected != 0 || sb.popupWidget != nil {
		t.Fatalf("split selection=%d popup=%v", selected, sb.popupWidget)
	}
}

func TestSplitButtonPopupHover(t *testing.T) {
	win := meui.NewWindow()
	win.SetFrameRect(graphics.NewRect(0, 0, 600, 400))
	sb := NewSplitButton()
	sb.Items = []string{"One", "Two"}
	sb.SetFrameRect(graphics.NewRect(100, 50, 160, 32))
	win.AddChild(sb)
	sb.SetFrameRect(graphics.NewRect(100, 50, 160, 32))
	sb.OnMouseDown(250, 66, 0)
	sb.OnMouseUp(250, 66, 0)
	if sb.popupWidget == nil {
		t.Fatal("no popup")
	}
	sb.popupWidget.OnMouseMove(10, 14)
	if sb.popupWidget.hover != 0 {
		t.Fatalf("hover=%d", sb.popupWidget.hover)
	}
	sb.popupWidget.OnMouseMove(10, 44)
	if sb.popupWidget.hover != 1 {
		t.Fatalf("hover=%d", sb.popupWidget.hover)
	}
}

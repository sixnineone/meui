package widgets

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

func TestDesktopShellWidgetsAreKeyboardReachable(t *testing.T) {
	menu := NewMenuBar()
	if !menu.Focusable() || menu.TabIndex() < 0 {
		t.Fatal("menu bar is not in the tab order")
	}
	if !NewNavigationRail().Focusable() {
		t.Fatal("navigation rail is not focusable")
	}
	if !NewTabStrip().Focusable() {
		t.Fatal("tab strip is not focusable")
	}
	if !NewTabPanel().Focusable() {
		t.Fatal("tab panel is not focusable")
	}
}

func TestMenuBarKeyboardOpensAndCloses(t *testing.T) {
	m := NewMenuBar()
	m.AddMenu("File", []MenuItem{{Label: "Quit", Enabled: true}})
	if !m.OnKeyDown(platform.KeyDown, 0) || m.activeMenu != 0 {
		t.Fatalf("Down did not open the first menu (active=%d)", m.activeMenu)
	}
	if !m.OnKeyDown(platform.KeyEscape, 0) || m.activeMenu != -1 {
		t.Fatalf("Escape did not close the menu (active=%d)", m.activeMenu)
	}
}

func TestNavigationRailKeyboardSkipsDisabled(t *testing.T) {
	r := NewNavigationRail()
	r.SetItems([]NavigationBarItem{
		{Label: "Home"},
		{Label: "Team", Disabled: true},
		{Label: "Billing"},
	})
	r.SetSelected(0)
	r.OnKeyDown(platform.KeyDown, 0)
	if r.Selected() != 2 {
		t.Fatalf("Down selected %d, want the enabled Billing item", r.Selected())
	}
	r.OnKeyDown(platform.KeyUp, 0)
	if r.Selected() != 0 {
		t.Fatalf("Up selected %d, want Home", r.Selected())
	}
	r.OnKeyDown(platform.KeyEnd, 0)
	if r.Selected() != 2 {
		t.Fatalf("End selected %d, want Billing", r.Selected())
	}
}

func TestMenuBarAndRailAccessibilityActions(t *testing.T) {
	root := meui.NewWindow()
	menu := NewMenuBar()
	menu.SetFrameRect(graphics.NewRect(0, 0, 300, 28))
	menu.AddMenu("File", []MenuItem{{Label: "Quit", Enabled: true}})
	root.AddChild(menu)

	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var menuID string
	for _, n := range nodes {
		if n.Role == "menu" {
			menuID = n.ID
		}
	}
	if menuID == "" {
		t.Fatalf("menu bar item missing: %#v", nodes)
	}
	if !meui.PerformAccessibilityAction(root, menuID, platform.AccessibilityActivate) {
		t.Fatal("menu activation failed")
	}
	if menu.activeMenu != 0 {
		t.Fatalf("active menu = %d", menu.activeMenu)
	}

	rail := NewNavigationRail()
	rail.SetFrameRect(graphics.NewRect(0, 0, 80, 300))
	rail.SetItems([]NavigationBarItem{{Label: "Home"}, {Label: "Team"}})
	root.AddChild(rail)
	nodes, _ = meui.AccessibilityTreeWithIndex(root)
	var railID string
	for _, n := range nodes {
		if n.Role == "tab" && n.Label == "Team" {
			railID = n.ID
		}
	}
	if railID == "" {
		t.Fatalf("rail item missing: %#v", nodes)
	}
	if !meui.PerformAccessibilityAction(root, railID, platform.AccessibilityActivate) {
		t.Fatal("rail activation failed")
	}
	if rail.Selected() != 1 {
		t.Fatalf("rail selected = %d", rail.Selected())
	}
}

func TestDataTableAndTreePageKeys(t *testing.T) {
	dt := NewDataTable()
	dt.SetFrameRect(graphics.NewRect(0, 0, 300, 140))
	dt.SetColumns([]DataColumn{{Label: "A"}})
	rows := make([]DataRow, 30)
	for i := range rows {
		rows[i] = DataRow{Cells: []DataCell{{Text: "x"}}}
	}
	dt.SetRows(rows)
	dt.SelectedRow = 0
	dt.OnKeyDown(platform.KeyPageDown, 0)
	if dt.SelectedRow <= 0 {
		t.Fatalf("PageDown selected %d", dt.SelectedRow)
	}
	dt.OnKeyDown(platform.KeyEnd, 0)
	if dt.SelectedRow != 29 {
		t.Fatalf("End selected %d", dt.SelectedRow)
	}

	tree := NewTree()
	tree.SetFrameRect(graphics.NewRect(0, 0, 200, 160))
	root := &TreeNode{Label: "root", Expanded: true}
	for i := 0; i < 5; i++ {
		root.Children = append(root.Children, &TreeNode{Label: "node"})
	}
	tree.SetRoot(root)
	tree.SelectedIndex = 0
	tree.OnKeyDown(platform.KeyEnd, 0)
	if tree.SelectedIndex != 5 {
		t.Fatalf("tree End selected %d, want 5", tree.SelectedIndex)
	}
	tree.OnKeyDown(platform.KeyHome, 0)
	if tree.SelectedIndex != 0 {
		t.Fatalf("tree Home selected %d, want 0", tree.SelectedIndex)
	}
}

func TestSplitViewKeyboardAndAccessibility(t *testing.T) {
	split := NewSplitView()
	split.SetFrameRect(graphics.NewRect(0, 0, 400, 200))
	if !split.Focusable() {
		t.Fatal("split view is not focusable")
	}
	moved := float32(0)
	split.SetOnSplitMoved(func(pos float32) { moved = pos })
	split.OnKeyDown(platform.KeyRight, 0)
	if split.SplitPosition <= 0.5 || moved <= 0.5 {
		t.Fatalf("Right split=%v callback=%v", split.SplitPosition, moved)
	}
	before := split.SplitPosition
	split.OnKeyDown(platform.KeyRight, platform.ModShift)
	if split.SplitPosition-before >= 0.05 {
		t.Fatalf("Shift+Right step = %v", split.SplitPosition-before)
	}

	root := meui.NewWindow()
	root.AddChild(split)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var id string
	for _, n := range nodes {
		if n.Role == "splitter" {
			id = n.ID
		}
	}
	if id == "" {
		t.Fatalf("splitter node missing: %#v", nodes)
	}
	before = split.SplitPosition
	if !meui.PerformAccessibilityAction(root, id, platform.AccessibilityDecrement) {
		t.Fatal("splitter decrement failed")
	}
	if split.SplitPosition >= before {
		t.Fatalf("decrement did not move split: %v -> %v", before, split.SplitPosition)
	}
}

func TestStatusProgressAndSpinBoxSemantics(t *testing.T) {
	root := meui.NewWindow()
	status := NewStatusBar()
	status.SetSections([]string{"connected", "12 runs"})
	status.SetFrameRect(graphics.NewRect(0, 0, 400, 24))
	root.AddChild(status)

	progress := NewProgressBar()
	progress.SetValue(25)
	progress.SetFrameRect(graphics.NewRect(0, 30, 200, 8))
	root.AddChild(progress)

	spin := NewSpinBox()
	spin.SetFrameRect(graphics.NewRect(0, 50, 100, 28))
	spin.SetValue(5)
	root.AddChild(spin)

	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var spinID string
	seen := map[string]bool{}
	for _, n := range nodes {
		seen[n.Role] = true
		if n.Role == "spinbutton" {
			spinID = n.ID
		}
	}
	if !seen["status"] || !seen["progressbar"] || spinID == "" {
		t.Fatalf("roles = %v nodes=%#v", seen, nodes)
	}
	if !meui.PerformAccessibilityAction(root, spinID, platform.AccessibilityIncrement) {
		t.Fatal("spin increment failed")
	}
	if spin.Value != 6 {
		t.Fatalf("spin value = %v, want 6", spin.Value)
	}
}

func TestToolBarPublishesButtons(t *testing.T) {
	root := meui.NewWindow()
	toolbar := NewToolBar()
	toolbar.SetFrameRect(graphics.NewRect(0, 0, 300, 40))
	clicked := 0
	toolbar.AddButton("Run", "")
	btn := toolbar.toolsets[0].Widgets[0].(*Button)
	btn.SetOnClicked(func() { clicked++ })
	root.AddChild(toolbar)
	nodes, _ := meui.AccessibilityTreeWithIndex(root)
	var id string
	for _, n := range nodes {
		if n.Role == "button" && n.Label == "Run" {
			id = n.ID
		}
	}
	if id == "" {
		t.Fatalf("toolbar button missing: %#v", nodes)
	}
	if !meui.PerformAccessibilityAction(root, id, platform.AccessibilityActivate) {
		t.Fatal("toolbar activation failed")
	}
	if clicked != 1 {
		t.Fatalf("toolbar callback fired %d times", clicked)
	}
}

func TestToolBarKeyboardActivatesButton(t *testing.T) {
	toolbar := NewToolBar()
	toolbar.SetFrameRect(graphics.NewRect(0, 0, 300, 40))
	clicked := 0
	toolbar.AddButton("Run", "")
	btn := toolbar.toolsets[0].Widgets[0].(*Button)
	btn.SetOnClicked(func() { clicked++ })
	if !toolbar.Focusable() {
		t.Fatal("toolbar is not focusable")
	}
	if !toolbar.OnKeyDown(platform.KeyRight, 0) {
		t.Fatal("Right was not accepted")
	}
	if !toolbar.OnKeyDown(platform.KeyReturn, 0) || clicked != 1 {
		t.Fatalf("Enter activated %d times", clicked)
	}
}

func TestDataTableCopiesSelectedRow(t *testing.T) {
	old := platform.GlobalClipboard
	platform.GlobalClipboard = &platform.Clipboard{}
	defer func() { platform.GlobalClipboard = old }()
	dt := NewDataTable()
	dt.SetColumns([]DataColumn{{Label: "A"}, {Label: "B"}})
	dt.SetRows([]DataRow{{Cells: []DataCell{{Text: "one"}, {Text: "two"}}}})
	dt.SelectedRow = 0
	if !dt.OnKeyDown(platform.KeyC, platform.ModCtrl) {
		t.Fatal("Ctrl+C was not accepted")
	}
	if got := platform.GlobalClipboard.GetText(); got != "one\ttwo" {
		t.Fatalf("clipboard = %q", got)
	}
}

func TestDataTableMultiSelect(t *testing.T) {
	old := platform.GlobalClipboard
	platform.GlobalClipboard = &platform.Clipboard{}
	defer func() { platform.GlobalClipboard = old }()
	dt := NewDataTable()
	dt.MultiSelect = true
	dt.SetColumns([]DataColumn{{Label: "A"}})
	dt.SetRows([]DataRow{
		{Cells: []DataCell{{Text: "zero"}}},
		{Cells: []DataCell{{Text: "one"}}},
		{Cells: []DataCell{{Text: "two"}}},
	})
	dt.ToggleRowSelection(0)
	dt.ToggleRowSelection(2)
	if !dt.IsRowSelected(0) || !dt.IsRowSelected(2) || dt.IsRowSelected(1) {
		t.Fatalf("selection map = %#v", dt.SelectedRows)
	}
	if got := dt.SelectedRowIndices(); len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatalf("rows = %v", got)
	}
	if !dt.OnKeyDown(platform.KeyC, platform.ModCtrl) {
		t.Fatal("copy rejected")
	}
	if got := platform.GlobalClipboard.GetText(); got != "zero\ntwo" {
		t.Fatalf("clipboard = %q", got)
	}

	dt.SelectedRow = 1
	dt.selectionAnchor = 1
	dt.SelectedRows = map[int]bool{}
	dt.OnKeyDown(platform.KeyDown, platform.ModShift)
	if !dt.IsRowSelected(1) || !dt.IsRowSelected(2) {
		t.Fatalf("shift range missing: %#v", dt.SelectedRows)
	}

	dt.OnKeyDown(platform.KeyA, platform.ModCtrl)
	if len(dt.SelectedRows) != 3 {
		t.Fatalf("Ctrl+A selected %d rows", len(dt.SelectedRows))
	}
}

func TestTabPanelOverflowArrowsScroll(t *testing.T) {
	tp := NewTabPanel()
	for i := 0; i < 12; i++ {
		tp.AddTab("A long tab title", NewLabel().SetText("x"))
	}
	tp.SetFrameRect(graphics.NewRect(0, 0, 360, 240))
	dev := graphics.NewSoftDevice(360, 240)
	tp.Paint(graphics.NewCanvas(dev), graphics.NewRect(0, 0, 360, 240))
	if !tp.showScrollR {
		t.Fatal("wide tab set did not expose the right overflow arrow")
	}
	before := tp.scrollOffset
	if !tp.OnMouseDown(350, 10, 0) {
		t.Fatal("right overflow arrow did not accept the press")
	}
	if tp.scrollOffset <= before {
		t.Fatalf("scroll offset did not advance: %v -> %v", before, tp.scrollOffset)
	}
}

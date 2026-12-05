# Desktop widget quality pass

Started 2026-12-04 from the enterprise console audit. This is an internal
quality record, not a product-status claim in the README.

## Method

- Read keyboard/focus/accessibility handlers for the widget surface.
- Ran `go test ./widgets` (40.5% statement coverage at the start) and the
  admin/ops example tests.
- Rendered the **wired** consoles with `-shot` at 1024×768 and 1440×900.
- Reproduced theme scaling through `Window.SetDisplayScale`.

The widget suite passes; coverage is uneven. At the start, MenuBar, Toolbar,
Tooltip, GroupBox, DockPanel, MDI and ProgressBar had 0% statement coverage.

## Landed

### DPI/type scale (v0.5.42)

- `theme.ScaleFonts` is idempotent.
- Scale 1 is a no-op; previously the first desktop frame shrank the default
  type scale.
- Base font size is scaled from its design size instead of set to 8px.
- Tests: `theme/scale_test.go`, `scale_test.go`.

Policy is documented in [`dpi-policy.md`](dpi-policy.md); a real 2x display run
is still required and is recorded as unverified.

### DataTable horizontal scrolling (v0.5.43, v0.5.46)

- Fixed-width columns larger than the viewport now get an H scrollbar.
- Header, rows, hit testing, cell widgets, drag/reorder and resize honor the
  horizontal offset.
- Offsets clamp immediately after a viewport change.
- Test: `TestDataTableHorizontalScrollsFixedColumns`.

### Responsive enterprise consoles (examples v0.1.50–v0.1.52)

`admin.qml` and `ops.qml` now use parent anchors and nested panes instead of a
fixed 1280-wide canvas:

- admin: rail + flexible table + fixed detail pane + bottom status;
- ops: rail/sidebar + flexible runs table + inspector + log strip + status;
- both fit at 1024×768 and fill 1440×900;
- the H scrollbar exposes the clipped columns at 1024;
- filtering preserves the selected member/run when it is still present and
  clears the detail pane when it is filtered away.

The imported `examples/enterprise` kitchen sink is **not** part of this pass;
it still has a fixed property panel and clipped tab/content edges.

### Shell keyboard/focus (v0.5.44)

- MenuBar is a tab stop; Enter/Down/Space opens the first menu; Escape closes.
- NavigationRail moves with Up/Down/Home/End, skips disabled items, and has a
  focus ring.
- TabPanel/TabStrip are tab stops with focus rings.
- DataTable and Tree support PageUp/PageDown; Tree adds Home/End.
- Tests: `widgets/desktop_shell_test.go`.

### Enterprise accessibility (v0.5.45)

- DataTable publishes columnheaders, gridcells, selection and activation.
- Tree publishes visible treeitems, selection, expansion/checked state and
  activation.
- MenuBar publishes a `menubar` with virtual menus.
- NavigationRail publishes a navigation container with virtual tabs.
- Tests: `widgets/accessibility_enterprise_test.go` and
  `widgets/desktop_shell_test.go`.

### Density/selection follow-up (examples v0.1.54)

Admin and ops rebuilds now preserve the selected row across a search/filter
when the same member or run remains, and clear the inspector when it does not.
Tests: `TestFilterPreservesTheSelectedMember`,
`TestFilterPreservesTheSelectedRun`.

### ToolBar (v0.5.51)

- Keyboard arrows/Home/End select a tool, Enter/Space activates it, and focus
  draws around the selected tool.
- ToolBar publishes virtual buttons for screen readers; icon-only buttons use
  the icon name as their fallback label.
- Removed unconditional `DBG` console printing from mouse/drag paths.

### Copy (v0.5.52)

- Ctrl+C on a DataTable copies the selected row as tab-separated cells.

### Enterprise placeholder

- The imported enterprise demo no longer says `Loading...` forever in its
  property panel; it says `Select a component to inspect`.

### Empty state and focus rings (v0.5.47)

- DataTable has `EmptyText` (default `No rows`) instead of a bare rectangle.
- DataTable and Tree draw a focus ring for the keyboard-focused row.
- Tree invalidates its cache on focus/blur so the ring is not baked stale.

## Desktop contract tests

`comments` are not enough: admin/ops now assert that the table grows with the
window and the status bar matches the window width at 1024 and 1440. Core tests
cover focus modality, DPI scaling, horizontal scrolling, multi-select, copy,
focus rings and enterprise semantics.

## Final status

Completed through `meui` v0.5.76, `meui-gl` v0.5.21 and `meui-examples` v0.1.84:

- DPI/theme scaling policy and regression tests.
- Responsive admin/ops consoles and the enterprise kitchen sink at full
  desktop width; the 1100×750 kitchen sink exposes extra tabs through the
  themed overflow arrows.
- Shell keyboard/focus and accessibility for MenuBar, NavigationRail, tabs,
  DataTable, Tree, SplitView and ToolBar.
- Keyboard-visible focus rings.
- DataTable horizontal scroll, density, empty state, copy, multi-select and
  stable row-key selection.
- Desktop layout contracts at 1024/1280/1440 and theme/input tests at 1x/2x.

Typography and crispness evidence is in
[`text-crispness.md`](text-crispness.md).

One hardware-only item remains explicitly **unverified**: a real 2x display
run. The policy and 1x/2x logic are in [`dpi-policy.md`](dpi-policy.md); it is
not claimed as hardware-validated.

Secondary polish still open: tooltips on keyboard focus, and a default
enterprise window large enough that its overflow arrows are not needed.

# Changelog

All notable changes to MeUI are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions are pre-1.0.

## [Unreleased]

### Fixed — Android system bars, keyboard, toggles (2026-12-14)
- System bars visible by default: no `SDL_WINDOW_FULLSCREEN` on Android
  (was IMMERSIVE_STICKY hiding clock/battery), default action bar hidden,
  transparent bar colors, edge-to-edge enabled by default in `AddWindow`.
- Soft keyboard appears and types on Android (lazy SDL text-input start,
  touch-synth sync hook, focus descent through wrappers; see Fixed below).
- Fitted viewport cover-crop is top-anchored (titles never clipped).
- Switch/RadioButton commit on release-inside, not on press.


### Added — gesture arena + frame ticker + Qt-QML animations
- **Gesture arena** (`gestures.go`): Flutter-style negotiation per pointer
  (eager winner past slop, last-standing at close, first on sweep,
  hold/release for long-press) wired into `Window.HandleEvent` for touch
  profiles. `PressOwner` ancestors join as pan members; losing a tap
  cancels the armed press exactly once, centrally.
- **VelocityTracker**: least-squares fit over the last 100ms (Android
  model) replaces per-widget EMA smoothing in ScrollPane/ListView/
  DelegateListView and the SDL shim's touch recognizer. A stationary
  tail (>90ms) reports zero velocity.
- **Fling physics on the frame clock** (`TickerRegistry`, driven from
  `Window.Paint`): exponential decay integrated with real frame dt —
  the fixed 16ms `InvokeTaskAfter` fling timers are gone. Travel cap
  (50% viewport) and pause-safety preserved.
- **Event timestamps + pointer IDs**: `platform.Event.When/PointerID`
  stamped by the SDL pump (finger events carry real timestamps).
- **Qt-QML animations** (`animation_qml.go`, `qml/animations.go`):
  PropertyAnimation/NumberAnimation/ColorAnimation/PauseAnimation/
  SequentialAnimation/ParallelAnimation, `Behavior on <prop>` implicit
  animations, State/PropertyChanges + Transition application, and item
  `scale`/`rotation`/`transformOrigin` applied in paint. Parser accepts
  `Behavior on <prop> {}` (space in the type head).

### Fixed
- **Switch/RadioButton toggled on press**: both committed on mouse-down,
  so a scroll starting on the control flipped it. They now arm on press
  and commit on release-inside (CheckBox/ListItem semantics), with
  CancelPress disarming. Tests: TestSwitchTogglesOnReleaseInsideOnly,
  TestRadioSelectsOnReleaseInsideOnly.
- **Soft keyboard never appeared on Android**: three stacked faults.
  (1) SDL was started at window creation with a zero text-input rect;
  Android refused the 0x0 dummy edit and SDL marked the keyboard
  shown, so focus-driven starts were skipped (lazy start on mobile
  now, degenerate areas clamped). (2) Touch-synthesized mouse events
  bypassed the shim's deliver(), so syncTextInput never ran for taps
  (OnSyntheticMouse hook added). (3) NearestFocusable returned a
  focusable container ancestor (TabPanel) above the field, leaving
  focusedChild on the panel and TextInputArea inactive; a
  WantsTextInput descendant now wins. Regression tests:
  TestSyntheticMouseHookFires, TestTapFieldInsideFocusableContainerFocusesField.
- **Scroll regression (v0.9.0 device report)**: `arenaMove` closed the
  gesture arena on every move, resolving it on the first sub-slop move
  and rejecting the pan owner; `arenaMember.RejectGesture` then called
  the owner's full `CancelPress`, zeroing its press/pan state so no list
  scrolled. Arena now closes only on the slop-crossing move (eager pan
  win) or at pointer-up sweep, and tap rejection no longer cancels
  scroll owners. Regression test `TestArenaMoveDoesNotKillPan`.
- **Second scroll regression (device retest)**: when pan won, rejecting
  the tap member still sent the list a far-out `OnMouseUp`, clearing
  `pressActive` before the winning move arrived. Tap rejection is now
  skipped entirely for `PressOwner` widgets (both the fake up and
  `CancelPress`); owners cancel their own tap selection in their slop
  logic. Regression test `TestDelegateListViewWindowTouchScroll`, which
  drives the real `Window.HandleEvent` touch path.

- `App.AddWindow` seeds the backend framebuffer clear colour from the
  scene window's background (QML `Window.color`): SDL windows hardcoded
  navy `#1a1a2e`, which showed as a dead bar wherever a fitted scene
  did not paint.
- Fitted (cover) windows paint the design background under the scaled
  scene: the cropped edge showed the navy clear colour as a dead bar
  above fitted mobile scenes (Hummock).
- `mobile.Shell.Bind` no longer double-applies safe-area insets when
  the platform window's content rect already spans the surface (the
  Android adapter case): detected via ContentRect + non-zero insets
  instead of the root-frame-size heuristic alone, which also matched
  full-bleed roots and left a 2x-cutout gap above the app bar (Phone).


### Performance
- ASCII fast paths in text measurement: direct-indexed rune→index
  caches and a memoised ASCII-coverage check in `ForText` (was a
  per-rune cmap walk on every `TextWidth`).
- `FontImpl` kern/index caches are plain maps (UI-thread contract);
  removing the RWMutex round-trips that showed in profiles.
- `Panel.Paint`/`ValidateLayout` no longer format perf-timer names
  when perf metrics are disabled (the `Sprintf` was paid per widget
  per frame).


### Performance
- `graphics.FontImpl.TextWidth` memoises kern pairs per font/face, removing
  repeated freetype kern-table walks from label measurement on every frame
  (desktop parity bench: ~310fps wall with render-gl v0.3.22 fixes).


### Fixed
- `listRowHeight` now accepts QML integer values (the parser yields `int`, not
  `float64`), so authored delegate heights are honoured instead of silently
  falling back to 56px and squeezing rows. `DelegateListView` re-asserts the
  row frame on every paint.


### Fixed
- `DelegateListView` now clips every delegate row to its own rect, so a
  delegate whose artwork or text overflows its row height cannot bleed into
  the next row (the reported overlapping covers in a media library).


## [0.8.0] — 2026-12-13

### Added
- `platform.MediaPlayer` / `MediaPlayerFactory` streaming playback seam and
  `App.MediaPlayer()`. Backends that can stream (Android MediaPlayer/VideoView)
  implement the factory; others report an error and callers degrade.
- `Window.ActualSize()` and `Window.ContentToWindow()` for positioning native
  overlays (the Android video surface) inside a fitted QML scene.

## [0.7.3] — 2026-12-09

### Changed
- Fling distance cap reduced from 65% to 50% of the window height after
  physical-device feedback that momentum still carried too far.

## [0.7.2] — 2026-12-09

### Changed
- Fling velocity is cleared on a stationary move and rejected when the finger
  pauses before release, so a held drag cannot throw the content to the far
  end. Fling travel is capped at 50% of the window height.

## [0.7.1] — 2026-12-09

### Fixed
- Fixed-design QML viewports now scale to COVER the surface instead of
  letterboxing. This removes the white gutters on Hummock at the left, right
  and bottom while retaining the clip that prevents overflow.

## [0.7.0] — 2026-12-09

### Added
- QML `ListView` model/delegate support: one `delegate: Type { ... }` template
  repeated per model record, with `model.<field>` bindings and
  `DelegateListView`'s lazy visible-row window.
- `Repeater` for static model/delegate repetition into a parent layout.
- `ListItem.PrimaryText` / `SecondaryText` readback helpers.

### Changed
- List, delegate-list and ScrollPane flings are capped at 50% of the window
  height and reject stale velocity when a finger pauses before release.
- Window paint uses the QML `Window.color`/`SetBackground` ink for fitted
  letterboxing, so a fixed-design scene no longer gets white gutters.

## [0.6.7] — 2026-12-09

### Fixed
- A touch drag on a ListView is treated as a scroll, not a drag-and-drop
  reorder. The drag manager was consuming the move stream before the list
  could pan.

## [0.6.6] — 2026-12-09

### Fixed
- Soft-keyboard activation now requires an explicit `WantsTextInput()` opt-in.
- ListView owns touch drags, selects on release, flings, and hands off to an
  enclosing page at its edges.
- Added `Window.SetViewportFit` for fixed-design QML screens, with 3px bottom
  breathing room, plus 3px bottom breathing room in the mobile Shell.

## [0.5.88] — 2026-12-06

### Fixed
- SplitButton dropdown rows now track hover and paint a highlight.

## [0.5.87] — 2026-12-06

### Added
- SplitButton dropdown items and overlay menu. The primary half invokes
  OnClick; the arrow opens a real layer menu and reports OnSelect.

## [0.5.86] — 2026-12-06

### Fixed
- MultiSelectComboBox sets the overlay layer frame, so the menu opens under
  the field instead of at the window origin.
- Added `Window.DispatchMouseDown/Up/Move`, `DispatchKeyDown` and `DispatchRune`
  for window-level UI automation.

## [0.5.85] — 2026-12-06

### Added
- Accessibility nodes for FormFieldGroup, Skeleton and ScrollPane, completing
  role/label metadata across the composite catalog.

## [0.5.84] — 2026-12-06

### Added
- MultiSelectComboBox uses a real window-layer popup with a dismiss backdrop,
  so options paint above every sibling and outside clicks/wheel close it.
- Window-focus handoff for opened command palettes and popup dismissal.

## [0.5.83] — 2026-12-06

### Fixed
- MultiSelectComboBox dropdown is raised above siblings while open, and its
  hover/hit geometry is fully local.
- CommandPalette clears window focus when closed.
- DateRangePicker month navigation and ValidationSummary rows use local event
  coordinates when nested in offset/scroll parents.

## [0.5.82] — 2026-12-06

### Fixed
- CommandPalette requests window focus when opened, so its keyboard input
  works without every host wiring focus manually.
- ValidationSummary and the date-range picker use local event coordinates.
- DateRangePicker enters end-date selection when an open range is supplied.

## [0.5.81] — 2026-12-05

### Fixed
- MultiSelectComboBox expands its frame while its menu is open and restores it
  on close, so options are painted and hit-tested. Escape/outside clicks no
  longer move the field to the origin.
- Added pointer-regression coverage for RangeSlider drag, Pagination clicks and
  CommandPalette item clicks.

## [0.5.80] — 2026-12-05

### Fixed
- CommandPalette was a full-window widget that stayed visible while closed, so
  it swallowed every pointer press in a host that overlaid it (the widget
  gallery looked frozen). Closed palettes are now hidden and cannot hit-test.

## [0.5.79] — 2026-12-05

### Added
- `MenuButton` alias for SplitButton, `InfoBar` alias for Banner, `Toast`
  alias for Notification.
- Regression coverage that catalog geometry stays in child-local coordinates.

## [0.5.78] — 2026-12-05

### Fixed
- Composite widgets paint and hit-test in child-local coordinates, so they work
  inside scroll panes and offset parents (date range day grid, notification
  cards, filter chips, command palette and chart selectors).

## [0.5.77] — 2026-12-05

### Added
- Composite catalog controls in core: CommandPalette, BreadcrumbBar,
  SegmentedControl, RangeSlider, TagInput, Pagination, SplitButton, Banner,
  EmptyState, Skeleton, NotificationCenter, Stepper, DateRangePicker,
  MultiSelectComboBox, TransferList, FormFieldGroup and ValidationSummary.
- Widget distribution documented in `docs/widget-catalog.md`; data, developer,
  chart and rich widgets live in separate `meui-widgets-*` modules.

## [0.5.75] — 2026-12-05

### Added
- CodeEditor IME preedit composition with cancel/commit handling.
- UTF-8-safe caret movement, word detection, mouse hit-testing, delete and
  case-insensitive find/replace.
- Word-wrapped rows now paint selection, find matches, current-word and
  bracket decorations; folding remains available with word wrap.
- MarkdownEditor proportional source/preview scroll sync, clickable task
  checkboxes that update the Markdown source, and an optional outline panel.
- Launcher typography/keyboard-focus pass.

## [0.5.74] — 2026-12-05

### Added
- CodeEditor brace-region folding with gutter markers, a visible-line model,
  scrollbar extent updates and a command-palette toggle.

## [0.5.73] — 2026-12-05

### Added
- CodeEditor visual word wrap (`WordWrap` / `SetWordWrap`), preserving logical
  lines while mapping clicks and the caret to wrapped rows.

## [0.5.72] — 2026-12-05

### Added
- CodeEditor command palette (`Ctrl+Shift+P`) with filtering and common
  editing/line/navigation commands.
- Optional CodeEditor minimap (`ShowMinimap`) with compressed document lines,
  viewport indicator and click/drag scrolling.
- The enterprise code tab enables the minimap.

## [0.5.71] — 2026-12-05

### Added
- CodeEditor: multi-cursor (`Ctrl+D`, `Ctrl+Alt+Down`), auto-close pairs and
  selection wrapping, comment toggle, duplicate/move/delete line operations,
  insert-line-below, case/whole-word/regex find options, and indent guides.
- MarkdownView: YAML front-matter skip, footnotes with in-document links,
  local images, `[TOC]`, heading outline API, word count, preview find,
  table column alignment and inline table formatting, and fenced-code syntax
  colouring.
- MarkdownEditor: bold/italic/code/link/heading/list formatting helpers and
  word-count status; demo toolbar exposes them.
- Comparison and source notes in `docs/editor-comparison.md`.

## [0.5.70] — 2026-12-05

### Added
- CodeEditor: mouse/shift selection, clipboard, undo/redo, word and document
  navigation, auto-indent, tab/untab block indentation, save shortcut,
  find/replace bar, go-to-line, bracket matching and current-word highlight.
- MarkdownView: inline bold/italic/strike/highlight/code/links, heading
  hierarchy, task checkboxes, code surfaces with language labels, tables with
  header/padding/borders, clickable links, and drag/select/copy.
- MarkdownEditor demo toolbar: Undo, Redo, Find and Replace.
- Regression tests, paint/typing benchmarks, and `docs/editor-features.md`.

## [0.5.69] — 2026-12-05

### Fixed
- CodeEditor implements `OnCharacter(rune)`, the Window's printable-text
  entry point. It only had the internal `OnChar` helper, so clicks focused the
  editor correctly but every typed character was silently dropped. This also
  fixes typing in MarkdownEditor's source pane and enables the mobile text
  input area.

## [0.5.68] — 2026-12-05

### Fixed
- MarkdownEditor lays its SplitView out in editor-local space. It was copying
  the parent-relative frame (including the editor's X/Y) into the child, so
  pane coordinates were shifted twice: clicks placed the cursor several lines
  above the pointer and scrolling/hit-testing used the wrong origin.

## [0.5.67] — 2026-12-05

### Fixed
- MarkdownView expands tab characters at its four-space tab stops before
  layout, so fenced/indented Markdown also stops drawing tofu boxes.

## [0.5.66] — 2026-12-05

### Fixed
- CodeEditor expands tab characters to four-space tab stops when loading text.
  The viewport face has no tab glyph, so files containing indentation were
  drawing a tofu box per tab.
- MarkdownEditor now implements `PanelAt`/`ValidateLayout` and forwards mouse
  and wheel events into its source and preview panes. Previously the Window hit
  test stopped at the editor shell, so the panes could not be focused, edited
  or scrolled.
- Added hit-test, wheel-routing and tab-expansion regression tests.

## [0.5.65] — 2026-12-05

### Fixed
- MarkdownView wheel scrolling goes through `ScrollbarHost.HandleWheel`, so
  its step and direction match every other scrollable widget.

## [0.5.64] — 2026-12-05

### Fixed
- CodeEditor and MarkdownView now use the standard `ScrollbarHost` instead of
  custom indicators. Their vertical bars use the same geometry, theme,
  reveal, drag and wheel behaviour as the other scrollable widgets.
- The editor's pixel offset can reach the true content bottom, so the last
  lines of a large file are visible; Markdown content is clipped to the
  scrollable viewport.

## [0.5.63] — 2026-12-05

### Fixed
- ScrollBar no longer marks the window dirty when `SetValue`/`SetMin`/`SetMax`
  receives an unchanged value. ScrollbarHost calls those on every layout
  pass, so a stable bar used to request a repaint continuously and pinned a
  CPU core even in the idle editor/markdown demo.

## [0.5.62] — 2026-12-05

### Changed
- CodeEditor and Markdown were rebuilt from scratch as lean, timer-free
  widgets. The old folding/minimap/completion/embedded-block implementations
  and their tests were removed.
- The new editor stores lines, paints only the visible viewport, and tokenizes
  only the lines it draws. The new markdown surface renders block-level
  headings, prose, lists, quotes, fences, rules and simple tables without a
  parse tree or selection engine.
- MarkdownEditor keeps the public Source/Preview/mode/split-ratio contract and
  uses CodeEditor + MarkdownView + SplitView.

## [0.5.61] — 2026-12-05

### Fixed
- The idle paint gate now includes `Window.panelToExpose`, the actual QML
  render root, and clears both trees after a presented frame. Previously a
  dirty content panel could keep the platform gate permanently open.

## [0.5.60] — 2026-12-05

### Fixed
- TabPanel/TabStrip draw overflow arrows after the tabs. The last tab's opaque
  background was covering the arrow buttons, which made a wide tab set look
  unscrollable.

## [0.5.59] — 2026-12-05

### Fixed
- SplitView clips each pane to its own frame, so a tab strip/content cannot
  paint over the adjacent property or theme pane.
- TabPanel hides inactive page contents, and ProgressBar stops its
  indeterminate timer when no longer visible. This prevents hidden pages from
  keeping the window in a continuous redraw loop.
- ProgressBar's indeterminate animation is paced at 12fps instead of 33fps.
- Tab overflow arrows draw a high-contrast accent button with stroked
  chevrons, so they no longer depend on glyphs present in the theme font.

## [0.5.58] — 2026-12-05

### Fixed
- Display-scaled font sizes round to whole pixels. At 125%/150% scaling the
  face no longer lands on a fractional size and loses hinting crispness.
- Added a 1.25× regression test for rounded sizes.

## [0.5.57] — 2026-12-05

### Fixed
- Tab overflow arrows use ASCII chevrons, so they render even when the theme
  font lacks the Unicode triangle glyphs.

## [0.5.56] — 2026-12-05

### Changed
- Tab overflow arrows use the active theme's surface/text tokens and are
  covered by a test that clicks the right arrow.

## [0.5.55] — 2026-12-05

### Changed
- TabPanel/TabStrip overflow arrows now have a visible button background and
  themed ink instead of faint free-standing glyphs.

## [0.5.54] — 2026-12-04

### Added
- DataTable multi-select: `SelectedRows`, Ctrl/Shift mouse selection,
  Shift+Up/Down ranges, Ctrl+A, and multi-row Ctrl+C copying.

## [0.5.53] — 2026-12-04

### Added
- Focus rings are keyboard-visible only: a mouse press marks the focus
  modality as pointer, a key press marks it as keyboard.
- DataTable `DataRow.Key` / `SelectedKey` preserve selection across `SetRows`
  rebuilds when the same key survives a filter or sort.

## [0.5.52] — 2026-12-04

### Added
- DataTable Ctrl+C copies the selected row as tab-separated cells.

## [0.5.51] — 2026-12-04

### Added
- ToolBar keyboard navigation/activation and virtual accessibility buttons;
  icon-only buttons fall back to the icon name for their accessible label.
- Removed unconditional ToolBar debug printing from mouse/drag paths.

## [0.5.50] — 2026-12-04

### Changed
- DataTable and Tree default row density now follows the active desktop
  theme's list metric (clamped to 24–32px) instead of hard-coded 22/24px.

## [0.5.49] — 2026-12-04

### Added
- StatusBar, ProgressBar and SpinBox accessibility semantics; SpinBox
  increment/decrement actions.

## [0.5.48] — 2026-12-04

### Added
- SplitView keyboard resizing (arrows/Home/End, Shift for fine steps),
  min-size clamping and splitter accessibility increment/decrement.

## [0.5.47] — 2026-12-04

### Added
- DataTable empty-state text and DataTable/Tree keyboard focus rings.
- Tree invalidates its cache on focus/blur so the ring cannot be baked stale.

## [0.5.46] — 2026-12-04

### Fixed
- DataTable clamps horizontal/vertical offsets immediately after viewport
  extents change, so a resize cannot paint one frame at a stale offset.

## [0.5.45] — 2026-12-04

### Added
- DataTable and Tree publish virtual accessibility headers/rows and
  activate/scroll actions. They are the tables and trees the enterprise demos
  actually use, closing the gap left by the older Table/ListView nodes.

## [0.5.44] — 2026-12-04

### Added
- MenuBar, NavigationRail, TabPanel and TabStrip are keyboard-focusable;
  MenuBar opens with Enter/Down/Space, NavigationRail moves with arrows/Home/End,
  and focus rings are drawn for menu, rail and tab selections.
- MenuBar and NavigationRail publish virtual accessibility nodes/actions.
- DataTable and Tree support PageUp/PageDown; Tree supports Home/End.

## [0.5.43] — 2026-12-04

### Added
- DataTable horizontal scrolling for fixed-width columns that exceed the
  viewport, with offset-aware hit testing and column resize/reorder.

## [0.5.42] — 2026-12-04

### Fixed
- Theme font scaling is now idempotent and a scale of 1 is a no-op. Previously
  the first desktop frame shrank the default type scale and 2x compounded on
  the next scale change.
- Base font size is scaled from its design size instead of being replaced with
  a fixed 8px size.

## [0.5.41] — 2026-12-04

### Changed
- Overlong-token wrapping now uses UAX #14 line-break opportunities, with a
  rune fallback for scripts the segmenter does not break.

## [0.5.40] — 2026-12-04

### Added
- `platform.EncodeAccessibilityNodes` wire format with value, hint, states and
  actions for richer platform nodes.

## [0.5.39] — 2026-12-04

### Added
- TabStrip virtual tab semantics and activation.

## [0.5.38] — 2026-12-04

### Changed
- TextArea snapshots now include selection and scroll.
- Table snapshots now include selected rows/column and scroll.

## [0.5.37] — 2026-12-04

### Added
- Accessibility scroll actions for ListView and Table.

## [0.5.36] — 2026-12-04

### Added
- `MEUI_INSPECTOR_TREE=1` widget-bounds overlay.

## [0.5.35] — 2026-12-04

### Added
- ScrollPane and Collapsible state snapshots for QML reload.

## [0.5.34] — 2026-12-04

### Added
- `meui.Stateful` and widget state snapshots for TextField, TextArea, ComboBox,
  ListView and TabPanel.

## [0.5.33] — 2026-12-04

### Changed
- Table accessibility now publishes column headers and cells instead of
  row-level labels.

## [0.5.32] — 2026-12-04

### Added
- ContextMenu virtual accessibility items with enabled/checked state and
  activation.

## [0.5.31] — 2026-12-04

### Added
- Table virtual accessibility rows with joined cell labels and row selection.

## [0.5.30] — 2026-12-04

### Added
- ListView virtual accessibility rows with selection and activation.

## [0.5.29] — 2026-12-04

### Added
- Virtual accessibility children and TabPanel tab semantics/actions.

## [0.5.28] — 2026-12-04

### Added
- TextArea accessibility semantics and focus/activation actions.

## [0.5.27] — 2026-12-04

### Added
- ComboBox and RadioButton accessibility semantics and actions.

## [0.5.26] — 2026-12-04

### Changed
- Fallback fonts are cached per face/size/style.
- Shaped TextField selection repaints the selected band with
  `SelectedTextInk` instead of leaving selected glyphs in the normal colour.

## [0.5.25] — 2026-12-04

### Fixed
- Software text drawing resolves `Font.ForText` before shaping, matching GL and
  SDL GPU mixed-script fallback.

## [0.5.24] — 2026-12-04

### Added
- `Font.ForText` whole-string system-font fallback for mixed-script text.

## [0.5.23] — 2026-12-04

### Added
- Shaped-width word wrapping with rune-level breaks for overlong tokens; covers
  scripts without spaces and long URLs.

## [0.5.22] — 2026-12-04

### Added
- Accessibility `Focusable`/`TabIndex` node metadata and a generic focus action
  for any focusable widget.

## [0.5.21] — 2026-12-04

### Added
- `RenderShapedText` shared texture bridge for SDL GPU complex-script text.

## [0.5.20] — 2026-12-04

### Changed
- TextField shaped caret/hit testing follows the complex-script default, not
  only `MEUI_SHAPED_TEXT=1`.

## [0.5.19] — 2026-12-04

### Added
- Default shaped layout/drawing for complex scripts on backends that support
  glyph runs (`SetShapedTextSupport`); Latin keeps the existing metrics.
- Software glyph-ID rasterization and `MEUI_SHAPED_TEXT=1` now covers both
  software and GL.
- `PositionedGlyphs`, `NeedsShaping` and `ShouldShapeText` bridges.

## [0.5.18] — 2026-12-04

### Added
- `textshape.VisualRuns` (UAX #9 L2 visual order), shared by the renderer and
  shaped caret mapping.
- Mixed-direction shaped caret placement and hit testing.

## [0.5.17] — 2026-12-04

### Changed
- Shaped TextField selection computes its band from shaped carets; the full
  line is painted over the band (no substring re-shaping).

## [0.5.16] — 2026-12-04

### Added
- `FontImpl.ShapedCaretX` / `ShapedIndexAtX`, wired into TextField under
  `MEUI_SHAPED_TEXT=1` for simple-direction text.

## [0.5.15] — 2026-12-04

### Added
- TextField activation action: requests window focus for screen-reader input.

## [0.5.14] — 2026-12-04

### Added
- `FontImpl.ShapedWidth` and shaped width in `TextWidth` under
  `MEUI_SHAPED_TEXT=1`, keeping opt-in shaped drawing and label measurement
  consistent.

## [0.5.13] — 2026-12-04

### Added
- `FontImpl.Source` exposes retained TTF bytes for shaping/measurement bridges.

## [0.5.12] — 2026-12-04

### Added
- App-level accessibility publication and action dispatch through the backend
  `Accessibility` service.
- Activate actions for Button/CheckBox/Switch and increment/decrement for
  Slider.

## [0.5.11] — 2026-12-04

### Added
- Common QML accessibility properties: `accessibilityLabel`,
  `accessibilityRole`, `accessibilityHint`, `accessibilityValue` and
  `accessibilityClickable`.

## [0.5.10] — 2026-12-04

### Added
- Retain raw TTF bytes on loaded faces and expose `FontImpl.ShapedText` /
  `ShapedTextDir`, bridging toolkit fonts to `graphics/textshape`.

## [0.5.9] — 2026-12-04

### Added
- Idle-frame gate: `meui.Window.NeedsPaint`/`MarkPainted` and the optional
  `platform.PaintStateSetter` backend contract.
- Animation frame requests from `Value()` so running transitions keep painting
  while idle windows skip clear/draw/swap.

## [0.5.8] — 2026-12-04

### Added
- Default accessibility semantics for buttons, checkboxes, switches, text
  fields, labels and sliders.

## [0.5.7] — 2026-12-04

### Added
- `graphics/textshape`: pure-Go bidi, script segmentation and HarfBuzz shaping
  with glyph IDs/clusters/advances and Arabic/Devanagari fixtures.
- Neutral accessibility semantics: richer `platform.AccessibilityNode`,
  `meui.AccessibilityTree`, and per-widget accessibility metadata.
- `docs/parity-tasks.md`, `docs/text-shaping.md`, `docs/accessibility.md`.
- `docs/architecture.md` and D2 architecture diagrams.

## [0.3.0] — 2026-12-03

### Added
- `cmd/meui`, the project manager: `new`/`start` scaffolds a desktop or mobile
  project, `run` starts it, `build` produces a desktop binary, `bundle` archives
  `resources/` with a checksum manifest, `apk` packages and signs an Android APK
  without Gradle, and `doctor`/`info` report the project and toolchains.
- Desktop and mobile templates. The mobile template includes a `MobileShell`
  scene, a desktop runner and an Android `SDL_main` entry point; it uses
  [`meui-mobile`](https://github.com/sixnineone/meui-mobile).


## [0.2.3] — 2026-12-03

### Fixed
- `MobileShell`/`MobilePage` built-in registration now defers to factories a
  standalone mobile package installed first. This lets
  `github.com/sixnineone/meui-mobile` register its own concrete types without
  the core loader replacing them with the core `mobile` package's types.


## [0.2.2] — 2026-12-02

### Fixed
- Text now follows the canvas transform in both renderers. A density-scaled
  mobile canvas previously enlarged every frame while glyphs stayed at their
  logical pixel size; text is now the same proportion as the headless render.
  This is what lets the Android adapter lay out in logical units.
- `go.mod` uses `meui-gl` v0.1.5, which reports the display density, logical
  window size, scaled safe-area insets and logical pointer/text-input
  coordinates on Android.



## [0.2.1] — 2026-12-02

### Fixed
- `mobile.Shell` no longer applies the platform safe-area insets twice when the
  content root is already inset (the Android adapter paints the 0-based content
  tree at the safe-area origin). `Bind` detects that and `SetSafeArea` can force
  either mode.
- The compact/rail breakpoint is now configurable with `SetCompactWidth`. Android
  window units are physical pixels today, so a host can raise it for a phone with
  a high pixel density; the default remains 700.

## [0.2.0] — 2026-12-02

### Changed
- **Breaking:** the `web` package is now `view`, which describes what it is — the QML
  view behaviour layer, breakpoints and shots — rather than the visual idiom. Update
  imports and `web.` selectors; the `web-light`/`web-dark` presets keep their names.

### Added
- `mobile` keyboard avoidance: the shell reserves `Insets.Keyboard`, lifts the navigation
  bar, shrinks the page viewport and can reveal the focused field with `RevealFocused`.
  `SetKeyboardAvoidance(false)` opts out.
- `examples/phone/phoneapp`: the kitchen-sink pages as an importable app (`New`, `Bind`,
  `ShowPage`, `Overlay`), so the desktop runner and the Android host run the same app.
- `mobile`: a reusable phone shell. `MobileShell`/`MobilePage` (QML or Go) provide the
  Android app bar or iOS large title, a bottom bar that becomes a rail at tablet widths,
  a FAB, a snackbar, page switching, the safe-area layout, the back gesture, and helpers for
  sheets, action sheets, alerts and search. `Bind` tracks window size and insets, and
  `OnLayout` reports the page viewport so an app only frames its content.
- `view.ContentRect`: the window rectangle inside the platform's safe-area insets, so a phone
  scene measures its breakpoints against usable content instead of the raw window.
- `examples/phone`: an adaptive mobile portfolio in the web, non-enterprise idiom. One scene
  renders as Android (Material app bar, FAB, chips, BottomSheet) or iOS (large title, grouped
  lists, segmented control, ActionSheet) from `-ui`; four pages including a kitchen-sink Kit
  tab (buttons, selection controls, inputs, swipe row, pull-to-refresh, banner, token
  swatches), a tablet navigation rail, safe-area-aware frames, dark presets, and shootable
  overlays/positions (`-overlay`, `-page`, `-scroll`, `-inset-*`).

## [0.1.4] — 2026-11-28

### Added
- Window icons. Every window installs the embedded MeUI mark by default, so the taskbar no
  longer shows the desktop's generic icon; `WindowOptions.Icon` overrides it and
  `NoIcon` suppresses it. The adapter publishes `_NET_WM_ICON` on X11 and scales icons to
  128 px, the largest size SDL's X11 backend publishes reliably.

## [0.1.3] — 2026-11-28

### Added
- `resources` package: a bundle of `res://` (application) and `meui://` (toolkit) namespaces,
  with embedded and external layers, an explicit precedence order, merged directory
  listings, and `os.Root` confinement for external mounts. Paths cannot escape a bundle.
- `qml.LoadBundle`, `qml.LoadFS` and `web.LoadBundle`, plus `res://` / `meui://` support in
  `Image`, `CodeEditor`, `MarkdownView` and markdown images.
- The toolkit's themes are embedded (`-tags no_embed` removes them).
- `examples/docs` is the reference bundle: scene and cover image under `resources/`,
  embedded, and no longer dependent on the working directory.

## [0.1.2] — 2026-11-28

### Security
- `OpenURL` now validates before dispatch: no empty URLs, no control characters, and an
  allow-list of `http`/`https`/`mailto`/`tel` (configurable with
  `platform.SetOpenURLSchemes`). Links from untrusted Markdown or rich text can no longer
  hand `file:` or other local handlers to the OS.
- QML source is capped at 8 MiB and 256 nesting levels; the parser and builder are
  recursive, so a malicious scene could previously overflow the stack.
- Image decoding, resampling, RGBA uploads and SVG rasterisation are capped at 64
  megapixels (and 32,768 px per side), with overflow-safe buffer checks.
- File reads reachable from a scene (`CodeEditor.filePath`, `MarkdownView.filePath`,
  `Image` sources, SVG/icon paths) require a regular file and are size-capped, so
  `/dev/zero` or a giant file can no longer stall or exhaust the process.
- Theme imports are capped at 4 MiB; LSP message bodies at 32 MiB.

### Changed
- The README leads with the GPU/speed story and has a "Built for speed" section.

## [0.1.1] — 2026-11-27

### Added
- `examples/direct` and `examples/flow`: the same window built with the imperative API and
  with the declarative Go wrappers, both runnable and screenshot-capable.
- `flow` is documented in the README as the third builder; the README shows all three ways
  side by side.
- CI: build, vet, gofmt, the cgo guard and the headless suites.
- Install section (`go get`), API-docs link, release and CI badges.
- Requirements section: SDL3, OpenGL, X11 and the per-distro install commands; headless
  rendering needs none of them.
- README gallery: landing, launcher, the device demo, the direct/flow pages, a dark
  dashboard and six kitchen-sink tabs.
- `CONTRIBUTING.md`, `SECURITY.md`, issue and PR templates.

### Changed
- The README is a real front page: hero screenshot, feature lists, a validated QML + Go
  snippet, module map and testing commands.
- Internal-branding comments and demo copy were made neutral; the About dialog now says
  what the toolkit actually is and uses SDL3, not GLFW.
- The enterprise demo's code-editor tabs read files from this repository instead of
  absolute paths under a private tree.

### Fixed
- Theme files that collided case-insensitively blocked the Go module zip; the Islands
  variants are renamed (`*_islands.theme.json`, `*_alt.theme.json`).

## [0.1.0] — 2026-11-27

Initial public release: the toolkit, QML builder, `flow` wrappers, web layer, widgets,
themes, examples, the behaviour and render-parity harnesses, and the `meui-gl` /
`mobilegles` modules.

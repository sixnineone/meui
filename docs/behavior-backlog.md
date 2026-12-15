# Behaviour backlog

Tracked defects and suspected gaps in MeUI input, widget and mobile behaviour.
An item is only closed when it has a reproducible test (headless or live) and
the fix has been regression-tested. Items that cannot be supported are marked
**classified** with the reason.

Status: `suspected` → `reproduced` → `test` → `fixed` → `verified`.

## Gesture / input

| ID | Area | Status | Evidence / next action |
|---|---|---|---|
| G1 | Clickable child steals scroll | fixed v0.5.91 | `widgets/scrollpane_press_test.go`, QML `ScrollView` root test |
| G2 | No touch slop before pan | fixed v0.5.91 | 8px slop in `ScrollPane.OnMouseMove` |
| G3 | No pan-axis lock | fixed v0.5.92 | `TestScrollPaneStartsFlingAndLocksAxis` |
| G4 | No fling momentum | fixed v0.5.92 | `TestScrollPaneStartsFlingAndLocksAxis`; 300 px/s start, 0.92/tick decay |
| G5 | `TouchCancel` / Android back-edge leaves pressed state | fixed v0.5.95 + meui-gl v0.5.23 | core cancel, direct Button/Panel/MouseArea `CancelPress`, `TestTouchCancelClearsDirectButtonPress`, `TestTouchCancelSuppressesMouseUpAndFling` |
| G6 | Nested scroll handoff | fixed v0.5.97 | pan/fling + wheel tests: `TestNestedScrollHandsOffAtInnerEdge`, `TestNestedWheelHandsOffAtInnerEdge` |
| G7 | Long-press on Android/sdl3 | fixed meui-gl v0.5.23 | `TestTouchLongPressIssuesRightClick`; Android touch path uses the recognizer |
| G8 | Multi-touch / pinch | classified unsupported (scope) | touch path collapses to the primary finger; `meui/platform.Event` has no pointer-ID stream. Not a regression; needs a new multi-pointer input model. |
| G9 | Drag opt-outs | classified (scope) | explicit internal drags opt out: slider, range slider, swipe row, focused text editors. Table/tree/chart only have click/selection semantics, not an internal drag contract. |
| G11 | Back navigation leaves a pointer captured | fixed v0.6.2 | `Window.EventBack` cancels touch capture; `TestBackCancelsArmedPress` |
| G12 | Touch cancel leaves scrollbar drag armed | fixed v0.6.5 | `ScrollPane.CancelPress` releases bar drags; `TestScrollPaneScrollbarDragIsNotStolenByPan` |
| G10 | Scrollbar touch targets | fixed v0.6.3 | `ScrollPane.OnMouseMove` routes bar drags; `TestScrollPaneScrollbarDragIsNotStolenByPan` |
| G13 | A touch drag on a list started a drag-and-drop reorder instead of a scroll | fixed v0.6.7; emulator | `TestListViewTouchDragNeverStartsReorder`; Android ListView now scrolls (debug move/offset trace + `emulator-evidence/device-demo-list-gesture-*.png`) |
| G14 | List rows selected on press/drag | fixed v0.6.6 | `ListView` defers selection to release and ignores drags; `TestListViewTapSelectsOnlyOnRelease`, `TestWindowListViewGestureOwnership` |
| G15 | No list fling after lifting | fixed v0.6.6 | ListView velocity + 0.92/tick fling and page handoff; `TestListViewFlingContinuesAfterRelease` |
| G16 | Fling carried too far and continued after a paused drag | fixed v0.7.3 | Fling capped at 50% of window height; velocity discarded on a stationary move or >90ms pause; `TestListViewFlingIsCapped`, `TestListViewPausedDragDoesNotFling`, `TestScrollPaneFlingIsCapped`; emulator delegate list |

## QML and widgets

| ID | Area | Status | Evidence / next action |
|---|---|---|---|
| W1 | QML `clickable` panel taps through scroll | verified | QML `ScrollView` + clickable Rectangle test |
| W2 | QML forms/text input inside scroll | fixed v0.5.94 | focused TextField/TextArea implement `WantsDrag`; `TestFocusedTextFieldKeepsSelectionDrag` |
| W3 | RichTextEditor wrapping and vertical scroll | classified unsupported (scope) | `richtext.go` wraps only on `\n` and has no scroll offset; a new line layout is required. Evidence: `Paint` line loop, no scroll fields. |
| W4 | Spreadsheet formulas, frozen panes, column resize | classified unsupported (scope) | no formula evaluator/frozen-pane or resize state in `spreadsheet.go`; separate feature work. |
| W5 | Kanban drag ghost and auto-scroll | classified unsupported (scope) | card moves on drop; no ghost overlay or edge auto-scroll in `kanban.go`. |
| W6 | Chart zoom/pan | classified unsupported (scope) | chart APIs expose hover/select only; no zoom/pan viewport state. |
| W7 | Popup/layer cancellation on touch | fixed v0.5.96 | `TestTouchCancelClearsPopupLayerPress`; LayerManager cancels all visible layer widgets |
| W8 | Widget accessibility activation on Android | fixed v0.6.0; emulator tree verified | TalkBack exposes Buy/Sell/Start lesson as `android.widget.Button`, `clickable=true`; action-aware dispatch tested; a real screen-reader double-tap was not exercised. |
| W10 | QML `Button` rejected by `Scene.OnClick` | fixed v0.6.1 | `Scene.OnClick` now wires `widgets.Button`; `TestSceneOnClickWorksForButton` |
| W11 | Three-line ListItem text overflowed into next row | fixed v0.6.4 | row clips to its bounds and clamps the wrapped secondary to available lines; `TestThreeLineListItemClipsAndClampsSecondary`; emulator before/after |
| W12 | Soft keyboard opened for non-text controls | fixed v0.6.6 | `Window.TextInputArea` requires `WantsTextInput()`; editors opt in, tables only while editing, non-editable combos never; `TestKeyboardOnlyForEditableTextWidgets` |
| W13 | ListView could not host custom rows | fixed v0.7.0 | `delegate: Type { ... }`, `model.<field>` bindings, lazy `DelegateListView` rows, `Repeater`; `TestQMLDelegateListViewBuildsModelRows`, `TestQMLDelegateNestedBindingsAndVirtualization`, `TestQMLRepeaterExpandsDelegateIntoParent`; device-demo Perf page |
| W9 | Hummock symbolic glyph fallback on Android | fixed v0.5.98 | Android font dirs are scanned; emulator shows real home/discover/play/heart/close glyphs (`emulator-evidence/hummock-library-fonts.png`) |

## Mobile / Android

| ID | Area | Status | Evidence / next action |
|---|---|---|---|
| A1 | APK build | fixed | Hummock, phone, device-demo arm64 APKs built |
| A2 | Device install and touch test | verified on x86_64 emulator; arm64 physical unavailable | phone scroll/tap/sheet, Hummock popup/fonts, device-demo list; all three arm64 APKs built but no physical device was attached. |
| A3 | Android back gesture during scroll | fixed code + unit test; hardware gesture unavailable | meui-gl v0.5.23 cancel path; `TestTouchCancelSuppressesMouseUpAndFling`; no physical device to inject an edge gesture. |
| A4 | Inertial fling on Android | fixed code + tests; hardware timing unavailable | core fling test; emulator is software-rendered and too slow to measure release velocity. |
| A5 | Nested native scroll surfaces | fixed code + tests | pan/fling/wheel handoff tests; no separate native nested surface exists in the APKs. |
| A6 | Phone shell not bound to platform window | fixed | Android and desktop phone hosts now call `phone.Bind(wnd)`; Kit bottom sheet/alert/sheet actions work; `TestKitSheetRequiresAndUsesBoundWindow`; emulator screenshot `phone-bottom-sheet.png` |
| A7 | Hummock QML overflowed right/bottom and drew a fake status bar | fixed v0.6.6 + meui-mobile v0.4.8; emulator | `Window.SetViewportFit` uniformly fits a fixed QML design; `TestViewportFitScalesAndMapsInput`, `TestHummockFitsSmallerSurface`; fake status bar removed; `emulator-evidence/hummock-fit-no-status-360x800.png` |
| A8 | Bottom chrome sat flush against the gesture bar | fixed v0.6.6 | 3px bottom breathing room in `mobile.Shell`; mobile layout tests updated |
| A9 | Hummock had white gutters after viewport fitting | fixed v0.7.1 | fitted viewport now scales to COVER the surface and paints the Window ink behind it; `TestHummockFitsSmallerSurface`; `emulator-evidence/hummock-cover-no-gutters.png` |

## Commands

```bash
cd github.com/sixnineone/meui
go test ./...

cd publish/meui-mobile
go test ./examples/hummock/...

cd publish/android-apps
adb install -r dist/hummock.apk
adb install -r dist/phone.apk
adb install -r dist/device-demo.apk
```


## Final verification (v0.8.0 + media player)

- Core: `go test ./...` passes.
- `meui-mobile` Hummock tests: pass against core v0.8.0; `TestHummockFitsSmallerSurface` covers the 360x800 cover fit.
- QML delegate tests cover model records, nested `model.<field>` bindings, lazy visible rows, selection and `Repeater`.
- x86_64 emulator:
  - Hummock covers the surface with no letterbox gutters (`emulator-evidence/hummock-cover-no-gutters.png`); the removed simulated status bar stays gone.
  - device-demo Perf uses a model/delegate `ListView` (`emulator-evidence/device-demo-delegate-list-before.png`) and its fling is capped/pause-safe (`...-fling.png`).
- APKs are built separately: `dist/*.apk` are arm64-v8a, `dist-x86_64/*.apk` are x86_64; hashes are in each README. A convenience arm64 set is in `device-arm64/`.
- No arm64 physical device was attached, so physical verification remains emulator + headless tests for the exact hardware.

Remaining items are device-verification limitations, not untriaged behavioural defects.

- Media backend: `platform.MediaPlayer` seam (`meui v0.8.0`) with Android
  MediaPlayer (audio) / VideoView (video) in `meui-android v0.2.0`. Hummock
  streams 15 Jamendo/Openverse CC tracks plus Sintel/Big Buck Bunny trailers
  from W3C (CC BY), with embedded cover art, delegate Library/Up Next lists,
  seek/play/pause/next/prev and live position. Audio verified on the x86_64
  emulator (prepared + advancing position, `emulator-evidence/hummock-media-playing.png`);
  H.264 video prepares and plays its audio on the emulator, whose software
  codecs report no video decoder, so the video surface needs the physical
  device to confirm pixels.

## Gesture overhaul (v0.9.0–v0.9.3)

| ID | Area | Status | Evidence / next action |
|---|---|---|---|
| G20 | Arena closed on every move, rejecting pan owner on first sub-slop move | fixed v0.9.1 | arena closes only on slop-crossing/eager-win or up-sweep; `TestArenaMoveDoesNotKillPan` |
| G21 | Tap rejection fake-released the scroll owner (same widget as pan) | fixed v0.9.3 | `PressOwner` skip in `arenaMember.RejectGesture`; `TestDelegateListViewWindowTouchScroll` (real `HandleEvent` path) |

## Text input / soft keyboard (v0.9.4–v0.9.5, meui-sdl v0.1.11, meui-gl v0.5.30)

| ID | Area | Status | Evidence / next action |
|---|---|---|---|
| T1 | Android keyboard never appeared (zero-rect SDL start poisoned shown-state) | fixed | lazy text-input start on Android; degenerate IME area clamped 1x1; emulator verified 2026-12-14 (tap → keyboard → typed text lands) |
| T2 | `syncTextInput` never ran for touch taps (synth bypassed `deliver()`) | fixed | `OnSyntheticMouse` hook; `TestSyntheticMouseHookFires` |
| T3 | Focus landed on container ancestor (TabPanel/PullToRefresh), field never focused | fixed | `NearestFocusable` text-input preference + content-chain descent at tap point; `TestTapFieldInsideFocusableContainerFocusesField` |
| T4 | Switch/RadioButton toggled on press (scroll flips them) | fixed v0.9.11 | release-inside commit; `TestSwitchTogglesOnReleaseInsideOnly`, `TestRadioSelectsOnReleaseInsideOnly` |

## System bars / top space (v0.9.12–v0.9.13, meui-sdl v0.1.12, meui-android v0.2.2)

| ID | Area | Status | Evidence / next action |
|---|---|---|---|
| B1 | `SDL_WINDOW_FULLSCREEN` hid status/nav bars (IMMERSIVE_STICKY re-hide loop) | fixed | Android windows created without the flag; `vsysui=LAYOUT_STABLE`, `FORCE_NOT_FULLSCREEN` on emulator |
| B2 | Default-theme action bar drew a dark band + title above content | fixed | `MeuiActivity` hides action bar, transparent bar colors |
| B3 | Edge-to-edge required app opt-in | fixed | `AddWindow` enables it by default on non-desktop surfaces |
| B4 | Cover-fit centre-crop clipped fitted-scene titles | fixed v0.9.13 | top-anchored crop; `TestViewportFitScalesAndMapsInput` |
| B5 | Hummock authored top offsets assumed hidden bars (208px gap) | fixed (meui-mobile v0.5.4) | offsets tightened; measured gap 81px below status bar on emulator |

## Final verification (v0.9.16)

- Core + widgets + qml suites pass (`go test ./...`).
- Emulator (API 35, 1080x2400): scroll, keyboard+typing, toggles, visible
  status bar and tightened Hummock top spacing verified by screenshot pixel
  measurement; Phone/demo side margins measure 0px.
- Physical arm64 device verification remains the user's on-device check
  (APKs in `device-arm64/`); emulator numbers are relative only.

## GL eye-icon path-fill wedge — FIXED (meui-render-gl v0.3.33)

Root cause was not the path fill itself: `drawPathTriangles` /
`DrawPathFill` (and the shape/tri/text flushes) set attrib pointers
without binding VAO 0 first. With the SDF VAO bound (it stays bound
after `flushSDFBatch`), stride-52 tri pointers overwrote VAO slots
0..4, corrupting every later SDF flush in the frame — window clears,
paint submits, nothing presents. Trigger: first filled path in a
frame (password field eye-icon SVG raster being the demo case, on
desktop GL 3.3 and Android ES3 alike). Fix: `cacheBindVAO(0)` +
`InvalidateAttribsForVAO()` at all five attrib-setup sites.
Verified: desktop GL repro (password field + eye toggle), emulator
Text tab (echo dots, reveal), FeatureLab password/pin restored.
Note: the standalone visual-test harness (`go test -tags visual`
under Xvfb/llvmpipe) used to segfault in `flushSDFBatch` even for
shipped tests (`TestSDFUsesGeneratedGLSL`). Root-caused (frame4):
in the test binary the VAO entry points resolved via
SDL_GL_GetProcAddress are non-functional — `glGenVertexArrays`
returns a name but `glBindVertexArray` on it yields
GL_INVALID_ENUM and binds silently don't take (verified with fresh
purego registrations bypassing the package vars). The production
shim path (window created by MEUI's own bootstrap) is unaffected —
same code renders correctly in desktop/Android apps. Tests now
LockOSThread before InitWindow and skip cleanly via
`requireWorkingGLBinds` when binds don't take (MEUI_GL_REQUIRE=1
fails loudly in CI). Resolved root causes (gaps sprint): (1) EBO binding into the baked VAO after the fact errors on Mesa/llvmpipe leaving EBO 0 -> drawElements segfault — fixed by baking quadIBO into the VAO; (2) clipCanvasW/H==0 discard-all when tests drive the batch API without a Canvas — fixed with screen-size fallback; (3) binding readbacks (0x8074/0x8D4D) lie on this stack — guard is now functional; (4) SDL Quit/re-init cycles between tests corrupt GL state + stale primary handle — draw tests run one-per-process (scripts/run-visual.sh), all six pass under MEUI_GL_REQUIRE=1.

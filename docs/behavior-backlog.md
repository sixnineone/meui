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

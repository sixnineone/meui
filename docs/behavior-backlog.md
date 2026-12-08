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
| G5 | `TouchCancel` / Android back-edge leaves pressed state | fixed v0.5.93 + meui-gl v0.5.23 | core cancel + `TestTouchCancelSuppressesMouseUpAndFling`; SDL `FINGER_CANCELED` mapped |
| G6 | Nested scroll handoff | fixed v0.5.93 | `TestNestedScrollHandsOffAtInnerEdge`; fling leftovers also hand off |
| G7 | Long-press on Android/sdl3 | fixed meui-gl v0.5.23 | `TestTouchLongPressIssuesRightClick`; Android touch path uses the recognizer |
| G8 | Multi-touch / pinch | unsupported | not modelled; pointer IDs are absent |
| G9 | Drag opt-outs | partial | slider, range slider and swipe row implemented; audit editor/table/map drags |
| G10 | Scrollbar touch targets | suspected | bars use pane hit routing; audit bar drag during nested press |

## QML and widgets

| ID | Area | Status | Evidence / next action |
|---|---|---|---|
| W1 | QML `clickable` panel taps through scroll | verified | QML `ScrollView` + clickable Rectangle test |
| W2 | QML forms/text input inside scroll | fixed v0.5.94 | focused TextField/TextArea implement `WantsDrag`; `TestFocusedTextFieldKeepsSelectionDrag` |
| W3 | RichTextEditor wrapping and vertical scroll | suspected | known limitation from widget work |
| W4 | Spreadsheet formulas, frozen panes, column resize | suspected | not implemented |
| W5 | Kanban drag ghost and auto-scroll | suspected | drag bar only |
| W6 | Chart zoom/pan | suspected | hover/select only |
| W7 | Popup/layer cancellation on touch | suspected | popups dismiss on click; touch cancel path unverified |
| W8 | Widget accessibility activation on Android | suspected | Java accessibility bridge compiled, not device-verified |

## Mobile / Android

| ID | Area | Status | Evidence / next action |
|---|---|---|---|
| A1 | APK build | fixed | Hummock, phone, device-demo arm64 APKs built |
| A2 | Device install and touch test | pending | no adb device attached |
| A3 | Android back gesture during scroll | fixed code meui-gl v0.5.23; device pending | APKs rebuilt; needs device back-gesture test |
| A4 | Inertial fling on Android | fixed code v0.5.92; device pending | APKs rebuilt; needs device touch test |
| A5 | Nested native scroll surfaces | fixed code v0.5.93; device pending | APKs rebuilt; needs device test |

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

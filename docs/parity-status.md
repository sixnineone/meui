# Parity status: Linux/CI scope

**Status: paused 2026-12-04; goal blocked on external resources.**

This page closes the Linux/CI phase of the Flutter parity push. It is an audit,
not a claim of feature-for-feature parity.

## Delivered and verified

### Performance

- `meui-examples/cmd/tools/bench` measures named QML scenes with warmup,
  p50/p95/p99 paint time, allocation counts and JSON output.
- Software, real SDL/GL paint and SDL GPU full-frame modes.
- Raw 120-frame JSON for the parity scene in `docs/bench/`.
- `-baseline` / `-max-regression` compares two runs and exits non-zero on a
  regression.
- Recorded baselines live in `docs/performance.md`.

### Frames

- SDL3 frame pacer with configurable target, deadline-aware sleep and uncapped
  mode.
- Idle-frame gate: unchanged windows skip clear/draw/swap.
- Animations request frames from `Animation.Value` while running.
- Local smoke: 2 paints in 500 ms idle; 33 paints during a 500 ms animation.

### Text

- `graphics/textshape`: pure-Go bidi, script segmentation, HarfBuzz shaping,
  glyph IDs, clusters and advances, with Latin/Arabic/Devanagari fixtures.
- Font loaders retain raw TTF bytes; `Font.ShapedText` bridges the toolkit to
  the shaper.
- Shaped glyph-ID path is the default for complex scripts on software, GL and
  SDL GPU; `MEUI_SHAPED_TEXT=1` forces it for all text.
- Shaped width, caret, hit testing, word wrap and selection band, including RTL.
- UAX #14 break opportunities for overlong tokens.
- Whole-string system font fallback.

### Accessibility

- Neutral node model and `AccessibilityTree`.
- Default roles/labels/states/actions for common widgets.
- QML `accessibility*` properties.
- App publication through the backend `Accessibility` service, with action
  dispatch to common widgets.
- Virtual nodes for TabPanel, TabStrip, ListView, Table and ContextMenu.
- Android wire fields and activate/focus/scroll dispatch (device-unverified).

### Developer loop

- `qmlpreview` reloads a QML scene and its resources after debounced file
  changes, restoring widget state by stable tree path.
- `MEUI_INSPECTOR=1` and `MEUI_INSPECTOR_TREE=1` draw frame and bounds overlays.

### Packaging

- `meui package`: Linux tar/deb/RPM/AppDir/AppImage; Windows zip and macOS app
  structure.
- AppImage build verified with an external `appimagetool` and pinned runtime.
- Existing `meui apk` covers Android packaging.

## Open and blocked

- **PERF-2 Flutter Impeller/Skia baseline:** no Flutter SDK or engine artifacts
  are obtainable in this environment. No measured Flutter comparison is claimed.
- **TEXT-4 completion:** locale-aware number/date formatting and per-script
  fallback remain open. RTL wrapping/caret/selection are tested.
- **A11Y-2 platform validation:** Android/macOS/Windows screen readers still
  need device validation; action routing is currently single-window.
- **DEV-2 Go-state reload:** native Go code cannot be swapped in-process;
  see `hot-reload.md`. QML widget state is preserved, Go closures are not.
- **macOS/Windows:** core cross-builds pass; window/swapchain runtime
  verification remains outside this environment.
- **Packaging:** signed packages, notarization, MSI and IPA are not implemented;
  no signing keys/notarization environment is present.

## Resume checklist

Supply one or more of:

1. A pinned Flutter SDK and Linux desktop engine artifacts (or a runner that can
   fetch them).
2. macOS and Windows machines/CI with a current GL/Metal/D3D context for
   windowed runtime tests.
3. An Android device/emulator with TalkBack and the SDK/NDK.
4. An iOS build host and device/simulator.
5. Code-signing certificates/keys for signed packages.

The resume order is: Flutter comparison → macOS/Windows windowed smoke →
Android TalkBack → iOS launch/device → signed artifacts.

## Evidence

- Core, widgets, QML, renderer, GL, CLI and examples tests pass locally.
- Runtime evidence: Linux GL/SDL GPU benchmarks, idle-frame smoke, QML reload
  with state restore, shaped Arabic/mixed-bidi captures, inspector captures and
  AppImage build.

## Verdict

The Linux/CI priorities in the task board are delivered to the extent the
environment can verify. The remaining items are tracked in
[`parity-tasks.md`](parity-tasks.md) and are not claimed as complete.

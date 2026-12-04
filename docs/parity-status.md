# Parity status: Linux/CI scope

This page closes the Linux/CI phase of the Flutter parity push. It is an audit,
not a claim of feature-for-feature parity.

## Delivered and verified

### Performance

- `meui-examples/cmd/tools/bench` measures named QML scenes with warmup,
  p50/p95/p99 paint time, allocation counts and JSON output.
- Software and real SDL/GL paint modes.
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
- Opt-in shaped draw path (`MEUI_SHAPED_TEXT=1`) with a glyph-ID atlas and
  simple RTL placement.
- Shaped width, caret and hit testing; shaped selection band in TextField.

### Accessibility

- Neutral node model and `AccessibilityTree`.
- Default roles/labels/states/actions for common widgets.
- QML `accessibility*` properties.
- App publication through the backend `Accessibility` service, with action
  dispatch to Button/CheckBox/Switch/TextField/Slider.

### Developer loop

- `qmlpreview` reloads a QML scene and its resources after debounced file
  changes.

### Packaging

- `meui package`: portable Linux tarball or Debian binary package.
- Existing `meui apk` covers Android packaging.

## Open and blocked

- **PERF-2 Flutter Impeller/Skia baseline:** no Flutter SDK or Linux desktop
  toolchain is available in this environment. No measured Flutter comparison
  is claimed.
- **TEXT-3/TEXT-4 completion:** shaped drawing remains opt-in; mixed LTR/RTL
  layout, wrapping and selection colour are future work. Software/SDL GPU
  renderers still draw runes.
- **A11Y-2 platform validation:** desktop/mobile screen-reader bridges still
  need device validation; action routing is currently single-window.
- **DEV-2 Go-state reload:** native Go state cannot be preserved by the current
  QML preview; this needs a different runtime design.
- **macOS/Windows:** packaged or windowed runtime verification remains outside
  Linux/CI scope.
- **Packaging:** RPM/AppImage and signing are not implemented.

## Evidence

- Core, widgets, QML, renderer, GL, CLI and examples tests pass locally.
- Runtime evidence: Linux GL benchmark, idle-frame smoke, QML reload smoke,
  shaped Arabic capture and Debian archive parsing test.

## Verdict

The Linux/CI priorities in the task board are delivered to the extent the
environment can verify. The remaining items are tracked in
[`parity-tasks.md`](parity-tasks.md) and are not claimed as complete.

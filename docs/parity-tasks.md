# Flutter parity task board

Linux/CI status audit: [`parity-status.md`](parity-status.md).

Status: active, 2026-12-14. PERF-2 measured; gesture arena, soft keyboard
and system-bar parity landed (see Notes). Remaining items track below.

The goal is not to clone Flutter feature-for-feature. It is to reach parity on
the things that make Flutter credible: text, smooth frames, platform coverage,
accessibility, developer loop, packaging and measurable performance.

Legend:

- **NOW** — can be implemented and verified on Linux/CI without macOS or
  Windows test machines.
- **MAC/WIN** — needs a macOS or Windows runner or physical test machine.
- **BLOCKED** — depends on an external service, signing identity or device.
- **LATER** — deliberately after the foundation.

## P0 — credibility

| ID | Task | Status | Needs | Acceptance |
|---|---|---|---|---|
| PERF-1 | Scene benchmark harness with JSON output | **done (software, GL, SDL GPU, compare)** | NOW | runs N frames over named scenes, reports p50/p95/p99, allocations, compares two builds |
| PERF-2 | Flutter Impeller/Skia baseline on identical scenes | **done (first)**: Flutter 3.50.3 Impeller, matched 1280×900 scene, 2026-12-13 (see Notes) | Flutter SDK + GPU/runner | raw CSV/JSON, pinned SDK, same hardware |
| FRAME-1 | Frame pacer: target FPS, deadline-aware sleep, uncapped mode | **done (initial)** | NOW | no busy loop; `MEUI_FPS=0` uncapped; default 60 |
| FRAME-4 | Idle-frame gate: skip clear/draw/swap when unchanged | **done** | NOW | animation frame requests and captures force a frame; resize forces a frame |
| FRAME-2 | Vsync + swapchain latency policy | **done (opt-in)** | NOW (X11/GL) | `MEUI_VSYNC=1`; pacer yields to swap |
| FRAME-3 | UI/raster thread split and frame scheduler | **partial**: recorder/replay + shared second GL context per window (no ping-pong) + 2-deep overlap + per-context SDF VAO bake (tag-selected; global batch/cache state inventoried in architecture.md, safe under handoff protocol since only the context-holding thread executes GL); benchmarked vs direct (Xvfb: raster -4% wall, pixel-identical; RESULTS.txt) — stays opt-in (`MEUI_RASTER_THREAD=1`) until RenderOffscreen capture into the stream lands | NOW design, per-backend | UI and raster work overlap; frame budget counters |
| TEXT-1 | Shaping architecture + corpus | **done (foundation)** | NOW | Arabic/Devanagari/RTL fixtures with clusters, bidi and glyph IDs |
| TEXT-2 | Pure-Go shaping engine | **done (standalone)** | NOW | shape runs with clusters, advances, bidi; tests |
| TEXT-3 | Glyph-ID renderer path | **default for complex scripts** | NOW + renderers | shaped GL/software/SDL GPU, Vulkan capture; Latin stays rune |
| TEXT-4 | i18n/RTL line breaking, locale formatting | **done (formatting)**: locale presets + number/currency/percent/date + lenient parse; SpinBox wired. UAX #14/RTL already done | NOW | RTL layout and selection tests |
| A11Y-1 | Richer semantics model and tests | **done**: model + widgets + QML; deterministic focus order (`Window.FocusOrder`, hidden subtrees excluded) | NOW | roles, states, values, actions; focus order remains |
| A11Y-2 | Android/iOS/desktop semantics bridges | **partial**: Android wire/action dispatch; device validation blocked | MAC/WIN + Android device | screen-reader smoke tests |
| IOS-1 | Post-fix simulator launch evidence | pending: macOS runner unavailable | macOS runner | clean launch log + screenshot |
| IOS-2 | iOS platform services | pending | macOS + device | permissions, files, connectivity, notifications, media, accessibility |
| DESKTOP-1 | macOS/Windows windowed runtime | **partial**: core cross-builds; no windowed runtime | MAC/WIN | real window/swapchain smoke |
| PKG-1 | One-command IPA/app/MSI/Linux package | **partial**: Linux formats + Windows zip + macOS .app structure | signed artifacts from CLI; Android release path Play-compliant (AAB, release signing, 16 KB alignment — CLI v0.5.9) | signed artifacts from CLI |

## P1 — competitive

| ID | Task | Status | Needs | Acceptance |
|---|---|---|---|---|
| DEV-1 | QML/asset hot reload | **partial**: QML preview + widget-state restore + CLI live reload | NOW | edit scene, see change; Go closures not preserved |
| DEV-2 | Go hot reload with state preservation | **blocked**: native Go has no safe code swap | needs interpreter/plugin or process restart + state store | documented in `hot-reload.md`; no false hot-reload claim |
| DEV-3 | Widget/layout inspector and frame overlay | **done (foundation)**: stats panel + tree listing + click-to-select picking + per-widget paint attribution (top-level children, inspector-only) | NOW | tree panel; paint breakdown |
| RENDER-1 | Impeller-class tessellation/path rendering | **partial**: host tessellation + stencil-then-cover on GL; CPU earcut cliff fixed (linked-ring + resume scan + AABB reject: 4096pt contour 17.2s -> 20ms, measured in tessbench_test.go); GPU tessellation declined with evidence (no tess stage in GLES3/WebGPU; convex fan fast path shipped: 16k-pt contour 463ms -> 8.4ms) | NOW | arbitrary paths without CPU triangulation cliffs |
| RENDER-2 | Full SDF texture-array pipeline on SDL GPU | **partial**: SDF quads batched (one buffer+draw per run, vertex-identical); SDL GPU RenderOffscreen pixel-verified on llvmpipe Vulkan (loadOp/rect-centre/BGRA-readback bugs fixed; the earlier blank was ours, not the driver's); full sdf8 program now default (compiler crash does not reproduce on current SDL/llvmpipe, pixel-verified); clip planes on SDF + rect-clip/colour-matrix on textured draws pixel-verified; plane clips now on rect/text pipelines too (rectclip/textclip variants, pixel-verified) | NOW | no simplified SDF fallback |
| RENDER-3 | Filters, masks, backdrop blur, opacity layers | **done (foundation)**: backdrop blur + 4x5 colour-matrix filters end-to-end (seam, software exact, GL shapes exact via mgPaint, GPU image channel-mixing via sdf8/text uniforms); clip-path masks already shipped | NOW | Flutter-like visual effects |
| RENDER-4 | Rotation/offscreen/partial-repaint paths | **partial**: damage accounting + opt-in scissored clear shipped; rotation/scale-aware hit testing shipped; SDL GPU offscreen pixel-verified on llvmpipe Vulkan | NOW | rotation-aware presentation, damage tracking |
| GESTURE-1 | Gesture arena and platform scroll physics | **done (arena+physics)**: arena, LSQ velocity, frame-clock flings, ScrollPhysics w/ bouncing overscroll + spring-back, pinch + double-tap recognizers; stylus pen decode (kind/pressure/tilt end-to-end), trackpad via wheel/fingers | NOW | disambiguation, fling, overscroll, trackpad, stylus |
| STATE-1 | State restoration and lifecycle | **done (foundation)**: envelope + shell persistence + cold-start deep link delivered once after restore; multi-window open | NOW | process death, deep-link cold start, multi-window |
| A11Y-3 | Semantics tests across widgets | **partial**: controls, tab panels/strips, lists/tables/menus | NOW | platform validation |
| TEST-1 | Cross-platform golden/font tests | pending | MAC/WIN | consistent goldens per platform |
| TEST-2 | Leak/soak/performance regression CI | **partial**: harness + soak + gfxinfo + `-max-p95-ms` budget + emulator CI workflow shipped; soak=10 emulator runs exercised (slow-drag sequences after fling-overshoot flakes); 1-hour nightly KVM soak leg added (android-smoke.yml soak-1h); visual draw tests now run per-process via scripts/run-visual.sh after EBO-bake/clip-fallback/guard fixes; fling-velocity flake fixed (window-boundary quantization) | NOW | 1-hour soak and p95 budgets |

## P2 — ecosystem

| ID | Task | Status | Needs | Acceptance |
|---|---|---|---|---|
| PLUG-1 | Stable plugin/FFI contract | **done (v1)**: `meui/plugin` registry + APIVersion handshake + lifecycle (StartAll/StopAll in App.Run), threading rules documented, worked example (`pluginhello`) | NOW design | documented lifecycle/threading rules |
| PLUG-2 | Native platform views | **done (Android)**: WebView host (emulator-verified page load), generic NativeView-by-class host (reflection; MapView-ready when Play Services is linked by the app), camera2 TextureView preview host (emulator virtual-camera verified); desktop/mac/win hosts open | MAC/WIN/Android | WebView/map/camera-preview host |
| PLUG-3 | Curated first-party plugins | **partial**: plugincamera/pluginmaps/pluginpush stubs shipped (QML registrations + PLUG-1 lifecycle); purchases stub shipped (pluginpurchases: PurchasesPanel + lifecycle) | LATER | camera, video, webview, maps, push, purchases |
| PKG-2 | Signed/notarized desktop installers | pending | MAC/WIN | CI artifacts |
| ECOSYS-1 | Module/plugin index | **shipped**: generated catalog `examples/module-index.{json,md}` via cmd/tools/moduleindex (latest tag per released module) | LATER | discoverable packages |
| DOC-1 | Performance and parity claims backed by data | **partial**: README + RESULTS.txt carry the measured numbers; legacy Skia baseline unavailable on Flutter 3.50 (Impeller-only; --enable-impeller removed) — needs an older Flutter toolchain | PERF-2 | no unmeasured FPS claims |

## Notes

- `PKG-1` now has `meui package`: a portable Linux tarball, Debian `.deb`, RPM,
  AppDir and AppImage, plus Windows `.zip` and macOS `.app` structure. AppImage
  was verified with an external `appimagetool` and pinned runtime. Signing,
  notarization, MSI and IPA remain.

- `PERF-1` is the new `meui-examples/cmd/tools/bench` tool. Software, GL paint
  and SDL GPU full-frame modes exist.
- `PERF-2` measured 2026-12-13: Flutter 3.50.3 (Impeller OpenGLES, release
  Linux) vs MeUI GL on the matched `examples/perfbench` scene (200-row lazy
  list, 9 cards, gradient + moving highlight; 1280×900, Wayland, Intel UHD 620).
  Flutter: p50 16.7ms, p95 17.8ms, ~50fps vsynced (402 frames/8s; Linux
  presents on vsync, so `-uncapped` changes nothing). MeUI before fixes:
  p50 18.7ms, p95 31.3ms, 102 draws/frame. Profiling found glyphs bypassing
  the unified SDF batch whenever the generated text program was ready, so
  every shape↔text alternation flushed both batches; routing non-LCD glyphs
  into the unified batch plus scissor dedupe (`meui-render-gl v0.3.21`) took
  MeUI to **1 draw/frame, paint p50 22.2ms → 1.5ms, wall p50 5.4ms / p95
  10.4ms at ~170fps uncapped**, screenshot byte-identical. Full tables:
  `meui-examples/examples/perfbench/RESULTS.txt`. Next: purego GL-state
  crossings (~30% cgocall), freetype shaping, `SDFBatchTexturedQuads`
  expansion, `os.Getenv` in the scissor path. Round 7 (`v0.3.27`/`v0.8.5`): ASCII array caches merged across
resolve/glyph/index/coverage; paint p50 0.76ms. Android ES3 (2026-12-13): ES 3.0 default context + safe VAO
registration + debug.meui.* property flags; emulator
(screenshots identical ES2 vs ES3). Legacy Skia baseline
still open.
- `FRAME-1` adds an env-configurable pacer to the SDL3 composite loop.
  `FRAME-2` adds opt-in `MEUI_VSYNC=1`; the default pacer yields to swap when
  vsync is explicit, avoiding double-throttling.
- `FRAME-4` adds an idle-frame gate. `meui.Window.NeedsPaint` includes running
  animations; `MarkPainted` clears the tree after a presented frame.
- `TEXT-1/TEXT-2` landed as `graphics/textshape`, with Arabic/Devanagari/bidi
  tests and Noto test fixtures. `graphics.FontImpl.ShapedText` bridges a loaded
  font to the shaper, and `MEUI_SHAPED_TEXT=1` enables the glyph-ID draw path
  in the GL renderer. Under the same gate, `Font.ShapedWidth` feeds
  `TextWidth` and `ShapedCaretX`/`ShapedIndexAtX` drive TextField carets and
  selection bands; mixed-bidi measurement/caret use visual run order. Word
  wrapping uses shaped widths and UAX #14 break opportunities, with a rune
  fallback when no permitted break fits. `Font.ForText` swaps to a system
  fallback when the primary face lacks a rune. Shaped drawing is the default for
  complex scripts on software, GL and SDL GPU models.
- `A11Y-1` landed as the neutral node model, `meui.AccessibilityTree`,
  defaults across common widgets, QML `accessibility*` properties, and virtual
  nodes for tabs, lists, tables and menus. `A11Y-2` is partial: App publishes
  the tree through the backend service and dispatches actions; Android carries
  the richer wire format, but device/TalkBack validation is blocked.
- `DEV-1` has a QML/asset preview reloader (`qmlpreview`) that restores common
  widget state, plus `meui run --watch` for process-restart live reload. `DEV-2` is blocked for native Go code:
  [`hot-reload.md`](hot-reload.md) records the options and the state-store design.

## Work that can start now

1. **PERF-1** benchmark harness and baseline.
2. **FRAME-1** frame pacer, then **FRAME-2/3** scheduler.
3. **TEXT-1** shaping corpus and architecture; **TEXT-2** pure-Go engine.
4. **A11Y-1** semantics model.
5. **DEV-1** QML/asset hot reload.
6. **PKG-1** Linux/Android packaging while macOS/Windows are unavailable.

Tasks marked **MAC/WIN** stay in the board but cannot be called verified from
this Linux host.

## Notes — 2026-12-14 update

- **Gesture arena (FRAME-adjacent): done.** Flutter-style per-pointer
  negotiation in `gestures.go` (`GestureArenaManager`), least-squares
  `VelocityTracker`, frame-clock `Fling` on `DefaultTicker` driven from
  `Window.Paint`; fixed 16ms timers removed from all scrollables.
  Regressions G20/G21 in `behavior-backlog.md` cover the two device
  scroll breaks found during rollout.
- **Soft keyboard (mobile IME): done on Android.** Verified end-to-end
  on emulator: tap field → keyboard shows → typed text lands. The chain
  needed lazy SDL text-input start, a sync hook for touch-synthesized
  events, and focus descent through wrapper widgets.
- **System bars parity: done.** Bars visible by default (no SDL
  fullscreen flag), edge-to-edge default in `AddWindow`, fitted scenes
  top-anchored. Measured top gaps on emulator: Phone ~60px physical,
  Hummock ~81px below the status bar (authored margins).
- **Qt-QML animations: done (foundation).** Property/Number/Color/Pause/
  Sequential/Parallel, `Behavior on`, State/Transition, item transforms.

- **ScrollPhysics + overscroll: done.** `meui.ScrollPhysics`
  (clamping/bouncing/never) on `ScrollbarHost`; ScrollPane/ListView/
  DelegateListView drags map through it, excess hands off to enclosing
  panes, bouncing springs back on the frame ticker with an edge glow.
  QML: `scrollPhysics: "bouncing"`.
- **Pinch + double-tap: done.** Window-level `ScaleRecognizer`
  (two-pointer team recognizer → `ScaleTarget`) and
  `DoubleTapRecognizer` (arena hold → `DoubleTapTarget`).
- **Text input types: done.** `platform.TextInputProps` end-to-end:
  TextField/TextArea `inputType`/`keyboardType`/`echoMode` (QML +
  Go) → shim → `SDL_StartTextInputWithProperties` (type,
  capitalization, autocorrect, multiline).
- **Selection handles: done.** TextField/TextArea paint edge handles
  when a selection exists; dragging one pins the opposite edge.
  (Double-tap word select already existed in both fields.)
- **State snapshot/restore: done (foundation).** `StateSnapshotter`
  Snapshot/RestoreSnapshot with window-tree capture by stable path,
  JSON round-trip tested; coexists with the hot-reload
  SaveState/RestoreState(any) API.
- **Inspector panel + frame counters: done (foundation).**
  `MEUI_INSPECTOR=1` paints frame-budget counters + shallow tree;
  `Window.FrameStats()` exposes ticker/layout/paint EMA+max. The
  UI/raster thread split itself remains future work.

- **Hardening sprint (2026-12-14):** STATE-1 host persistence
  (versioned envelope, shell lifecycle wiring), TEST-2
  `androidsmoke` harness (5/5 green on emulator), A11Y focus order
  (`FocusOrder()` + hidden-subtree fix + traversal tests), TEXT-4
  locale formatting + SpinBox wiring, DEV-3 inspector picking.

- **Rendering sprint (2026-12-14):** per-widget paint attribution
  (inspector), damage accounting + opt-in scissored damage clear
  (`MEUI_DAMAGE_REPAINT=1`), jank counters, device op recorder for
  raster replay (equivalence-tested, opt-in), SDL GPU SDF batching,
  stylus pen decode end-to-end (pressure/tilt on platform events,
  `Window.PointerPressure`).

- **Rendering completion sprint (2026-12-14):** live raster
  record/replay in the shim (`MEUI_RASTER_RECORD=1`, pixel-verified
  on emulator, same-thread execution; multi-context sharing is the
  remaining step), rotation-aware hit testing, SDL GPU
  RenderOffscreen (RT texture + download; headless-Vulkan pixel
  landing driver-limited), adaptive curve tessellation + cubics
  (were silently dropped), colour-matrix filters (software exact,
  GL shapes exact via mgPaint seam), androidsmoke soak + gfxinfo.

- **Ecosystem sprint (2026-12-14):** PLUG-1 contract + example,
  Android WebView native view (emulator-verified), smoke budgets +
  CI workflow, fling flake root-caused (UnixNano float quantization
  at the 100ms window boundary; keep-last-2 + endpoint fallback),
  cold-start deep link after restore, GPU colour-matrix channel
  mixing (sdf8 + text shaders, regenerated).

# MeUI roadmap

Status: 2026-12-14. Current core release: **v0.9.16** (`meui-gl` v0.5.40,
`meui-sdl` v0.1.12, `meui-android` v0.2.2, `meui-mobile` v0.5.4).
Broad parity goal is paused/blocked on external resources; see
[`parity-status.md`](parity-status.md).

This is the authoritative done/next list. Historical release notes remain in
[`PUBLISH.md`](https://github.com/sixnineone/meui/blob/main/publish/PUBLISH.md)
and module changelogs.

## Done

### Rendering architecture

- [x] Split SDL3 window/input/clipboard/lifecycle into `meui-sdl`.
- [x] Split the GL canvas, atlas, SDF and shader cache into
  `meui-render-gl` (`glrender`).
- [x] Move the renderer-neutral device adapter/factory into `meui-render`.
- [x] Remove `meui-gl`/`mobilegles` imports from the core module.
- [x] Freeze `mobilegles` as a compatibility module.
- [x] Keep `meui-gl` as the application-facing SDL3 + OpenGL adapter.

### Shaders

- [x] Canonical WGSL pipelines in `meui-shaders`.
- [x] Build-time generation of GLSL 330, GLES 300, SPIR-V, MSL, HLSL and DXIL.
- [x] Generated GLSL production paths for rect, triangles, glyph text and SDF8.
- [x] GL < 3.3 legacy GLSL fallback.
- [x] Eight-sampler SDF8 variant preserving the existing GL atlas layout.
- [x] SDL GPU pipelines for tri, rect, simplified SDF and text.

### SDL3 GPU backend

- [x] `meui-render-sdlgpu` device, pipelines, texture uploads and Canvas
  renderer (`graphics.Device`).
- [x] Vulkan, Metal and Direct3D 12 native driver selection.
- [x] Native GPU runtime smoke tests on Linux/Vulkan, macOS/Metal and
  Windows/D3D12 (offscreen render pass).
- [x] `cmd/canvas-demo` and `cmd/sdlgpu-demo`.

### Hosts and mobile

- [x] Gesture arena + frame-clock ticker (Flutter-style negotiation,
  least-squares velocity, vsync-integrated flings) — `gestures.go`/`ticker.go`.
- [x] Qt-QML animation layer: Property/Number/Color/Pause/Sequential/Parallel
  animations, `Behavior on`, State/Transition, item scale/rotation transforms.
- [x] Android soft keyboard end-to-end (lazy SDL text-input start, touch-synth
  sync hook, focus descent through wrappers) — verified on emulator 2026-12-14.
- [x] Visible system bars by default: no `SDL_WINDOW_FULLSCREEN` on Android,
  action bar hidden, transparent bars, edge-to-edge default in `AddWindow`.
- [x] Switch/RadioButton commit-on-release tap semantics.
- [x] ScrollPhysics (clamping/bouncing overscroll, spring-back, edge glow)
  across ScrollPane/ListView/DelegateListView; QML `scrollPhysics`.
- [x] Pinch (scale) and double-tap team recognizers (`ScaleTarget`,
  `DoubleTapTarget`).
- [x] Text input types end-to-end (`SDL_StartTextInputWithProperties`).
- [x] Selection handles with edge drag in TextField/TextArea.
- [x] Widget state snapshot/restore by tree path (JSON-shaped).
- [x] Frame-budget counters + inspector panel (`MEUI_INSPECTOR=1`).
- [x] Per-widget paint attribution (inspector, top-level children).
- [x] Damage accounting + opt-in scissored damage clear
  (`MEUI_DAMAGE_REPAINT=1`); jank counters in frame stats.
- [x] Device op recorder/replay prototype for raster threading
  (`graphics.RecordingDevice`, equivalence-tested, opt-in).
- [x] SDL GPU: batched SDF submission (one draw per run).
- [x] Stylus: SDL pen decode with pressure/tilt end-to-end.
- [x] Live raster record/replay (`MEUI_RASTER_RECORD=1`, same-thread).
- [x] Rotation/scale-aware hit testing.
- [x] SDL GPU RenderOffscreen (render-target texture + download).
- [x] Adaptive curve tessellation; cubic paths no longer dropped.
- [x] Colour-matrix filters (software + GL shapes at the paint seam).
- [x] androidsmoke soak mode + gfxinfo percentiles.
- [x] Plugin contract (`meui/plugin`): registry, API handshake, lifecycle.
- [x] Android WebView native view (`widgets.WebView` + JNI host).
- [x] Smoke budgets (`-max-p95-ms`) + emulator CI workflow; fling flake fixed.
- [x] Cold-start deep link delivered after state restore.
- [x] GPU colour-matrix channel mixing (sdf8 + text shaders).
- [x] Windows/macOS cross-builds of the GL stack.
- [x] iOS bridge module, Go c-archive and public Xcode host in
  `sixnineone/meui-ios`.
- [x] iOS device and arm64 simulator builds in CI.
- [x] iOS simulator install and launch reached; `UIApplication` double-entry
  crash fixed with `SDL_MAIN_HANDLED` and Release/debug-dylib settings.
- [x] Android platform module, APK path, mobile shell and services.
- [x] macOS dylib SDL loading and iOS main-handle SDL loading.

### Text

- [x] Pure-Go shaping foundation (`graphics/textshape`): bidi runs, script
  segmentation, glyph IDs/clusters/advances, Arabic/Devanagari fixtures.
- [x] Glyph-ID renderer path for complex scripts, UAX #14 line breaking,
  shaped wrapping/selection and whole-string font fallback.
- [x] Neutral accessibility model/tree, publication, action dispatch and
  virtual tab/list/table/menu nodes.
- [x] Locale-aware number/currency/date formatting (`TEXT-4`): presets,
  grouping, lenient parse, SpinBox wiring.
- [ ] Android/iOS/desktop screen-reader validation (`A11Y-2`).

### Developer loop

- [x] QML/asset preview reload (`qmlpreview`) with widget-state restore for
  text, selection, scroll and selected tabs.
- [x] `meui run --watch` process-restart live reload for Go/QML/resource edits.
- [x] Idle-frame gate: skip clear/draw/swap while nothing is dirty; animations
  and captures force a frame.
- [ ] Go-state-preserving hot reload (`DEV-2`): blocked for native Go; see
  [`hot-reload.md`](hot-reload.md).
- [x] In-window inspector (`MEUI_INSPECTOR=1`): frame counters, tree
  listing, click-to-select picking; `MEUI_INSPECTOR_TREE=1` outlines bounds.

### Tooling

- [x] `meui-cli` project manager, asset bundling and APK build.
- [x] `meui-examples` split and render-parity harness.
- [x] Published module versions across `meui`, `meui-sdl`, `meui-render`,
  `meui-render-gl`, `meui-gl`, `meui-shaders`, `meui-render-sdlgpu`,
  `meui-mobile`, `meui-android`, `meui-ios`, `meui-cli`, `meui-examples`.

## Timeline

| Date | Milestone |
|---|---|
| 2026-12-02 | Core renderer extraction, `meui-render`, `meui-sdl` split begins |
| 2026-12-03 | `meui-render-gl`, generated GLSL paths, SDL GPU Canvas, Android/mobile releases |
| 2026-12-04 | Native Vulkan/Metal/D3D12 runtime smoke passes; iOS host builds; docs/performance/roadmap refreshed |

See the [Flutter parity task board](parity-tasks.md) for the active work items.
Desktop widget quality work has its own record in
[`desktop-quality.md`](desktop-quality.md), including the
[`DPI policy`](dpi-policy.md) and
[`text-crispness evidence`](text-crispness.md) and the
[`editor rewrite`](editor-rewrite.md).

## Paused / blocked by environment

The goal is paused until the inputs in
[`parity-status.md`](parity-status.md#resume-checklist) are available. Items
below are the concrete dependencies, not a claim that they were completed.

- [ ] **iOS post-fix launch:** build/install/launch runs exist, but GitHub
  macOS simulator jobs are repeatedly queued and cancelled before a runner is
  assigned. Need a fresh `ci-sim.txt`/screenshot after the `SDL_MAIN_HANDLED`
  fix. No device run yet.
- [ ] **macOS OpenGL runtime:** hosted runner reaches
  `GL functions not loaded: no current GL context` even with the SDL window
  created. Needs a runner with a WindowServer/GL context.
- [ ] **Windows OpenGL runtime:** hosted runner has no usable GL 3.3 context,
  including with Mesa 26.3.1 llvmpipe. Needs a GPU runner or a working WGL
  software setup.
- [ ] **Full Canvas/window presentation on macOS and Windows:** native GPU
  evidence is offscreen render passes; the interactive swapchain path still
  needs a windowed host smoke test.
- [ ] **iOS platform services:** permissions, connectivity, notifications,
  location, camera/photo picker, audio, accessibility and deep-link polish.

## Next milestones

### P0 — runtime evidence

1. Record a clean iOS simulator launch and screenshot after the fix, then a
   signed device run.
2. Run generated-GL integration tests on a macOS/Windows machine with a current
   GL context.
3. Add a windowed SDL GPU Canvas smoke test on macOS/Windows CI with a GPU
   runner.

### P1 — performance parity

1. Implement the scene benchmark described in
   [`performance.md`](performance.md): MeUI GL, MeUI SDL GPU, Flutter Impeller
   and legacy Flutter/Skia on the same hardware.
2. Publish raw results and only then claim measured parity where the numbers
   support it.
3. Add frame-time instrumentation to the SDL GPU and GL present paths.

### P2 — rendering coverage

1. Evaluate the full SDF texture-array pipeline on SDL GPU (currently the
   simplified variant is used to avoid an SDL Vulkan pipeline-compiler crash).
2. Rotation-aware presentation paths.
3. Path/arc tessellation and offscreen rendering parity.
4. Production DXIL path via DXC/SDL_shadercross; keep naga DXIL experimental.
5. Vulkan backend on Android.

## Compatibility policy

- Pre-1.0: APIs can move; published modules are versioned together in
  `PUBLISH.md`.
- `mobilegles` is frozen; new code uses `meui-sdl`, `meui-render-gl`,
  `meui-render` and `meui-gl`.
- iOS is build-verified but **not runtime-verified**; do not advertise device
  support until the post-fix launch is recorded.

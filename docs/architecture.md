# Architecture

Status: current, 2026-12-14.

MeUI is one widget toolkit with a renderer-neutral drawing seam and two
first-class GPU paths. Applications declare a scene in QML or Go; the toolkit
lays it out and paints through `graphics.Device`; input is negotiated by a
per-pointer gesture arena (`gestures.go`) with least-squares velocity and
frame-clock flings driven from `Paint`; a backend translates those
Canvas commands to OpenGL, SDL3 GPU (Vulkan/Metal/Direct3D 12) or the software
test device.

## High-level stack

[![MeUI stack: application, core, renderer adapters and platform/GPU](diagrams/stack.png)](diagrams/stack.svg)

The stack has four layers:

1. **Application** — QML declares the surface, Go owns behaviour, and
   `meui-mobile` supplies the reusable mobile shell.
2. **`meui` core** — widgets, layout, QML/view binding, theming, the neutral
   `graphics.Device` seam and the software device.
3. **Renderer adapters** — `meui-render` selects a device;
   `meui-render-gl` implements OpenGL/GLES; `meui-render-sdlgpu` implements the
   SDL3 GPU Canvas. `meui-shaders` supplies generated shader artifacts.
4. **Platform + GPU** — `meui-gl`/`meui-sdl` host SDL3 windows and input;
   native APIs and OS hosts sit underneath. Android and iOS add their platform
   bridges.

## Runtime paths

[![Three renderer paths from Canvas commands to OpenGL, Vulkan/Metal/D3D12 or PNG](diagrams/renderers.png)](diagrams/renderers.svg)

The same Canvas commands drive three interchangeable devices:

- **`meui-render-gl`** — generated GLSL on GL 3.3+, legacy GLSL fallback below
  3.3; draws through OpenGL/GLES.
- **`meui-render-sdlgpu`** — records a Canvas frame and submits through SDL3
  GPU to Vulkan, Metal or Direct3D 12.
- **software device** — deterministic headless rendering used by screenshots,
  parity checks and pixel tests.

Input and lifecycle events enter through `meui-sdl`; a frame is produced only
when state is dirty. Shaders are generated at build time, not authored at run
time.

## Contracts

| Contract | Owner | Rule |
|---|---|---|
| `graphics.Device` | `meui/graphics` | the only drawing interface widgets see |
| `platform.App` / `platform.Window` | `meui/platform` | implemented by SDL/Android/iOS adapters |
| generated shader artifacts | `meui-shaders` | released with the consuming renderer |
| window/input/lifecycle | `meui-sdl` | no drawing, no shaders |
| renderer selection | `meui-render` | core never imports a renderer |

See [`rendering-platforms.md`](rendering-platforms.md) for the shader/backend
details, [`roadmap.md`](roadmap.md) for runtime status and
[`performance.md`](performance.md) for Flutter parity scope.

## FRAME-3: raster-thread seam (assessment, 2026-12-14)

`graphics.RecordingDevice` records a frame's `Device` ops (paints,
paths and dash arrays deep-cloned at record time, so the log is safe
to hand across goroutines — covered by `TestRecordingHandoffIsolation`
under `-race`). The SDL3 shim replays the log at frame end when
`MEUI_RASTER_RECORD=1` (same-thread today, pixel-verified on desktop
and emulator; replay of a trivial 37-op frame measured ~42µs after
warm-up — the cost is the clone-on-record allocations, acceptable
only while the split is opt-in).

What a true raster thread still needs, per backend:

1. **A second GL context sharing resources** (SDL: `SDL_GL_CreateContext`
   with share group; Android: EGL share contexts). The renderers'
   process-global batch/cache state (`sdfBatch`, `cachedProgram`, …)
   is single-context today and must become per-context or lock-step
   with the raster thread.
2. **Resource ownership rules**: `Image`/`Font` ops in the log carry
   pointers; texture upload must happen on the raster thread (or the
   log must carry CPU pixels and upload lazily there). Glyph atlases
   are the hot case.
3. **Back-pressure**: one recorded frame in flight; UI thread blocks
   or drops to the direct path when the raster thread lags.

Until (1) lands, `MEUI_RASTER_RECORD=1` stays a measurement seam, not
a scheduling feature. The direct path remains the default everywhere.

Update (2026-12-14, frame3 sprint): `MEUI_RASTER_THREAD=1` now hands
each recorded frame to a dedicated goroutine that unbinds/binds the
window context across threads (UI thread `UnmakeCurrent`s first —
GLX/EGL refuse context steals), replays, flushes and swaps, with
one-frame back-pressure. Update (2026-12-15, frame4): the shim now
applies its Save/Scale/Translate on the wrap canvas, so the density
scale enters the recorded stream; both record modes render
fullscreen-correct on desktop and Android (byte-identical frames).
Update (2026-12-15, bulk Slice 1): double-buffered overlap shipped
(2 frames in flight; UI records N+1 while the raster goroutine
replays N, resize drains first). The raster goroutine now binds a
dedicated *shared* second GL context created on the UI thread
(ctx2, released there so the raster thread can bind it without
stealing ctx1) — no more MakeCurrent ping-pong. One hard constraint
found en route: VAOs are not shareable objects, so the SDF VAO fast
path is disabled in the shared context (legacy per-flush attrib
setup runs there; `SetSDFVAOEnabled`).

Per-context state inventory (meui-render-gl globals a full split
must key or serialize): sdfBatch/triBatch/shapeBatch/textBatch
(+ their VBOs/caps), binding caches (cachedProgram/VBO/IBO/VAO/
Attribs), screenWidth/Height, scissorState, clipPlaneState+clipGen,
clipDepth, rect/shape/text/blur renderer singletons, generated*
shader states + UBOs, quadIBO, pathCache, atlasCache/fontCache,
gradientAtlas, pathStencil* cache, stats atomics. Today they are
safe under the handoff protocol (only the context-holding thread
executes GL; recording touches none of them) and the render lock
serializes UI-thread GL helpers. A true concurrent split (UI thread
issuing GL while raster replays) requires keying the batches and
caches per context; that remains future work.

## Source

The diagrams are D2 sources in [`diagrams/`](diagrams/). Regenerate them with:

```sh
d2 --theme 0 --layout elk --pad 30 docs/diagrams/stack.d2 docs/diagrams/stack.svg
d2 --theme 0 --layout elk --pad 30 docs/diagrams/stack.d2 docs/diagrams/stack.png
d2 --theme 0 --layout tala --pad 30 docs/diagrams/renderers.d2 docs/diagrams/renderers.svg
d2 --theme 0 --layout tala --pad 30 docs/diagrams/renderers.d2 docs/diagrams/renderers.png
```

The PNGs are embedded in the README and this page; the SVGs are the scalable
versions.

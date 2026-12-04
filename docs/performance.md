# Rendering performance and Flutter parity

Status: implementation record, 2026-12-04.

This document separates three things that are often conflated:

1. **Design parity** — does MeUI use the same class of GPU techniques as the
   renderer it is compared with?
2. **Feature parity** — can it draw the primitives a widget toolkit needs
   without falling back to a slow path?
3. **Measured parity** — has the same scene been timed on the same hardware
   against a specific Flutter engine version?

MeUI currently has (1) and (2) for its supported paths. It does **not** have a
recorded (3) against either Flutter renderer.

## Engines being compared

| Engine | What it is |
|---|---|
| **Flutter Impeller** | Flutter's rendering backend built around precompiled shader variants and a Metal/Vulkan pipeline; replaces Skia on supported targets. |
| **Legacy Flutter (Skia)** | The pre-Impeller Flutter renderer, built on Skia's GPU backend. It batches through Skia and historically paid runtime shader/pipeline costs that Impeller was created to remove. |
| **MeUI GL** | `meui-render-gl` + `meui-gl`: immediate-mode batching over OpenGL/GLES, with generated GLSL on GL 3.3+ and a legacy GLSL fallback. |
| **MeUI SDL GPU** | `meui-render-sdlgpu`: a `graphics.Device` Canvas recorder over SDL3 GPU, selecting Vulkan, Metal or Direct3D 12. |

## Design parity

| Technique | Impeller | Legacy Flutter/Skia | MeUI GL | MeUI SDL GPU |
|---|---|---|---|---|
| Precompiled backend shaders | yes | partial / historical runtime compilation | GLSL generated at build, driver-compiled once at startup; legacy fallback | yes, generated SPIR-V/MSL/DXIL |
| Batched geometry | yes | yes via Skia | yes, per primitive class | yes, per frame |
| Glyph atlas | yes | yes | yes | yes |
| Analytic AA | yes | yes | yes | yes |
| SDF shapes/images | Impeller path rendering | Skia paths | SDF batch with eight atlas samplers | simplified SDF pipeline |
| Explicit pipeline objects | yes | Skia-managed | GL programs + UBOs | SDL GPU pipelines |
| Push/UBO updates | backend-specific | backend-specific | UBOs | SDL push uniforms |
| Dirty-driven repaint | Flutter retained tree | Flutter retained tree | yes | yes |
| Virtualised lists | app/framework | app/framework | yes (`VirtualList`) | same widget layer |

The GL 3.3+ path embeds generated GLSL and compiles/links it once during
renderer initialization; it does not generate or compile shader source per
frame. The SDL GPU path selects embedded artifacts and creates pipelines once.
That captures Impeller's main motivation — avoid per-frame and first-use shader
compilation jank — without claiming Impeller's build-time Metal/SPIR-V
precompilation on the GL path (GLSL is still driver-compiled at startup).

## Where MeUI is not at Impeller level

- **No tessellation pipeline.** MeUI uses analytic AA, SDF rectangles/shapes and
  triangle batches; Impeller's tessellator handles arbitrary paths differently.
- **No equivalent of Impeller's depth/stencil-based path rendering.** Large
  vector paths remain CPU-tessellated/triangulated before reaching the batch.
- **SDL GPU pipeline coverage is narrower.** The SDL GPU backend currently uses
  the simplified SDF variant, not the full texture-array SDF pipeline. Rotation,
  path/arc tessellation and full window/swapchain parity are not yet exercised.
- **No frame-time budget instrumentation in production.** The software device
  and headless tests measure correctness, not frame pacing.
- **No head-to-head benchmark.** A Flutter scene and a MeUI scene have not been
  run on the same device with the same workload and recorded in this repository.

## Software baseline (2026-12-04)

Command:

```sh
go run ./cmd/tools/bench -scene examples/parity/parity.qml -frames 120 -warmup 30
```

Environment: Linux x86_64, Go 1.27.4, software device, 1280×900. Result:

| metric | value |
|---|---|
| paint p50 | 65.9 ms |
| paint p95 | 92.9 ms |
| paint p99 | 113.0 ms |
| allocations | 9.48 MB/frame |

Raw JSON: [`bench/parity-software.json`](bench/parity-software.json). A second
run of the same scene measured p50 58.3 ms / p95 68.0 ms, so run-to-run variance
on this desktop is material; compare trend lines, not single millisecond values.

This is the deterministic software rasterizer, not the GPU path and not a
Flutter comparison. It is recorded to make regressions visible and to give the
GL/SDL GPU modes a reference point.

Local GL paint baseline (Linux X11, Mesa GL context, not CI):

```sh
go run ./cmd/tools/bench -backend gl -scene examples/parity/parity.qml -frames 120 -w 1280 -h 900
```

| metric | value |
|---|---|
| paint p50 | 24.2 ms |
| paint p95 | 33.6 ms |
| paint p99 | 38.5 ms |
| allocations | 0 B/frame |

Raw JSON: [`bench/parity-gl.json`](bench/parity-gl.json).

SDL GPU full-frame baseline (clear + paint + present), same scene:

| metric | value |
|---|---|
| full frame p50 | 16.3 ms |
| full frame p95 | 27.9 ms |
| full frame p99 | 29.0 ms |
| allocations | 0 B/frame |

Raw JSON: [`bench/parity-sdlgpu.json`](bench/parity-sdlgpu.json).

GL mode measures the toolkit paint section inside the real SDL/GL frame; clear,
flush and swap are excluded. SDL GPU mode includes them, so its row is **not**
paint-only and is not directly comparable to the software/GL rows.

### Idle-frame smoke

A window with no dirty widgets and no animation was measured locally after the
idle-frame gate landed: **2 paints in 500 ms** instead of roughly 30 at the
60 Hz cap. An animation running for 500 ms kept painting for its duration and
then stopped. This is a behavior smoke, not a benchmark.

## Frame policy

- Default: 60 Hz frame pacer, swap interval 0.
- `MEUI_FPS=0`: uncapped pacer; still swap interval 0.
- `MEUI_VSYNC=1`: swap interval 1 and the default pacer yields; an explicit
  `MEUI_FPS` still applies.
- Recording/capture requests force a frame through the idle gate.

## What has been measured

Recorded runtime smoke results, not performance:

| Platform | Driver | Result |
|---|---|---|
| Ubuntu 24.04 + Mesa | Vulkan | pass |
| macOS arm64 | Metal | pass |
| Windows Server 2025 | Direct3D 12 | pass |

These are native device/render-pass smoke tests in
`meui-render-sdlgpu/.github/workflows/runtime.yml`; they prove backend execution,
not throughput. Generated GLSL integration tests pass locally on Linux/X11;
macOS and Windows hosted runners fail earlier with `no current GL context`.

## Benchmark plan

To turn design parity into measured parity, the harness should:

1. Use one scene with fixed geometry and text: N rounded rects, M glyph runs,
   one large image and one scroll/virtual-list update per frame.
2. Record CPU frame time (layout + record + submit), GPU time where available,
   and dropped-frame count at 60/120 Hz.
3. Run the same scene on the same hardware in:
   - MeUI GL 3.3 and SDL GPU (Vulkan/Metal/D3D12 where available);
   - Flutter Impeller (Metal/Vulkan) and the legacy Skia renderer pinned to a
     specific Flutter SDK version;
   - release builds, warm shader caches, 1,000-frame samples.
4. Publish the raw CSV, device/OS/driver versions and the benchmark commit.
5. Treat a result as parity only when the confidence interval overlaps; do not
   compare numbers from different scenes or hardware.

Until that exists, the correct public statement is: **MeUI is designed for
Impeller-class batching and precompiled shaders, and beats the old per-widget
draw model; no measured Flutter parity is claimed.**

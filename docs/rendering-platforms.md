# Rendering and platform structure

Status: implemented architecture, 2026-12-04.

Current stack:

| Module | Version | Role |
|---|---|---|
| `meui` | v0.5.25 | widgets, QML, theme, platform seam, neutral `graphics` |
| `meui-sdl` | v0.1.5 | SDL3 window/input/IME/lifecycle/clipboard; no drawing |
| `meui-render` | v0.2.7 | renderer-neutral `graphics.Device` adapter/factory |
| `meui-render-gl` | v0.3.13 | OpenGL/GLES canvas, atlas, SDF and generated GLSL |
| `meui-gl` | v0.5.16 | application-facing SDL3 + OpenGL adapter |
| `meui-shaders` | v0.1.4 | canonical WGSL and generated backend artifacts |
| `meui-render-sdlgpu` | v0.2.7 | SDL3 GPU Canvas backend (Vulkan/Metal/D3D12) |
| `meui-mobile` | v0.4.4 | reusable mobile shell |
| `meui-android` | v0.1.12 | Android host and platform services |
| `meui-ios` | v0.1.3 | iOS bridge and Xcode/SDL3 host |
| `meui-cli` | v0.1.17 | project manager, bundling, APK |
| `meui-examples` | v0.1.28 | examples, harnesses, tools |

`mobilegles` is a frozen compatibility module and is not in this stack.

## Decision

Use **two first-class renderer paths** over one neutral `graphics.Device` seam:

1. **GL/GLES** for broad compatibility, older hardware, Android and the
   desktop fallback.
2. **SDL3 GPU** for Vulkan, Metal and Direct3D 12, with WGSL as the canonical
   shader source.

Applications pick one renderer path at build/startup. The widget layer never
imports a GPU API.

## Why multiple shader formats

| Backend | Consumes | Platforms |
|---|---|---|
| OpenGL/GLES | GLSL 330 / GLSL ES 300; legacy 120/ES 100 fallback | Linux, Windows, macOS, Android, iOS |
| Vulkan | SPIR-V | Linux, Windows, Android |
| Direct3D 12 | DXBC SM 5.1 or DXIL SM 6.x | Windows |
| Metal | MSL or metallib | macOS, iOS |

SDL3's GPU API consumes `SPIRV`, `DXBC`, `DXIL`, `MSL` and `METALLIB`. MeUI
generates the formats from one WGSL source and embeds the artifacts, so no
shader compiler is needed at run time.

## Module contract

```text
meui
  ├─ meui-mobile
  ├─ meui-render            graphics.Device adapter/factory
  │    ├─ meui-render-gl    GL/GLES canvas + generated GLSL
  │    │    └─ meui-gl      SDL3 app adapter + GL renderer
  │    └─ meui-render-sdlgpu SDL3 GPU canvas
  ├─ meui-sdl               SDL3 window/input/lifecycle
  ├─ meui-android           Android host/services
  └─ meui-ios               iOS bridge + Xcode host
```

Rules:

- `meui` must never import a renderer, SDL or a GPU API.
- `meui-sdl` must not own shaders or draw.
- `meui-render-*` must not own Android/iOS platform services.
- Generated shader artifacts and the consuming renderer release together.

## Shader pipeline

```text
meui-shaders/
  shaders/            canonical WGSL
  generated/glsl330   OpenGL 3.3
  generated/gles300   OpenGL ES 3.0
  generated/spirv     Vulkan
  generated/msl       Metal
  generated/hlsl      Direct3D HLSL
  generated/dxil      experimental DXIL
  cmd/shaderc         build-time generator (gogpu/naga)
```

Pipelines: `tri`, `text`, `blur`, `rect`, `sdf`, `sdf8`, `sdf_simple`, `shape`.

GL resource layout:

- vertex stage: textures set 0, uniforms set 1
- fragment stage: textures/samplers set 2, uniforms set 3

SDL GPU uses native push uniforms (`SDL_PushGPU*UniformData`), not bound uniform
buffers. The GL production path uses generated rect/tri/text/SDF8 shaders on
GL 3.3+; older contexts use the legacy GLSL fallback. SDL GPU uses triangular
pipelines for tri, rect, simplified SDF and text.

DXIL from naga is still experimental. Production D3D12 should use
DXC/SDL_shadercross-compiled HLSL; Vulkan remains the fallback.

## Platform hosts

| Host | Window/input | Services | Renderer status |
|---|---|---|---|
| Linux | `meui-sdl` + `meui-gl` | SDL3 | GL integration tests pass locally; Vulkan SDL GPU offscreen pass |
| Windows | `meui-sdl` + `meui-gl` | SDL3/Windows files | cross-builds; D3D12 SDL GPU offscreen pass; hosted GL runtime needs a current GL context |
| macOS | `meui-sdl` + `meui-gl` | SDL3/macOS files | cross-builds; Metal SDL GPU offscreen pass; hosted GL runtime needs a current GL context |
| iOS | Xcode host + `meui-sdl` | `meui-ios` ObjC bridge | builds; simulator install/launch reached; post-fix launch unverified |
| Android | SDLActivity host | `meui-android` Java/JNI | GLES production; APK path verified |

## Runtime evidence

| Test | Platform | Result |
|---|---|---|
| `TestOffscreenClear` | Linux/Vulkan | pass |
| `TestOffscreenClear` | macOS/Metal | pass |
| `TestOffscreenClear` | Windows/D3D12 | pass |
| generated GLSL draw/readback | Linux/X11 | pass (local, opt-in) |
| generated GLSL draw/readback | macOS hosted | fail: no current GL context |
| generated GLSL draw/readback | Windows hosted + Mesa | fail: no current GL context |
| iOS simulator launch | macOS hosted | crash fixed; post-fix run pending runner |

The offscreen tests prove native command submission, not interactive swapchain
presentation. See [`roadmap.md`](roadmap.md) for the remaining runtime work.

## Backend selection

- GL: `meui-gl` + `meui-render-gl`; `MEUI_GL3=1` requests a GL 3.3
  compatibility context on desktop.
- SDL GPU: `meui-render-sdlgpu` with native driver selection
  (`vulkan`/`metal`/`direct3d12`); `cmd/canvas-demo` is the reference host.
- Headless: the software device in `meui/graphics` (not GL).

A missing backend or shader bundle should be a startup error, not a blank
window.

## Release consequences

- `meui-render-sdlgpu` and `meui-shaders` artifacts are released together.
- Binary size: mobile builds should link only the backend they use.
- CI matrix should grow to: Linux GL + Vulkan, Windows D3D12, macOS Metal, iOS
  simulator Metal, Android GLES, with shader generation as one reused job.
- Runtime claims must distinguish offscreen command submission from windowed
  presentation and from measured performance.

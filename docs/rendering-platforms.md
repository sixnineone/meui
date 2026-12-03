# Rendering and platform structure for desktop + Apple

Status: proposal. The current published stack is core v0.5.6, meui-render v0.1.0,
meui-gl v0.3.8, meui-mobile v0.3.5, meui-android v0.1.5, meui-ios v0.1.0.

## Decision in one sentence

Keep the GL/GLES backend as the compatibility path, and make an **SDL3 GPU
backend with WGSL as the canonical shader source** the strategic path for
Windows, macOS and iOS. Use `gogpu/naga` as a build-time shader compiler, not as
a runtime dependency of the toolkit.

## Why multiple shader languages are unavoidable

The native APIs do not consume one format:

| Backend | Consumes | Platforms |
|---|---|---|
| OpenGL / GLES | GLSL 330 core / GLSL ES 300 | Windows, Linux, macOS (deprecated GL), iOS (deprecated GLES), Android |
| Vulkan | SPIR-V | Windows, Linux, Android |
| Direct3D 12 | DXBC SM 5.1 or DXIL SM 6.x | Windows |
| Metal | MSL source or a precompiled metallib | macOS, iOS |

SDL3 3.4.2's GPU API already names exactly these formats:
`SDL_GPU_SHADERFORMAT_SPIRV`, `DXBC`, `DXIL`, `MSL`, `METALLIB`
(`SDL_gpu.h`).

There are only two sane organizations:

1. **Per-API shader variants** (GLSL desktop/mobile, MSL, HLSL/DXIL, SPIR-V),
   generated from one source.
2. **A compatibility API everywhere** (OpenGL on all four platforms), which
   means one shader family but accepts deprecation and weaker future support on
   Apple and Windows.

We should do both, in that order of risk: GL now, GPU/Metal/D3D12 next.

## Target module layout

```text
meui                  core: widgets, QML, theme, platform seam, graphics types
meui-render           renderer contract, device registration, backend selection
meui-render-gl        GL/GLES backend: current mobilegles GL renderer + GLSL
meui-render-sdlgpu    SDL3 GPU backend: Vulkan/D3D12/Metal, WGSL artifacts
meui-sdl              SDL window/input/lifecycle/platform; no drawing API
meui-mobile           mobile shell
meui-android          Android platform bridge + Java
meui-ios              iOS platform bridge + Objective-C host
meui-cli              project manager, asset/shader bundling, APK/IPA
meui-shaders          canonical WGSL + generated GLSL/MSL/HLSL/SPIR-V/DXIL
meui-examples         demos, harnesses, tools
```

`meui` must never import a renderer. `meui-sdl` must not own shaders or a GPU
API. `meui-render-*` must not own Android/iOS platform services.

The current names are transitional:

- `mobilegles` is the GL/GLES implementation, but it also contains the SDL
  window/event pump. Split the window/event half into `meui-sdl` and keep the GL
  drawing half in `meui-render-gl`.
- `meui-gl` currently combines the SDL platform adapter and the GL adapter.
  After the split it becomes `meui-sdl`; a compatibility module can re-export the
  old import path for one release.
- `meui-render` currently means the graphics Device adapter. Keep that name for
  the contract/selector and put concrete backends in suffixed modules.

## Shader pipeline

Canonical source: **WGSL**, one file per pipeline stage.

```text
meui-shaders/
  src/rect.wgsl
  src/sdf.wgsl
  src/text.wgsl
  generated/
    glsl330/rect.{vert,frag}
    gles300/rect.{vert,frag}
    hlsl/rect.{vert,frag}
    spirv/rect.{vert,frag}.spv
    msl/rect.{vert,frag}.msl
    dxil/rect.{vert,frag}.dxil
  manifest.json          # entry points, bindings, vertex layouts
```

Build tool: `meui-shaders/cmd/shaderc`, a Go tool that uses
[`gogpu/naga`](https://github.com/gogpu/naga):

- WGSL → SPIR-V (validated with `spirv-val`)
- WGSL → GLSL 330/ES 300 for the GL backend
- WGSL → MSL for Metal
- WGSL → HLSL; compile to DXBC/DXIL with the platform DXC/SDL_shadercross step
- reflection output from naga's `TranslationInfo` to keep Go pipeline layouts
  and shader bindings in sync

Commit generated shaders (or publish them as a release artifact) so end users do
not need a shader compiler. Runtime compilation remains a development flag.

Why WGSL and not GLSL as the source:

- naga's WGSL frontend is the mature one; its GLSL *input* frontend is still a
  preview.
- WGSL is the common source for SPIR-V, MSL, HLSL and GLSL outputs.
- The same WGSL can drive `meui-render-sdlgpu` and a future WebGPU backend.

DXIL caveat: naga's DXIL backend is experimental. For production Windows D3D12,
compile naga's HLSL with DXC or SDL_shadercross at build time, validate with
`dxc`/`IDxcValidator`, and keep GL/Vulkan as fallback when DXIL is unavailable.
Metallib should likewise be produced by Xcode's Metal tools in CI, not at app
startup.

## Backend selection

- A `render.Backend` contract owns surface creation, shader bundle selection and
  the `graphics.Device` factory.
- `meui-render-gl` registers `gl`.
- `meui-render-sdlgpu` registers `sdlgpu` with a preferred native API:
  `metal`, `d3d12`, `vulkan`, or `auto`.
- Selection is compile-time **and** runtime:
  - build tags decide which backends are linked (mobile builds should link one);
  - `MEUI_GRAPHICS_API=gl|metal|d3d12|vulkan|auto` selects among linked backends;
  - `MEUI_GPU_DEBUG=1` enables validation where available.
- Shader artifacts are chosen by the backend, never by the widget layer.
- A missing backend or shader bundle is a startup error with the requested API
  and the compiled-in list, not a silent blank window.

## Platform hosts

| Host | Window/input | Platform services | Renderer |
|---|---|---|---|
| Windows | `meui-sdl` | build-tagged Windows files in `meui-sdl` initially; a `meui-windows` module only when native services grow | GL or SDL GPU (D3D12/Vulkan) |
| macOS | `meui-sdl` | same pattern; macOS ObjC services can move to `meui-macos` | GL or SDL GPU (Metal) |
| iOS | Xcode host | `meui-ios` ObjC bridge | Metal via SDL GPU; GLES fallback temporarily |
| Android | SDLActivity host | `meui-android` Java/JNI | GLES now; Vulkan later |

Do **not** create a repo per OS just for the sake of symmetry. Create
`meui-windows`/`meui-macos` only if their native service surface becomes large
enough to justify a module. The clear boundary is *window/input* vs *platform
services* vs *GPU API*, not the operating system alone.

## Is gogpu necessary?

Useful, but not as a wholesale replacement.

- [`gogpu/naga`](https://github.com/gogpu/naga) — **directly useful.** Pure Go
  WGSL compiler with SPIR-V, MSL, GLSL, HLSL and experimental DXIL output. This
  is the missing build-time piece for one shader source across four APIs. MIT.
- [`gogpu/wgpu`](https://github.com/gogpu/wgpu) — **ideas and a possible future
  backend.** Pure Go WebGPU over Vulkan/Metal/D3D12/GLES. Its own support table
  says iOS is untested and Android arm64 is preview; adopting it now would make
  iOS less proven than SDL3 + Metal. Its backend-registration, HAL and shader
  cache designs are worth copying.
- [`gogpu/gogpu`](https://github.com/gogpu/gogpu) — windowing/framework; mostly
  duplicates SDL3 and our platform bridges. Not necessary.
- `gogpu/gg` — 2D graphics ideas, but our text/atlas/SDF pipeline is already
  specialized. Not necessary.

So: **take naga, take wgpu's architecture ideas, do not replace SDL3 yet.**

## Migration order

1. Split `mobilegles` window/event code into `meui-sdl`; move the GL drawing
   code into `meui-render-gl`. Keep compatibility re-exports.
2. Port the current GLSL shaders to WGSL and generate GLSL 330 + ES 300.
   Validate against the existing render-parity corpus on Linux and Android.
3. Add `meui-shaders` with the `shaderc` tool and golden artifacts. Add
   `spirv-val`, `glslang`, `dxc` and Xcode Metal validation to CI.
4. Add `meui-render-sdlgpu` with Metal first (macOS), then D3D12 (Windows), then
   Vulkan. Keep GL as the fallback and for older hardware.
5. Add Windows/macOS hosts around `meui-sdl`; iOS moves from GLES to Metal.
6. Only after Metal/D3D12 are stable should `meui-render-gl` become optional.

## Build and release consequences

- `meui-render-sdlgpu` and shader artifacts must be released together; a backend
  without its generated shaders is a broken release.
- `meui-cli` needs a `meui build --renderer` / `--gpu-api` selection and a shader
  bundle step.
- Mobile binaries should link only the backend they use.
- CI matrix: Linux GL + Vulkan, Windows GL + D3D12, macOS Metal, iOS simulator
  Metal, Android GLES. Shader generation is a single job whose artifacts are
  reused by every matrix entry.

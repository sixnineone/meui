# Project split — completed architecture

Status: complete, 2026-12-04. This document records the final layout and why the
split happened; it is no longer a proposal.

## Final layout

```text
meui                  widgets, QML, view/behaviour, theme, neutral graphics,
                      platform seam, software device
meui-mobile           reusable mobile shell
meui-render           graphics.Device adapter/factory
meui-render-gl        GL/GLES canvas, text, SDF, generated GLSL
meui-render-sdlgpu    SDL3 GPU Canvas backend (Vulkan/Metal/D3D12)
meui-sdl              SDL3 window/input/IME/lifecycle/clipboard; no drawing
meui-gl               application-facing SDL3 + GL adapter
meui-shaders          canonical WGSL + generated backend artifacts
meui-android          Android host + Java/JNI platform services
meui-ios              iOS bridge + Xcode/SDL3 host
meui-cli              project manager, asset bundling, APK
meui-examples         examples, harnesses, tools
```

`mobilegles` remains published only as a frozen compatibility module.

## What changed

1. **CLI extracted** into `meui-cli`; `cmd/meui` is the real command.
2. **Android Java/JNI extracted** into `meui-android`; the Java package is
   `dev.meui.platform`.
3. **Renderer/window split:** `mobilegles` drawing became `meui-render-gl`; its
   SDL window/event pump became `meui-sdl`.
4. **Device adapter split:** `meui-render` owns the neutral `graphics.Device`
   adapter and factory; core no longer imports a renderer.
5. **Examples/tools extracted** into `meui-examples`, so core has no renderer or
   SDL dependency.
6. **Android/iOS platform code** lives in their own modules, not in the GL
   renderer.
7. **Core types inverted:** Paint, Image, Path, fonts, key codes, cursors and
   clipboard behavior are core-owned; renderer/SDL modules install adapters.

## Dependency rules

- `meui` imports no renderer, SDL or GPU API.
- `meui-render-gl` imports `meui-sdl` for window/context and `meui-shaders`
  artifacts for drawing; it does not import Android/iOS services.
- `meui-render-sdlgpu` imports `meui-sdl` and SDL GPU bindings; it has its own
  Canvas renderer.
- `meui-gl` wires the platform adapter and the GL renderer for applications.
- `meui-mobile` depends only on core.
- Hosts depend on the libraries; libraries do not depend on hosts.

## Compatibility

- `mobilegles` is frozen. New code should use `meui-render-gl` + `meui-sdl` +
  `meui-gl`.
- Module versions are independent but released together when a contract changes;
  see [`PUBLISH.md`](https://github.com/sixnineone/meui/blob/main/publish/PUBLISH.md).
- Pre-1.0: APIs can still move.

## Non-goals

- One repository per OS. Windows/macOS platform services stay build-tagged in
  `meui-sdl`/`meui-gl` unless they become large enough to justify a module.
- Renderer code in the core module.
- Android/iOS platform services inside a renderer.

# Splitting the MeUI projects

This is a boundary proposal. **Phase 1 has landed:** the CLI moved to `meui-cli` and the Android Java/Go service bridge moved to `meui-android`. **Phase 2 complete, phase 3 in progress:** `platform`, `keymap` and the library packages of `graphics` no longer import `mobilegles`. Paint, Image, Path and fonts are core-owned; renderer-backed devices live in `meui-gl/render` and are installed through `graphics.RegisterDeviceFactory`. Examples, harnesses and tools moved to `meui-examples`, so the core module has no `meui-gl` or `mobilegles` requirement at all. The renderer-backed Device moved to `meui-render`; `mobilegles` still contains the low-level GL renderer plus the SDL window pump, so extracting `meui-sdl` remains the last structural split. It is written
because the current names hide real responsibilities: the OpenGL/GLES renderer
is `mobilegles`, while `meui-gl` is the SDL3 platform/windowing adapter and the
Android JNI/Java bridge. The Java code is therefore in the project whose name
suggests OpenGL, and the core module currently depends on the renderer.

## Current reality

| Module | What it actually contains |
|---|---|
| `meui` | Widgets, layout, QML, theme, resources, platform seam, **plus the CLI project manager and most examples/tests**. Production `platform` and `graphics` files import `mobilegles`. |
| `mobilegles` | GL/GLES renderer, text/atlas/shaders, **plus the SDL3 window, event pump, input mapping and X11 window**. |
| `meui-gl` | SDL3 `platform.App` adapter, desktop window wrapper, **plus all Android Go/JNI code and three Java classes**. |
| `meui-mobile` | Reusable mobile shell; its examples import `meui-gl`. |
| private `flipmode.dev/meui-android` | Android host. |
| private `flipmode.dev/meui-ios` | Unverified iOS host scaffold. |

The dependency graph is not acyclic at the module level. `meui` requires
`meui-gl` and `mobilegles` for examples and harnesses, while `meui-gl` requires
`meui`. More importantly, core packages import renderer types:

```text
meui/platform/clipboard.go   -> mobilegles
meui/platform/cursor.go      -> mobilegles
meui/platform/keycode.go     -> mobilegles
meui/graphics/image.go       -> mobilegles
meui/graphics/types.go       -> mobilegles
meui/graphics/font.go        -> mobilegles
```

So a pure headless/QML user still pays for the renderer, and no backend can be
swapped without touching core. This is the real split problem; moving the Java
folder alone would only rename the confusion.

## Target layering

```text
                    meui
       core types, widgets, QML, platform interfaces
                 /                  \
        meui-mobile               meui-render
          shell                 GL/GLES canvas, text, shaders
                                     |
                                  meui-sdl
                            window, events, input, SDL3
                                   /       \
                          meui-android   meui-ios
                          JNI + Java     ObjC + Swift host
                                   \       /
                              application hosts
```

- **`meui`** — no renderer or windowing imports. Owns neutral types, the
  `platform.App`/`Window` seam, widgets, QML, theme, resources.
- **`meui-render`** — today's `mobilegles` OpenGL/GLES drawing only. No SDL
  window, no input, no Java.
- **`meui-sdl`** — today's SDL window/event/input parts plus `meui-gl/window`
  and the desktop platform adapter. Depends on `meui` and `meui-render`.
- **`meui-android`** — Go JNI implementations + `MeuiActivity`,
  `MeuiFileProvider`, `MeuiLocationService`; no renderer code. Could still be
  linked into an APK with `meui-sdl` + `meui-render`.
- **`meui-ios`** — Objective-C bridge and iOS host; no renderer code.
- **`meui-mobile`** — shell only; depends only on `meui`.
- **`meui-cli`** — `cmd/meui` project manager and templates; depends on the
  released module versions, not on implementation packages.
- **Hosts/examples** — separate modules or directories outside the public
  library modules.

## Why the core must stop importing `mobilegles`

`KeyCode = mobilegles.Keycode`, `Modifiers = mobilegles.KeyMod`, the cursor
helpers, clipboard calls and the built-in renderer `Device` all live in core.
That makes the renderer part of the core API and forces the module cycle.

The fix is type inversion:

1. Move neutral input enums and event types into `meui/platform` (or a small
   `meui-types` module if both sides need them without a cycle).
2. Move the `graphics.Device` interface into `graphics`; renderer implements it.
3. Keep `graphics.NewRendererDevice`/`WrapRendererCanvas` as a separate adapter
   in the renderer, not in core.
4. Move clipboard/cursor backend hooks behind `platform` callbacks installed by
   the adapter, as file dialogs/open-URL already are.
5. Move examples, harnesses and render-parity probes out of the core module so
   `meui` does not require a backend at all.

## Suggested migration order

1. **Extract the CLI** into `meui-cli`. Lowest risk; it already only consumes
   templates and module versions.
2. **Move Android Java + Go JNI files** into `meui-android`, with temporary
   aliases in `meui-gl` for compatibility. This immediately makes the Java home
   obvious and keeps the renderer out of the platform bridge.
3. **Split `mobilegles`**: renderer package first, SDL window/event/input package
   second. Rename to `meui-render` and `meui-sdl` (or keep `meui-gl` as the SDL
   module name if preserving an existing import path matters more).
4. **Invert core types**: remove every `mobilegles` import from `meui`; add
   adapter types in the renderer/SDL modules.
5. **Move examples/harnesses** to a separate module and drop `meui`'s requires
   on the backend modules.
6. **Rename the Java package** from `dev.flipmode.meui.platform` to a
   `dev.meui.*` namespace while moving it into `meui-android`.
7. **iOS** follows the same platform-module pattern after the renderer has an
   iOS context path.

Steps 1–2 can ship without changing the widget API. Step 4 is a real API break
and should be a minor/major release with a migration guide.

## Repo-count decision

Two viable shapes:

- **Pragmatic (recommended first):** three public modules — `meui`,
  `meui-mobile`, `meui-render`/`meui-sdl` — plus `meui-android` and `meui-ios`
  platform modules. Keep hosts private. This captures the important boundary
  (core vs renderer vs platform) without six repositories of release overhead.
- **Maximal:** one repository per module above. Better ownership and smaller
  downloads, but more versioning/CI to maintain.

The non-negotiable split is **core must not import the renderer**, and
**Android/iOS platform code must not live inside the renderer module**. The rest
can be staged.

## Naming

- `mobilegles` is a renderer; `meui-render` communicates that.
- `meui-gl` is currently an SDL platform adapter; `meui-sdl` communicates that.
- `meui-android` should own the Java package and foreground service/file
  provider, not the GL adapter.
- `meui-ios` should own the Xcode host and Objective-C bridge, not a second
  copy of the renderer.

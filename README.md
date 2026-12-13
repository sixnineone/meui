# MeUI

**QML declares the surface. Go decides what it does.**  
**GPU-rendered, built for speed.**

[![Go 1.25](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![CI](https://github.com/sixnineone/meui/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/sixnineone/meui/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/sixnineone/meui.svg)](https://pkg.go.dev/github.com/sixnineone/meui)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/tag/sixnineone/meui?label=release)](https://github.com/sixnineone/meui/tags)
[![Desktop: cgo-free](https://img.shields.io/badge/desktop-cgo--free-2ea44f)](#quick-start)

<img src="docs/screens/dashboard.png" alt="A weather dashboard built with MeUI" width="100%">

MeUI is a Go widget toolkit for **web-looking pages** and **desktop consoles**. A window can
be built directly in Go, declared in Go structs with the `flow` wrappers, or written in QML —
a *builder*, not a language: no expressions, no bindings, no JavaScript. However the layout
is declared, every behaviour — a click, a selection, a scroll, a validation — is attached
from Go, so the logic is typed, testable and debuggable.

Rendering is GPU-first: geometry is batched and submitted through OpenGL
([meui-render-gl](https://github.com/sixnineone/meui-render-gl)) or through SDL3 GPU
([meui-render-sdlgpu](https://github.com/sixnineone/meui-render-sdlgpu)) for Vulkan, Metal and
Direct3D 12. Data views are virtualised, and a window with nothing to redraw is not redrawn. The software device exists for headless,
deterministic screenshots and pixel tests — not as the production path.

## Why MeUI

- **Fast by construction.** Batched GL and SDL3 GPU draws, dirty-driven repaints and virtualised
  lists: the 240-message inbox keeps about a dozen widgets alive.
- **QML that can't lie.** The QML is data, not code. Ids are resolved when the scene is
  built, so a typo is an error at startup, not a handler that silently never runs. There
  is no second place for state to hide: behaviour lives in Go, next to the rest of the app.
- **Web pages *and* consoles.** Sticky headers, breakpoints, virtual lists and frosted
  glass on one side; menubars, typed tables, trees, inspectors and a navigation rail on the
  other. One widget set, two idioms.
- **One drawing seam.** Soft, GL and SDL3 GPU devices draw the same primitives. The
  render-parity harness renders a scene through the software and GL devices and diffs the
  frames, so the backends cannot drift apart unnoticed.
- **Deterministic screenshots.** Every example runs headless with `-shot out.png`; the
  behaviour harness asserts layout, hit-testing and painting without a display, and the
  visual harness asserts real pixels in a real window.
- **A toolkit you can theme.** 19 presets (web, macOS, Windows 11, Adwaita, Breeze,
  metro, iOS, Android, harness) plus 52 importable IntelliJ-style theme files, with
  per-widget overrides.
- **No cgo in the desktop build.** Control reaches SDL3 and OpenGL through purego, so the
  dev loop is plain `CGO_ENABLED=0 go run`.

## Built for speed

- **One batched GPU path.** Shapes, text and images are batched by primitive class in
  [`meui-render-gl`](https://github.com/sixnineone/meui-render-gl) or
  [`meui-render-sdlgpu`](https://github.com/sixnineone/meui-render-sdlgpu); a frame is a
  handful of draw calls, not one per widget.
- **Virtualised data.** `VirtualList` instantiates only the rows on screen — the mail
  example renders 240 messages with about twelve live widgets.
- **Dirty-driven.** Widgets request layout and repaint when they change; an unchanged
  window is not repainted on a timer.
- **No cgo in the desktop hot path.** SDL3 and OpenGL are reached through purego, so there
  is no cgo boundary to cross per call.
- **The software device is the test path.** It renders the same scene headlessly and
  deterministically for screenshots and pixel tests; apps ship the GPU path.

## Renderer parity with Flutter

MeUI targets **design parity with Flutter Impeller** for 2D UI rendering, and
feature parity with the older Flutter rendering engine (Skia) for the primitive
set a toolkit actually needs. Measured performance parity on a matched desktop
scene now exists (2026-12-13, Flutter 3.50.3 Impeller vs MeUI GL, same
1280×900 scene — virtualised 200-row list, 9 cards, gradient + moving box —
same machine): **Flutter p50 16.7ms / p95 17.8ms at ~50fps vsynced; MeUI
p50 5.4ms / p95 10.4ms at ~170fps uncapped** after routing glyphs into the
unified SDF batch (102 → 1 draw/frame; paint p50 22.2ms → 1.5ms). Flutter
Linux presents on vsync regardless, so the freed headroom shows as lower
frame time rather than a higher cap. Numbers, method and raw logs:
[`examples/perfbench/RESULTS.txt`](https://github.com/sixnineone/meui-examples/tree/main/examples/perfbench).

| Capability | Flutter Impeller | Legacy Flutter (Skia) | MeUI today |
|---|---|---|---|
| Shader strategy | precompiled backend variants | Skia pipeline/SkSL, historically runtime compilation | WGSL generated at build; GLSL/pipelines set up once, not per frame |
| Geometry | batched, tessellated | batched through Skia | batched per primitive class (rect, tri, text, SDF/image) |
| Text | glyph atlas | glyph atlas | glyph atlas + generated text shader |
| Shapes | tessellation/SDF paths | Skia paths | analytic AA, SDF rect/shape/image |
| Backends | Metal/Vulkan, GLES fallback | GL/Metal/Vulkan through Skia | GL 2.1+/GLES 2.0 and SDL3 GPU Vulkan/Metal/D3D12 |
| Frame model | retained scene | retained scene | dirty-driven repaint, retained widget tree |
| Status | production | legacy | implemented; measured on matched scene (see below) |

What is already parity-oriented in the implementation:

- embedded generated shader artifacts; shader/pipeline setup happens once, not per frame;
- one batched draw path per primitive class instead of one draw call per widget;
- virtualised lists and dirty-driven repaint;
- the same `graphics.Device` seam for GL, SDL3 GPU and the software test device.

Known gaps against Impeller: no tessellation pipeline, and glyph/shape work
remains CPU-shaped per frame (freetype shaping is now the top non-GL cost).
The matched-scene harness lives in
[`meui-examples/examples/perfbench`](https://github.com/sixnineone/meui-examples/tree/main/examples/perfbench)
(QML + Flutter twins, `-seconds/-uncapped/-cpuprofile`) alongside
[`meui-examples/cmd/tools/bench`](https://github.com/sixnineone/meui-examples/tree/main/cmd/tools/bench);
the benchmark plan and milestone live in
[`docs/performance.md`](docs/performance.md) and [`docs/roadmap.md`](docs/roadmap.md).

## Quick start

Requires Go 1.25.

```sh
git clone https://github.com/sixnineone/meui
cd meui
CGO_ENABLED=0 go run github.com/sixnineone/meui-examples/examples/launcher
```

The launcher lists every example; each one also runs on its own and every one can render a
frame without a display:

```sh
CGO_ENABLED=0 go run github.com/sixnineone/meui-examples/examples/docs                 # a real window, real input
CGO_ENABLED=0 go run github.com/sixnineone/meui-examples/examples/docs -shot docs.png  # the same scene, headless
```

## Install

```sh
go get github.com/sixnineone/meui@latest
go get github.com/sixnineone/meui-gl@latest   # SDL3 window/input + OpenGL
# or, for Vulkan/Metal/D3D12:
go get github.com/sixnineone/meui-render-sdlgpu@latest
```

API documentation follows the module: [pkg.go.dev/github.com/sixnineone/meui](https://pkg.go.dev/github.com/sixnineone/meui).
The smallest complete applications are [`examples/direct`](https://github.com/sixnineone/meui-examples/tree/main/examples/direct) (no QML) and
[`examples/flow`](https://github.com/sixnineone/meui-examples/tree/main/examples/flow) (declarative Go); [`examples/landing`](https://github.com/sixnineone/meui-examples/tree/main/examples/landing) is
the QML one.

## Requirements

Go **1.25** is the only build-time requirement — the desktop build is cgo-free, so there
is no compiler or `-dev` package to install.

**To open a window** (anything without `-shot`) the machine needs Linux with:

- **SDL3** runtime (`libSDL3.so.0`) — windows, input, clipboard, dialogs and the tray
- **OpenGL 2.1+** (Mesa or the vendor driver) — the `meui-render-gl` backend
  (GL 3.3+ uses generated shaders; older contexts use the legacy fallback)
- an **X11 display**; on Wayland the toolkit requests X11, and `SDL_VIDEODRIVER=wayland`
  asks for the native backend instead

```sh
# openSUSE Tumbleweed
sudo zypper install libSDL3-0

# Debian / Ubuntu 25.04+
sudo apt install libsdl3-0

# Fedora 41+
sudo dnf install SDL3

# Arch
sudo pacman -S sdl3
```

Releases that do not package SDL3 yet (for example Ubuntu 24.04) need SDL3 3.x built from
source and installed. Verify the runtime with:

```sh
ldconfig -p | grep libSDL3
```

**For SDL3 GPU** (Vulkan, Metal or Direct3D 12) no OpenGL driver is required, but
the SDL3 build must include the corresponding backend. The Canvas renderer lives in
`meui-render-sdlgpu`.

**Headless** rendering (`-shot`, `qmlshot`, the test suites) needs none of that: no SDL3,
no display, no GPU — it draws with the software device.

**Optional, for development:** `python3` + `numpy` + `Pillow` for the render-parity
reference script, and `xvfb` to run the GL tests without a desktop session. A C toolchain
is only needed for the Android host, which lives in a separate repository.

## Three ways to build a window

The same window can be built three ways. Behaviour is Go in every case; only the place the
layout lives changes. Imports are omitted below.

**Direct Go.** Construct widgets and set their properties:

```go
win := meui.NewWindow()

content := meui.NewPanel()
content.SetLayout(layout.NewVStack())
win.AddChild(content)

title := widgets.NewLabel()
title.SetText("Hello, MeUI")
title.SetFontSize(28)
content.AddChild(title)

content.AddChild(widgets.NewButton().SetText("Press me"))
```

**Declarative Go — `flow`.** Keep the layout declarative without a `.qml` file: describe the
tree as Go structs and call `Build`. The compiler checks it, the fields mirror QML, and the
result is the same widget tree the parser produces.

> `flow` ships wrappers for `Window`, `Panel`, `VStack`, `HStack`, `Label`, `Button` and
> `CheckBox`. A widget without a wrapper plugs in by implementing `flow.WidgetWrapper`.

```go
app := &flow.Window{
	W:     flow.W{Width: 720, Height: 480},
	Title: "Hello",
	Children: []flow.WidgetWrapper{
		&flow.VStack{
			W:       flow.W{ID: "body", FillWidth: true, FillHeight: true},
			Spacing: 12,
			Children: []flow.WidgetWrapper{
				&flow.Label{
					Text:      "Hello, MeUI",
					OnCreated: func(l *widgets.Label) { l.SetFontSize(28) },
				},
				&flow.Button{
					Text:    "Press me",
					OnClick: func() { fmt.Println("pressed") },
				},
			},
		},
	},
}

root, ids := flow.Build(app) // ids.Get("body") returns the built VStack
```

**QML.** Layout in a file, behaviour wired by id from Go — the model the examples use:

```go
scene, _ := view.Load("hello.qml", "web-light", 720, 480)
scene.OnClick("card", func() { scene.SetText("title", "Pressed.") })
```

All three produce a `meui.Widget` tree, so the headless renderer does not care which one
built it: `view.Shot(root, 720, 480, "out.png")`.

| | layout lives in | checked at | best for |
|---|---|---|---|
| Direct Go | Go calls | compile time | tools, tests, dynamic trees |
| `flow` | Go structs | compile time | declarative Go apps without QML |
| QML | `.qml` file | parse time (`qmlverify`) | designer-readable pages, imported scenes |

## A scene, a page of Go

Save this as `hello.qml`. Note what is *not* there: no `onClicked`, no bindings, no
JavaScript. It is a description of a surface.

```qml
Window {
  width: 720
  height: 480
  color: "#F7F5F0"

  Rectangle {
    anchors.fill: parent
    color: "#F7F5F0"

    Text {
      id: title
      x: 40
      y: 44
      width: 480
      height: 48
      text: "Hello, MeUI"
      font.pixelSize: 28
      font.weight: 700
      color: "#0F1115"
    }

    Rectangle {
      id: card
      x: 40
      y: 112
      width: 300
      height: 120
      radius: 12
      color: "#FFFFFF"
      border.width: 1
      border.color: "#E5E0D6"
      shadow: "card"
      clickable: true

      Text {
        x: 20
        y: 20
        width: 260
        height: 24
        text: "A card is a Rectangle"
        font.pixelSize: 12
        font.weight: 600
        color: "#0F1115"
      }
    }

    Button {
      id: cta
      x: 40
      y: 260
      width: 160
      height: 44
      text: "Say hello"
    }
  }
}
```

The behaviour is the Go file:

```go
package main

import (
	"log"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/view"
	"github.com/sixnineone/meui/widgets"
)

func main() {
	scene, err := view.Load("hello.qml", "web-light", 720, 480)
	if err != nil {
		log.Fatal(err)
	}

	// The scene declared the surface; Go decides what it does.
	scene.Get("cta").(*widgets.Button).SetOnClicked(func() {
		scene.SetText("title", "Hello, Go.")
	})
	scene.OnClick("card", func() {
		scene.SetText("title", "The card was clicked.")
	})

	root := scene.Root.(*meui.Window)
	app := meui.NewApp(sdl3.NewApp(), meui.AppOptions{Title: "Hello"})
	if _, err := app.AddWindow(root, meui.WindowOptions{
		Title: "Hello",
		Size:  graphics.NewSize(720, 480),
	}); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`scene.Shot(720, 480, "hello.png")` renders the same tree without opening a window.

## Bundled resources

An application keeps its scenes and assets in `resources/` next to its main package and
embeds them with one directive:

```go
//go:embed all:resources
var appFS embed.FS

bundle := resources.Default()
bundle.Mount("res", appFS, "resources")
scene, _ := view.LoadBundle(bundle, "res://docs.qml", "web-light", 1280, 900)
```

Everything under `resources/` is picked up on every build — adding an asset needs no code
change. Scenes refer to files as `res://assets/cover.png`; the toolkit's own defaults live at
`meui://` (the bundled themes ship in the binary). `resources.MountExternal("res", dir)` adds
a directory at runtime: embedded-first by default, external-first after
`SetOrder(..., ExternalFirst)`. External mounts go through `os.Root`, so a symlink cannot
escape, and `-tags no_embed` builds without the toolkit defaults.

[`examples/docs`](https://github.com/sixnineone/meui-examples/tree/main/examples/docs) is the reference implementation — its scene and cover image
live in `examples/docs/resources/`, and the example's `-qml` flag still loads a disk file for
design iteration. Fonts are the next piece: the default face is still resolved from disk or
the system until the renderer exposes a bytes loader.

## Project manager

The project lifecycle tool now lives in its own repository, [meui-cli](https://github.com/sixnineone/meui-cli): scaffold, run, build, bundle and package
an Android APK without Gradle.

```sh
go install github.com/sixnineone/meui-cli@latest

meui new myapp                    # desktop template
meui new phone --ui mobile        # MobileShell + Android SDL_main template
cd phone
meui run
meui build
meui bundle                       # dist/phone-0.1.0-assets.zip
meui apk                          # dist/phone.apk
meui doctor                       # Go, assets and Android toolchain
```

A project is a `meui.json` (name, title, module, version, UI and Android
identity), a `go.mod`, a `main.go`, and a `resources/` directory embedded with
`//go:embed all:resources` and loaded as `res://app.qml`. The mobile template
also ships an `android.go` with the `SDL_main` entry point. `meui apk` compiles
SDL's Java and `meui-gl`'s activity, runs `d8`, builds the Go host with
`-buildmode=c-shared`, and packages/signs with `aapt`/`zipalign`/`apksigner`.

See [`meui-cli/README.md`](https://github.com/sixnineone/meui-cli) for flags, the Android
environment (`ANDROID_SDK`, `ANDROID_NDK`, `SDL3_SRC`) and the generated layout.

## Window icons

Every MeUI window gets an icon, so no application falls back to the desktop's generic
"X": the toolkit's mark is installed by default. Override it per window:

```go
icon, _ := graphics.NewImageFromFilePathOrURL("assets/app-icon.png", 1)
app.AddWindow(root, meui.WindowOptions{Title: "MyApp", Icon: icon})
```

`NoIcon: true` suppresses it. The icon is set on the OS window (`_NET_WM_ICON` on X11) and
scaled into 128 px, which is the largest size SDL's X11 backend publishes reliably. Under a
Wayland compositor the taskbar or dock may still prefer the application's `.desktop` file:
matching `StartupWMClass` (SDL derives `WM_CLASS` from the binary name) and `Icon=` there is
the complementary step.

## Features

**Layout and surfaces**
- `VStack`, `HStack`, `Grid`, `Flex`, anchors and size policies
- Rounded corners, borders, offset and soft shadows, gradients, clipping
- Opacity, z-order, backdrop blur ("frosted glass"), sticky headers
- Responsive breakpoints and per-breakpoint layout overrides

**Scrolling and data**
- `ScrollView` / `ScrollPane` with wheel, drag and scroll bars
- `VirtualList` — thousands of rows, only the visible widgets exist
- Typed `DataTable` (columns, sorting, selection, column resize), `Tree`, `ListView`
- Sticky sections inside long pages

**Input**
- Click, hover, press, drag, wheel and keyboard focus, wired by id
- `MouseArea`, context menus, tooltips, dialogs, bottom sheets, action sheets

**Forms**
- `TextField`, `ComboBox`, `CheckBox`, `RadioButton`, `Switch`, `Slider`, `SpinBox`
- `ProgressBar`, `DatePicker`, `Calendar`, `ColorPicker`, validation states and error rings

**Chrome**
- `MenuBar`, `StatusBar`, `NavigationRail`, tabs (`TabPanel`), `SplitView`, `DockPanel`
- Desktop-style window chrome with minimize/maximize/close

**Text and graphics**
- Wrapped and elided labels, `MarkdownView`, `MarkdownEditor`, `CodeEditor`
- Images (cover/contain, rounded, clipped), SVG icons, paths and strokes

**Rendering and testing**
- Software device for headless, deterministic rendering
- Batched OpenGL renderer (`meui-render-gl`) with the same primitive set
- SDL3 GPU Canvas renderer for Vulkan, Metal and Direct3D 12
- Reusable `mobile` shell: platform header, bottom bar or rail, FAB, snackbar, safe area,
  keyboard/IME avoidance, pages, overlays and the hardware back gesture
- Headless behaviour suite, windowed visual suite, render-parity harness, `imgdiff`

## Gallery

<table>
  <tr>
    <td width="50%"><img src="docs/screens/landing.png" alt="Landing page"><br><sub><b>landing</b> — display type, offset card shadows, pill CTAs</sub></td>
    <td width="50%"><img src="docs/screens/dashboard.png" alt="Dashboard"><br><sub><b>dashboard</b> — gradients, translucent cards, a box chart</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screens/docs.png" alt="Docs"><br><sub><b>docs</b> — fixed top bar and sidebar, a 1,880px article, a sticky header</sub></td>
    <td width="50%"><img src="docs/screens/docs-scrolled.png" alt="Docs, scrolled"><br><sub><b>docs</b> — the sticky header after scrolling</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screens/mail.png" alt="Mail"><br><sub><b>mail</b> — a virtual list of 240 messages, frosted header</sub></td>
    <td width="50%"><img src="docs/screens/checkout.png" alt="Checkout"><br><sub><b>checkout</b> — a three-step flow with inline validation</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screens/settings.png" alt="Settings"><br><sub><b>settings</b> — web-styled fields, switches, a toast</sub></td>
    <td width="50%"><img src="docs/screens/launcher.png" alt="Examples launcher"><br><sub><b>launcher</b> — every example in one window</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screens/ops.png" alt="Ops console"><br><sub><b>ops</b> — menubar, tree, typed table, inspector, status bar</sub></td>
    <td width="50%"><img src="docs/screens/admin.png" alt="Admin console"><br><sub><b>admin</b> — dark rail, filters, invite dialog</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screens/direct.png" alt="Direct Go example"><br><sub><b>direct</b> — the same page built with widgets and setters</sub></td>
    <td width="50%"><img src="docs/screens/flow.png" alt="Flow example"><br><sub><b>flow</b> — the same page declared as Go structs</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screens/phone-android.png" alt="Phone, Android" width="280"><br><sub><b>phone · Android</b> — Material shell, FAB, chips and cards</sub></td>
    <td width="50%" align="center"><img src="docs/screens/phone-ios.png" alt="Phone, iOS" width="280"><br><sub><b>phone · iOS</b> — large title, tab bar, grouped lists</sub></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><img src="docs/screens/device.png" alt="Phone-shaped device demo" width="320"><br><sub><b>device</b> — the phone-shaped demo: adaptive pages, sheets, a search view</sub></td>
  </tr>
</table>

## Mobile kitchen sink: one scene, two idioms

[`examples/phone`](https://github.com/sixnineone/meui-examples/tree/main/examples/phone) is one QML scene that renders as an Android Material app or an iOS app. The
theme preset styles the controls (`android-light` / `ios-light`, or `-dark`); the reusable
`mobile` shell switches the header and navigation, owns every frame and applies the safe
area, while the app supplies the page content and the platform-only blocks.

- **Android** — top app bar, floating action button, filter chips, Material cards and rows.
- **iOS** — large title, grouped inset lists with chevrons, a segmented control, an action
  sheet and a search view.
- **Both** — four pages (Home, Explore, Profile, Kit), `ListItem` rows, switches, slider,
  progress, text field, bottom sheet, alert, search overlay and snackbar; a navigation rail
  replaces the bottom bar on tablets.
- **Kit** — the kitchen-sink page: filled/outlined/text actions, checkboxes, radio group,
  switch, text field, combo box, slider, progress, swipe row, pull-to-refresh, banner and the
  theme token swatches.

### The shell is a framework widget

The app no longer positions any of this. `mobile.Shell` is a reusable widget: it draws the
platform header, the bar or rail, the FAB and the snackbar, applies the safe area, switches
pages, and exposes the overlays. A scene supplies only pages and their content:

```qml
Window {
  MobileShell {
    id: shell
    title: "Portfolio"
    style: "auto"             // android | ios | auto

    MobilePage { title: "Portfolio"; label: "Home"; icon: "grid"
      ScrollView { /* the page content */ }
    }
    MobilePage { title: "Explore"; label: "Explore"; icon: "search"
      ScrollView { /* ... */ }
    }
  }
}
```

Go wires the shell once; `OnLayout` is where an app frames its inner cards for the page
viewport the shell reports:

```go
shell := scene.Get("shell").(*mobile.Shell)
shell.SetStyle(style)                       // mobile.Android / mobile.IOS
shell.SetActions([]mobile.Action{{ID: "search", Icon: "search"}})
shell.OnFAB = func() { shell.ShowSheet("Quick actions", "…") }
shell.OnLayout = func(rect graphics.Rect) { layoutContent(scene, rect) }
shell.Bind(wnd, root)                       // resize, safe area, back gesture
```

`ShowSheet`, `ShowActionSheet`, `ShowAlert`, `ShowSearch`, `Toast`, `ShowPage`, `Back` and
`SetFABVisible` cover the rest. `mobile.Preset(style, dark)` names the theme preset to load
before parsing.

The shell reserves the IME height by default: the bar is lifted above the keyboard, the page
viewport ends above it, and `RevealFocused` scrolls the focused field into view. Call
`SetKeyboardAvoidance(false)` when a page deliberately paints behind the keyboard.

```sh
go run github.com/sixnineone/meui-examples/examples/phone                    # auto: Android on desktop, iOS on an iOS host
go run github.com/sixnineone/meui-examples/examples/phone -ui android        # force the Material idiom
go run github.com/sixnineone/meui-examples/examples/phone -ui ios            # force the iOS idiom
go run github.com/sixnineone/meui-examples/examples/phone -ui ios -dark      # iOS dark
go run github.com/sixnineone/meui-examples/examples/phone -w 800 -h 900      # rail + wide cards
go run github.com/sixnineone/meui-examples/examples/phone -page 3            # the Kit page
go run github.com/sixnineone/meui-examples/examples/phone -shot phone.png -ui ios
go run github.com/sixnineone/meui-examples/examples/phone -shot sheet.png -overlay sheet
go run github.com/sixnineone/meui-examples/examples/phone -shot cutout.png -inset-top 24 -inset-left 16 -inset-right 16
```

`-ui` defaults to `auto`: Android on a desktop, iOS when the host reports iOS. `view.ContentRect`
turns the window and its insets into the page rectangle; breakpoints and every card frame come
from that content width, never the raw window. `-page 0|1|2` and
`-overlay sheet|actions|alert|search` make each state shootable; `-scroll <px>` selects a
position down a page.

<table>
  <tr>
    <td width="50%" align="center"><img src="docs/screens/phone-android-explore.png" alt="Explore, Android" width="280"><br><sub><b>Explore · Android</b> — filter chips, a Material search field, watchlist rows</sub></td>
    <td width="50%" align="center"><img src="docs/screens/phone-ios-explore.png" alt="Explore, iOS" width="280"><br><sub><b>Explore · iOS</b> — segmented control and a grouped watchlist</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screens/phone-tablet-android.png" alt="Phone, Android tablet"><br><sub><b>Tablet · Android</b> — the navigation rail replaces the bottom bar</sub></td>
    <td width="50%"><img src="docs/screens/phone-tablet-ios.png" alt="Phone, iOS tablet"><br><sub><b>Tablet · iOS</b> — the same scene, wider cards and the rail</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screens/phone-android-dark.png" alt="Android dark" width="280"><br><sub><b>Android · dark</b></sub></td>
    <td width="50%" align="center"><img src="docs/screens/phone-ios-dark.png" alt="iOS dark" width="280"><br><sub><b>iOS · dark</b></sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screens/phone-android-sheet.png" alt="Android bottom sheet" width="280"><br><sub><b>Android · bottom sheet</b> — the FAB opens a Material modal sheet</sub></td>
    <td width="50%" align="center"><img src="docs/screens/phone-ios-actions.png" alt="iOS action sheet" width="280"><br><sub><b>iOS · action sheet</b> — the overflow opens an HIG action sheet</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screens/phone-ios-alert.png" alt="iOS adaptive alert" width="280"><br><sub><b>iOS · alert</b> — the adaptive dialog becomes a bottom sheet on a phone</sub></td>
    <td width="50%" align="center"><img src="docs/screens/phone-ios-search.png" alt="iOS search view" width="280"><br><sub><b>iOS · search</b> — a full-screen search view with results</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screens/phone-android-kit.png" alt="Kit, Android" width="280"><br><sub><b>Kit · Android</b> — filled, outlined and text actions; selection controls</sub></td>
    <td width="50%" align="center"><img src="docs/screens/phone-ios-kit.png" alt="Kit, iOS" width="280"><br><sub><b>Kit · iOS</b> — the same controls under the iOS preset</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screens/phone-android-kit-lower.png" alt="Kit lower, Android" width="280"><br><sub><b>Kit · gestures</b> — swipe row, pull-to-refresh, banner, token swatches</sub></td>
    <td width="50%" align="center"><img src="docs/screens/phone-ios-kit-lower.png" alt="Kit lower, iOS" width="280"><br><sub><b>Kit · gestures</b> — the same page after a scroll</sub></td>
  </tr>
</table>

## Kitchen sink

The QML enterprise look demo is the stress test for the layout and paint paths: 18 tabs of
widgets, all wired from Go. A few of them:

<table>
  <tr>
    <td width="50%"><img src="docs/screens/enterprise-basic.png" alt="Basic Components tab"><br><sub><b>Basic Components</b> — the first tab: labels, buttons, check boxes, combos, fields, scroll panes and typography</sub></td>
    <td width="50%"><img src="docs/screens/enterprise-calendar.png" alt="Calendar and Color tab"><br><sub><b>Calendar &amp; Color</b> — date and time pickers, colour fields, a calendar and a colour picker</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screens/enterprise-datatable.png" alt="Data Table tab"><br><sub><b>Data Table</b> — a typed table with virtual scrolling, selection and sorting</sub></td>
    <td width="50%"><img src="docs/screens/enterprise-code.png" alt="Code Editor tab"><br><sub><b>Code Editor</b> — syntax highlighting, line numbers and fast viewport rendering on this repository's own source</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screens/enterprise-mdi.png" alt="MDI Windows tab"><br><sub><b>MDI Windows</b> — draggable, closable child windows inside the page</sub></td>
    <td width="50%"><img src="docs/screens/enterprise-markdown.png" alt="Markdown tab"><br><sub><b>Markdown</b> — a source editor and a live preview, split</sub></td>
  </tr>
</table>

`CGO_ENABLED=0 go run github.com/sixnineone/meui-examples/examples/enterprise` opens it; `MEUI_TAB=<n>` starts on a tab and
`MEUI_CAPTURE_SHOT=<path>` captures the live window.

## Themes

A preset restyles structure and ink together, not just the palette. The same dashboard with
`-preset web-dark`:

<img src="docs/screens/dashboard-dark.png" alt="The dashboard on the web-dark preset" width="100%">

19 presets ship — `web-light`/`web-dark` for pages, `meui-light`/`windows11-dark` for
consoles, plus macOS, Windows 11, Adwaita, Breeze, metro, iOS, Android and the harness
pair. [`cmd/tools/presetgallery`](https://github.com/sixnineone/meui-examples/tree/main/cmd/tools/presetgallery) renders the whole set on one sheet.

## Examples

Examples and developer tools live in
[`meui-examples`](https://github.com/sixnineone/meui-examples); the commands below
use its module paths.


| example | shows |
|---|---|
| [`landing`](https://github.com/sixnineone/meui-examples/tree/main/examples/landing) | display type, offset card shadows, pill CTAs |
| [`dashboard`](https://github.com/sixnineone/meui-examples/tree/main/examples/dashboard) | full-bleed gradients, translucent cards, a chart of boxes |
| [`docs`](https://github.com/sixnineone/meui-examples/tree/main/examples/docs) | fixed chrome, a scrolling article, a sticky header, a breakpoint |
| [`settings`](https://github.com/sixnineone/meui-examples/tree/main/examples/settings) | web-styled fields, combo, switches, radios, a toast |
| [`mail`](https://github.com/sixnineone/meui-examples/tree/main/examples/mail) | a virtual list of 240 messages, selection, a frosted header |
| [`checkout`](https://github.com/sixnineone/meui-examples/tree/main/examples/checkout) | a three-step flow with inline validation and error rings |
| [`ops`](https://github.com/sixnineone/meui-examples/tree/main/examples/ops) | a desktop console: menubar, tree, typed table, inspector, status bar |
| [`admin`](https://github.com/sixnineone/meui-examples/tree/main/examples/admin) | a dark console: navigation rail, filters, invite dialog |
| [`direct`](https://github.com/sixnineone/meui-examples/tree/main/examples/direct) | the same page built with widgets and setters — no QML |
| [`flow`](https://github.com/sixnineone/meui-examples/tree/main/examples/flow) | the same page declared as Go structs, built by `flow` |
| [`device`](https://github.com/sixnineone/meui-examples/tree/main/examples/device), [`mobile`](https://github.com/sixnineone/meui-examples/tree/main/examples/mobile) | phone-shaped pages at device sizes |
| [`phone`](https://github.com/sixnineone/meui-examples/tree/main/examples/phone) | the mobile kitchen sink: Android and iOS shells, four pages, controls, gestures, sheets, search, safe area, rail |
| [`enterprise`](https://github.com/sixnineone/meui-examples/tree/main/examples/enterprise) | the imported QML kitchen sink |
| [`parity`](https://github.com/sixnineone/meui-examples/tree/main/examples/parity) | the scene the soft and GL devices are diffed on |

Every example takes `-shot`, `-preset`, `-w`, `-h` and `-qml`; [`examples/README.md`](https://github.com/sixnineone/meui-examples/tree/main/examples/README.md)
documents them all.

## How it fits together

| module | what it is |
|---|---|
| `meui` (this repo) | toolkit: widgets, layouts, QML parser/builder, `view` behaviour layer, theming, neutral graphics, software device |
| [`meui-gl`](https://github.com/sixnineone/meui-gl) | SDL3 window/input/platform adapter; hosts a window, runs the frame loop and wires the GL renderer |
| [`meui-sdl`](https://github.com/sixnineone/meui-sdl) | SDL3 window, input, IME, clipboard and lifecycle; no drawing |
| [`meui-render`](https://github.com/sixnineone/meui-render) | renderer-neutral `graphics.Device` adapter and factory |
| [`meui-render-gl`](https://github.com/sixnineone/meui-render-gl) | OpenGL/GLES canvas, text, SDF and shader backend |
| [`meui-render-sdlgpu`](https://github.com/sixnineone/meui-render-sdlgpu) | SDL3 GPU Canvas backend for Vulkan, Metal and D3D12 |
| [`meui-shaders`](https://github.com/sixnineone/meui-shaders) | canonical WGSL and generated GLSL/MSL/HLSL/SPIR-V/DXIL |

The soft device lives in `meui/graphics`; `meui-render-gl` and
`meui-render-sdlgpu` implement the GPU side of the same seam. `Graphics`
primitives, `platform` interfaces and `theme` presets are the contracts between
the modules. `mobilegles` remains a frozen compatibility module.

<img src="docs/diagrams/stack.png" alt="MeUI high-level stack: application, core, renderer adapters, platform and GPU" width="100%">

*High-level stack. See the [architecture guide](docs/architecture.md) for the
runtime-path diagram, contracts and backend selection.*

## Testing

```sh
CGO_ENABLED=0 go test ./...                                  # headless: behaviour, parsing, layout, theming
CGO_ENABLED=0 go test -tags visual ./harness/behaviour/...   # real window, real pixels
make parity-web                                               # soft vs GL on the parity scene
```

CI runs `go build`, `go vet`, `gofmt`, the cgo guard and the headless suites on every push
(see `.github/workflows/ci.yml`). `cmd/tools` holds the instruments: `qmlshot` (headless render), `glshot` (GL render),
`imgdiff` (frame diff), `presetgallery` (every preset in one sheet), `qmlfmt`/`qmlverify`
(scene hygiene), `themetool`, `fontprobe` and the determinism checks.

## Documentation

- [`examples/README.md`](https://github.com/sixnineone/meui-examples/tree/main/examples/README.md) — running, flags, what each example demonstrates
- [`docs/architecture.md`](docs/architecture.md) — high-level stack and runtime-path diagrams
- [`docs/parity-tasks.md`](docs/parity-tasks.md) and the
[Linux/CI parity status](docs/parity-status.md) — Flutter parity task board
- [`docs/text-shaping.md`](docs/text-shaping.md) — shaping foundation and glyph-path plan
- [`docs/accessibility.md`](docs/accessibility.md) — semantics model and bridge plan
- [`docs/roadmap.md`](docs/roadmap.md) — done, in progress and next milestones
- [`docs/performance.md`](docs/performance.md) — renderer parity with Flutter Impeller and the legacy Flutter engine
- [`docs/rendering-platforms.md`](docs/rendering-platforms.md) — GL vs SDL3 GPU architecture and host status
- [`WEB.md`](WEB.md) — the design record: vocabulary, measured references, renderer notes
- [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) — bundled fonts, themes and dependency licences
- [`SECURITY.md`](SECURITY.md) — the scene trust model and private vulnerability reporting
- [`resources/`](resources) — the bundle and namespace implementation (`res://`, `meui://`)

## Status

**v0.5.88** — pre-1.0, so the API can still move. Linux desktop is the primary
development target; Windows and macOS cross-build, and the iOS host builds in CI.
GL and SDL3 GPU (Vulkan/Metal/D3D12) backends share the same widget/Canvas API.
See [`docs/roadmap.md`](docs/roadmap.md) for what is done and what remains. Issues and examples of what you are building are welcome.

## Licence

MIT — see [`LICENSE`](LICENSE). The bundled Inter Display faces are SIL OFL 1.1
([`fonts/OFL.txt`](fonts/OFL.txt)); dependency notices are in
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) and [`LICENSES/`](LICENSES).

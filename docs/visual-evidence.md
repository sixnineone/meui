# Visual evidence

Captures from live SDL3/GL windows, not software `-shot` output. This distinction
matters: the dark-on-light text bug was invisible to the software screenshot
path and only reproduced in the live window.

## Light-theme text

- `docs/screens/launcher-light.png` — examples launcher with card titles,
  descriptions and Open buttons visible.
- `docs/screens/dashboard-light.png` — nimbus weather dashboard with dark ink
  on the light gradient.

Both were captured after `meui-render-gl` v0.3.17 switched grayscale glyph
coverage from `ONE_MINUS_SRC_COLOR` to `ONE_MINUS_SRC_ALPHA` blending.

## Reproduction commands

```bash
cd publish/meui-examples
go run ./examples/launcher
go run ./examples/dashboard
```

On XWayland the window can be captured with:

```bash
id=$(DISPLAY=:0 wmctrl -l | awk '/meui · examples/{print $1; exit}')
DISPLAY=:0 import -window "$id" /tmp/launcher.png
```

## Still to capture

- 2× HiDPI launcher/dashboard/editor.
- SDL GPU and mobile renderer captures.
- Light/dark editor and Markdown surfaces.

## HiDPI status

`SDL_VIDEO_WAYLAND_SCALE_FACTOR=2` and `SDL_VIDEO_X11_SCALE_FACTOR=2` were
tried with a probe window; both reported `Scale() == 1` on this host. There is
no 2× display attached, so the 2× window path remains hardware-unverified.
Theme font scaling is covered by `theme/scale_test.go`.

## Other renderers

`meui-render-sdlgpu` and `meui-mobile` test suites pass, but they were not
live-captured on this machine. The GL live capture is the only end-to-end
pixel evidence for the dark-on-light blend fix.

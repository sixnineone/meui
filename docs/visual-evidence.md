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

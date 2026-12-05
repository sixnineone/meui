# Text crispness check

Reported after the desktop pass: UI text looked less crisp than before.

## Comparison

The render-parity probes were built twice: current `meui` v0.5.58, and a
worktree at `meui` v0.5.41 / `meui-examples` v0.1.49.

- `harness/renderparity/crispprobe` produced **byte-identical** images:
  `044506c1…` in both trees, 0 differing pixels.
- `harness/behaviour` `TestFontSheetQuality` (sizes 6–24, direct and cached
  text) produced **byte-identical** sheets: `189e92e8…`, 0 differing pixels.
- A theme-label probe (default/small/medium/large/title at
  `windows11-dark`) was also byte-identical.

So the glyph rasterizer and text cache did not regress.

## Cause

Two separate perception/typography issues:

1. The admin/ops QML used 8–9px labels for section headings, meta text and
   the activity log. At 1× those are small enough that anti-aliasing reads as
   soft, especially next to 14px table cells.
2. At 125%/150% display scaling the design sizes multiplied to fractional
   sizes (e.g. 14 × 1.25 = 17.5px), which loses hinting sharpness.

## Fix

- The admin/ops demo type scale now floors tiny labels at **11px**, raises
  body/secondary text to 12–13px, and keeps table cells at the theme size.
  Ops title/subtitle spacing and the activity strip were adjusted.
- `theme.ScaleFonts` now rounds scaled sizes and the base font to whole pixels.
  A 1.25× regression test covers `8→10, 10→13, 12→15, 14→18, base 11→14`.
- The visual harness imports SDL constants/events from `meui-sdl`, so
  `CGO_ENABLED=0 go test -tags visual ./harness/behaviour -run TestFontSheetQuality`
  builds without a local replace.

## Enterprise kitchen sink

The enterprise demo had a separate font failure: it looked for
`fonts/InterDisplay-Regular.otf`, but the file is not present in the checkout.
It then inherited `theme.DefaultTheme.BaseFont`, which resolved to **6px**, for
every label. That is why the same screenshot showed 8px chrome next to 14px
table cells.

Fixes in examples v0.1.63:

- resolve the demo font relative to the QML file as well as the module root,
  and fall back to a real resolved face at **10px** rather than a 6px system
  fallback;
- use role sizes 10/10/12/14;
- open at **1280×800**, matching the width the production surfaces use, and
  give the first tab's label column 170px;
- enlarge the demo TextArea.

The harness is evidence of no raster regression; the typography changes are
what restore the perceived sharpness. Both are covered by screenshots at
1024×768, 1280×800 and 1440×900.

## GL text blending (v0.3.17 / meui-gl v0.5.21)

Light scenes (the examples launcher and the weather dashboard) showed dark
labels as near-invisible white ghosts while light-on-dark text looked fine.

The OpenGL text batch used `ONE, ONE_MINUS_SRC_COLOR` blending for grayscale
glyph coverage. Attenuating the destination by the glyph **colour** leaves a
white destination almost untouched when the ink is dark, so dark text vanished.
Grayscale coverage and image textures now blend with
`ONE, ONE_MINUS_SRC_ALPHA`; the per-channel colour blend remains only for
explicit LCD subpixel masks. The headless/software renderer was already
correct, which is why `-shot` captures did not reproduce the bug.

Verified with live SDL3 captures of the launcher and the nimbus dashboard.

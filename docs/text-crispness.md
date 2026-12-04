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

The harness is evidence of no raster regression; the typography changes are
what restore the perceived sharpness. Both are covered by screenshots at
1024×768 and 1440×900.

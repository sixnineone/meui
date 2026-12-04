# Text shaping foundation

Status: foundation landed 2026-12-04.

## What exists

`graphics/textshape` is a renderer-neutral, pure-Go shaping package built on
[`go-text/typesetting`](https://github.com/go-text/typesetting):

- Unicode bidi segmentation with explicit levels and logical order;
- per-run script detection;
- HarfBuzz shaping through the pure-Go typesetting engine;
- glyph IDs, cluster indices, rune counts, advances, bearings and offsets;
- Arabic and Devanagari fixture tests, including the lam-alef ligature and a
  mixed LTR/RTL paragraph.

```go
s, err := textshape.New(fontBytes)
runs, err := s.Shape("hello مرحبا", 16, textshape.LTR)
for _, run := range runs {
    for _, g := range run.Glyphs {
        // g.GlyphID, g.Cluster, g.Advance ...
    }
}
```

The package has no widget or renderer dependency. `graphics.FontImpl.ShapedText`
now bridges toolkit fonts to it: the font loader retains the raw TTF, and the
font caches a shaper at its fitted em size. It returns the same runs for
measurement/selection today; renderers still draw runes until TEXT-3.

## What is deliberately not done yet

- **Font fallback and itemization across faces.** One `Shaper` owns one face.
  Mixed-script strings use that face; missing glyphs are not resolved through a
  fallback chain yet.
- **Line breaking, paragraph layout and ellipsis.** The package shapes a
  paragraph; it does not choose line breaks.
- **Grapheme/cursor mapping.** Clusters are rune indices; a text field still
  needs a grapheme-aware cursor and selection model.
- **Renderer glyph API.** Existing `graphics.Device.DrawText` still takes a
  string and rasterizes runes in the backend. Adding a glyph-ID path is
  TEXT-3.
- **OTF/CFF input.** `New` accepts TTF; the core font loader also accepts TTF
  only today.
- **Emoji/color-font and variable-font policy.**

## Integration plan

1. Keep raw font bytes on `FontImpl`/`FontFace` so `graphics/textshape` can
   build a shaper without reparsing or guessing a path. **Partly done:** the
   loader now retains source bytes and `FontImpl.ShapedText` uses them.
2. Add a `GlyphDevice` optional interface:
   `DrawGlyphs(run, font, paint)` with glyph IDs and positions. The software
   device can fall back to rune drawing; GL/SDL GPU get an atlas keyed by
   `(font, glyphID)`.
3. Move `TextWidth`, text-field selection and line breaking onto shaped runs.
4. Add fallback: a `FontMap` that resolves missing glyphs to a registered
   family chain, then re-run itemization.
5. Add golden fixtures for Arabic, Devanagari, Hebrew, Thai and emoji ZWJ
   sequences, including cursor and selection positions.

Until step 3 lands, the public docs must not claim full complex-script text
support; the shaping engine exists, but the renderer still draws by rune.

## RTL selection

Shaped Arabic selection paints through the shaped caret positions. The
`TestShapedRTFSelectionPaints` widget test renders an Arabic run with an opaque
selection ink and requires the band to appear; `TestShapedArabicWordWrap` covers
line breaking.

Overlong tokens use UAX #14 break opportunities (`textshape.LineBreakOffsets`).
`TestSplitToWidthRespectsUnicodeLineBreaks` requires CJK lines not to start with
closing punctuation.

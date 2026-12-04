# DPI policy

## Contract

MeUI layouts are logical. A display scale is applied by exactly one layer:

- the host either scales its drawing surface and reports content scale 1 to the
  toolkit, or
- it reports the scale to the toolkit, which scales theme fonts once.

Android follows the first rule: `contentScaleFn` is 1 because the SDL adapter
already applies the physical density to the canvas. If both applied, text would
be scaled twice.

Scaled font sizes are rounded to whole pixels before the face is created.
At 1.25×/1.5× a fractional 17.5px face loses hinting sharpness; 18px matches the
crispness of an integer-sized unscaled UI.

The theme scaler is idempotent: `ScaleFonts(t, 1)` is a no-op, and changing
2 → 1 restores the design sizes. Base fonts are scaled from their design size,
not replaced with a fixed 8px font.

## Desktop HiDPI status

The desktop SDL adapter reports a window scale of 1 and does not apply a canvas
transform; a display content scale of 2 therefore reaches the theme scaler but
has no windowed 2x run in this repository. It is **not claimed as verified**.

Validation when a HiDPI display is available:

1. Run the admin and ops consoles on a 2x display.
2. Capture at 1x and 2x; logical widget bounds must stay equal while physical
   pixels double.
3. Check text does not double-apply: the 2x capture should have the same
   logical text size, not 4x.
4. Run the theme tests and the desktop layout tests at both scales.

Until then, `docs/desktop-quality.md` records 2x as explicitly unverified.

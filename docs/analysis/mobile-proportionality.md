# Mobile render vs headless render: proportionality

## Resolved

Fixed in **meui v0.2.2** + **meui-gl v0.1.5**. The Android adapter reports the
2.625 display density and lays out in logical units (411×914dp); the canvas,
pointer/text-input coordinates, scroll deltas and safe-area insets are converted
once. `graphics` now scales glyphs with the canvas transform, so text grows with
the frames instead of staying at logical pixels.

The proportional reference is the same scene at **411×914**, not 360×640, because
411dp is the phone's logical width:

| Region | Before | After | 411dp reference ×2.625 |
|---|---:|---:|---:|
| Hero | 720×180 (4.00) | **996×473 (2.106)** | 379×180 → 995×472.5 (2.106) |
| Quick actions | 720×88 (8.18) | **996×231 (4.31)** | 379×88 → 995×231 (4.31) |
| Insight | 720×110 (6.55) | **996×289 (3.45)** | 379×110 → 995×288.75 (3.45) |

![Post-fix card comparison](mobile-density-fixed.png)

The full device capture and the 411dp headless reference are in
[`mobile-density-device.png`](mobile-density-device.png) and
[`mobile-density-reference-411.png`](mobile-density-reference-411.png).


Inputs:

- **Headless:** `docs/screens/phone-android.png`, 360×640, the Web/Go scene rendered
  through the software device.
- **Device:** `screencap` from the Android emulator after v0.2.1 + meui-gl v0.1.4,
  1080×2400, home page.

![Side-by-side](mobile-proportionality.png)

![Normalized cards](mobile-card-proportions.png)

## Measured geometry

| Region | Headless pixels | Headless aspect | Device pixels | Device aspect | Device/headless size |
|---|---:|---:|---:|---:|---:|
| Hero card | 328×180 | 1.822 | 720×180 | 4.000 | 2.195× wide, 1.0× high |
| Quick actions | 328×88 | 3.727 | 720×88 | 8.182 | 2.195× wide, 1.0× high |
| Insight card | 328×110 | 2.982 | 720×110 | 6.545 | 2.195× wide, 1.0× high |

The device card is **2.195× wider and exactly the same height** as the headless card.
Every card's aspect ratio is stretched by that same 2.195 factor.

| Measure | Headless | Device | Notes |
|---|---:|---:|---|
| Screen | 360×640 | 1080×2400 | 3.0× wide, 3.75× tall; device is 20:9 vs 16:9 |
| Page viewport | 360×520 | 1080×2068 | 3.0× wide, 3.98× tall |
| Hero width / screen | 91.1% | 66.7% | 720 px cap on device |
| Hero height / screen | 28.1% | 7.5% | fixed 180 px |
| Hero area / screen | 25.6% | 5.0% | 19.5% of the proportional area |
| White card pixels | 31.2% | 13.7% | 43.9% of the proportional area |
| Background pixels | 28.6% | 78.0% | the rest is empty page |

`layoutContent` uses `pageW` in physical pixels, caps cards at **720 px**, and keeps
every vertical frame in fixed pixels. At 1080 px the cap makes the card 720 px wide,
while its height remains 180 px. The font sizes are fixed too, so text is also about
1/3 of its proportional size.

## The same headless layout at device pixels

![Headless at 1080x2400](mobile-headless-1080.png)

Rendering the *headless* scene at 1080×2400 produces a hero card of exactly
**720×180** — the same as the device. It also uses the rail because the shell's
default compact threshold is 700. The device differs only by the host's compact
override and safe-area background; the cards are identical.

This rules out the emulator and the GL path: the squash comes from the scene
layout when it is given a 1080-unit width.

## Conclusion

The device image is not a scaled version of the headless image. It is the **same
fixed-pixel layout with only its width enlarged**:

- horizontal content scale: **2.195×** (720/328)
- vertical content scale: **1.0×**
- aspect distortion: **2.195×**

The 20:9 device screen explains some extra page height (the headless scene is 16:9),
but it does not explain stretched cards. The toolkit reports `Scale() == 1` on
Android, so density is not part of layout; the phone is treated as a 1080-unit
window instead of a 411dp window.

## Fix direction

1. **Proper:** report the display density from the Android adapter
   (`Scale() == 2.625` here) and scale the canvas/input/content rectangle. The
   360×640 design then maps to a 1080-wide surface with 3× type and control sizes;
   the extra device height becomes more scrollable content, not empty page.
2. **Interim app-only:** derive `s = pageW/360` in `phoneapp.layoutContent` and
   multiply every frame and font by `s`; raise/remove the 720 cap and scale the
   shell's header/nav/FAB dimensions too. This can make the device shot match the
   headless composition, but it duplicates what display scaling should do.

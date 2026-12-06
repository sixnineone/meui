# Parity evidence ledger

**Status: 2026-12-04, paused/blocked.** The Linux/CI evidence below is complete
to the extent this environment allows. Resume inputs are listed in
[`parity-status.md`](parity-status.md#resume-checklist).

This is the single place that separates **measured**, **structurally verified**,
and **blocked/unverified** work. It does not claim a Flutter performance
comparison: that measurement is blocked by the unavailable Flutter SDK and
engine artifacts in this environment.

## Versions

| Module | Version |
|---|---|
| `meui` | v0.5.85 |
| `meui-sdl` | v0.1.6 |
| `meui-render` | v0.2.7 |
| `meui-render-gl` | v0.3.17 |
| `meui-gl` | v0.5.21 |
| `meui-render-sdlgpu` | v0.2.7 |
| `meui-cli` | v0.1.22 |
| `meui-examples` | v0.1.94 |
| `meui-android` | v0.1.14 |
| `meui-ios` | v0.1.3 |
| `meui-mobile` | v0.4.4 |

## Measured locally

Linux, 1280×900, same release machine, benchmark harness
`meui-examples/cmd/tools/bench`:

| Path | p50 | p95 | Notes |
|---|---:|---:|---|
| Software paint | 65.9 ms | 92.9 ms | 9.48 MB/frame; second run 58.3/68.0 |
| GL paint | 24.2 ms | 33.6 ms | paint only; 0 alloc |
| SDL GPU full frame | 16.3 ms | 27.9 ms | clear + paint + present; **not** paint-only |

Idle-frame gate:

- idle: **2 paints / 500 ms**
- animation: **33 paints / 500 ms**

Raw JSON files are in [`docs/bench/`](bench/). These are MeUI numbers. There is **no measured Flutter Impeller or legacy
Flutter/Skia row** because no pinned Flutter SDK/engine artifacts could be
obtained here.

## Verified rendering

- Default shaped complex scripts on GL, software and SDL GPU.
- Arabic and mixed bidi screenshots:
  [`shaped-arabic.png`](diagrams/shaped-arabic.png),
  [`shaped-mixed.png`](diagrams/shaped-mixed.png),
  [`shaped-sdlgpu.png`](diagrams/shaped-sdlgpu.png).
- Whole-string system font fallback:
  [`shaped-fallback.png`](diagrams/shaped-fallback.png).
- Frame HUD and widget bounds:
  [`inspector-hud.png`](diagrams/inspector-hud.png),
  [`inspector-tree.png`](diagrams/inspector-tree.png).

## Accessibility

Implemented and Linux-tested:

- node model with role/label/value/hint/states/actions/focus order;
- App publication and action dispatch;
- virtual nodes for tabs, lists, tables, menus and tab strips;
- activate/focus/scroll actions;
- richer Android wire format and Java mapping.

Not device-verified: TalkBack/Android and macOS/Windows screen readers.

## Hot reload

- QML preview restores TextField, TextArea, ComboBox, ListView, TabPanel,
  ScrollPane, Collapsible and Table state across reloads.
- Go code hot swap is **blocked** for native Go; see
  [`hot-reload.md`](hot-reload.md).

## Packaging

| Artifact | Status |
|---|---|
| Linux tarball | verified |
| Debian `.deb` | archive/structure verified |
| RPM | magic/structure verified |
| AppDir | verified |
| AppImage | verified with external appimagetool + runtime file |
| Windows `.zip` | structure verified; runtime not |
| macOS `.app` | structure verified; runtime not |
| Signing/notarization/MSI/IPA | not implemented |

## Blocked / unverified

1. **Flutter Impeller/Skia baseline**: no Flutter SDK or engine artifacts.
2. **macOS/Windows runtime**: core cross-builds pass; no window/swapchain run.
3. **iOS simulator/device**: no macOS runner.
4. **Android device/TalkBack**: no Android device or SDK toolchain.
5. **Go code hot reload**: native Go cannot safely replace code in-process.
6. **Signed packages**: no signing keys/notarization environment.
7. **Locale-aware number/date formatting and per-script fallback**: still open.

## Reproduce

```sh
go test ./...
cd ../publish/meui-examples && go run ./cmd/tools/bench -mode software
sh ../github.com/sixnineone/meui/scripts/crossbuild.sh
```

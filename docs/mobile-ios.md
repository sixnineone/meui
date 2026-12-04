# iOS status and bridge plan

Status: build-verified, runtime unverified, 2026-12-04.

## What exists

- Public repository `github.com/sixnineone/meui-ios` (tag `v0.1.3`) with:
  - Go build-tagged iOS backend (`ios.NewApp`);
  - device/bundle info, Keychain secure storage and text/URL sharing;
  - Objective-C bridge (`MeUIBridge.m`).
- Public Xcode/SDL3 host in the same repository under `host/`:
  - Go `c-archive` entry point (`meui_main`);
  - `SDL_RunApp` boot path;
  - XcodeGen project and `scripts/build-go.sh` for device and simulator;
  - minimal mobile scene.
- GitHub Actions builds:
  - Go c-archive for `ios/arm64`;
  - SDL3 iOS xcframework from SDL 3.4.2;
  - `MeUIHost` for device and arm64 simulator;
  - arm64-only Release simulator app.

## Runtime status

- The simulator app installs; a pre-fix launch started and then crashed with
  `There can only be one UIApplication instance`.
- Fix applied: `main.m` defines `SDL_MAIN_HANDLED` before `SDL_main.h`;
  `ENABLE_DEBUG_DYLIB` and `ENABLE_PREVIEWS` are disabled; simulator builds are
  Release arm64.
- The post-fix launch has **not** been recorded. GitHub macOS simulator jobs
  were repeatedly queued and cancelled before receiving a runner.
- No physical-device run has been recorded.

Do not advertise device-level iOS support until a post-fix simulator or device
run is recorded.

## Implemented bridge surface

- device model / system version / bundle identifier;
- Keychain secure storage;
- `UIActivityViewController` text/URL share.

## Still stubbed

- permissions, connectivity, notifications, location, biometrics;
- photo picker/camera, audio capture, accessibility tree;
- deep links beyond SDL delivery;
- UIKit lifecycle and safe-area forwarding beyond what SDL provides;
- system bars, screen control and app-data directories.

## Next steps

1. Get one post-fix simulator job scheduled, capture `simctl` output and a
   screenshot, and confirm the app stays alive.
2. Run on a signed physical device.
3. Implement the `platform.App` services above, using Android as the behavior
   reference.
4. Add iOS to the performance/runtime matrix once launch is stable.

## Build

See [`host/README.md`](https://github.com/sixnineone/meui-ios/blob/main/host/README.md).
The CI workflow is `.github/workflows/simulator.yml` and
`.github/workflows/ios.yml` in `meui-ios`.

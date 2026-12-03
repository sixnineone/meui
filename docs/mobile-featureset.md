# Mobile feature-set coverage

Status: assessment of the published `meui` v0.3.0, `meui-gl` v0.1.5 and
`meui-mobile` v0.1.0 trees.

> **Implementation update (2026-12-03):** the first Android coverage pass has
> landed. `meui` v0.4.0, `meui-gl` v0.2.0, `mobilegles` v0.1.2 and
> `meui-mobile` v0.2.0 add lifecycle, orientation, device info,
> content-resolver files/app data, permission state/rationale, connectivity
> changes, file sharing, notification channels/cancel/deep-link data, secure
> storage, screen control, sensors, haptics, a photo picker and deep links.
> The matrix below is the pre-pass baseline; the current user-facing readiness
> table is in the `meui-mobile` README. Remaining gaps: camera capture, audio,
> push, accessibility, sensor rate control and the iOS host/bridge. This is a coverage and sequencing document, not a
claim that every checked item is complete on every target.

Legend: **yes** = implemented and exercised on Android; **partial** = implemented
with a material limitation; **no** = absent; **desktop-only** = present in the
neutral API but false/absent on mobile.

## Executive summary

The **window, rendering, input, safe-area, density and keyboard story is strong
on Android**. The shell draws a convincing Android/iOS UI, the IME and insets are
wired, and the APK path is now reproducible through `meui new --ui mobile` and
`meui apk`.

The **platform-services story is much thinner than the UI story**. The neutral
`platform.App` surface exposes a useful first slice, but several capabilities are
query-only, Android-only, or stop at a permission without providing the feature
behind it. The largest gaps for a real app are:

1. **App lifecycle is not delivered at all.** `Window.SetOnLifecycle` exists but
   is never called; SDL's `WILL/DID_ENTER_*`, `LOW_MEMORY` and `TERMINATING`
   events are not decoded. Sensors, timers and refreshes cannot be paused.
2. **File picking is only half wired.** The SDL picker returns an Android
   `content://` URI, and the default `platform.FileIO` refuses URI refs. No
   Android content-resolver backend is installed. `AppDataDir` is likewise not
   installed from SDL's pref path.
3. **iOS is a visual idiom, not a supported platform.** There is no iOS host,
   build, Objective-C bridge or capability implementation; `-ui ios` runs the
   iOS-styled shell on the desktop. P6 is still open and needs macOS.
4. **Common mobile services are missing**: camera/photo picker, audio/mic,
   secure storage, preferences/state, deep links, push, connectivity events,
   orientation lock/keep-awake, device/OS info, accessibility.
5. **Several advertised capabilities are narrower than their names**:
   sensors are accelerometer/gyroscope only (magnetometer is defined but never
   mapped), haptics is rumble only, share is text only, location is last-known
   only, notifications are local and untargeted.

## Coverage matrix

| Area | Android | iOS | Notes |
|---|---|---|---|
| Window, GL surface, app loop | yes | no host | SDL3 + `meui-gl`; Android APK verified |
| Touch/mouse/keyboard input | yes | unverified | Touch is the same pipeline on Android |
| IME / soft keyboard | yes | unverified | Focus-driven; Android verified |
| Safe area and density | yes | not implemented | Android logical 411×914 at 2.625; iOS has no scale/inset host |
| Display orientation query | partial | no | `sdl3.App.DisplayOrientation` exists, but is not on `platform.App` and has no change event |
| App lifecycle | **no** | no | Hook stored, never invoked |
| Power / battery / charging | yes | unverified | SDL `SDL_GetPowerInfo` |
| System theme | yes (query) | unverified | No change notification |
| Accelerometer / gyroscope | yes (Android) | unverified | SDL event pump; only first device; no rate control |
| Magnetometer | **no** | no | `platform.SensorMagnetometer` exists but SDL maps no magnetometer type |
| Barometer / step counter / significant motion | no | no | Not in the neutral API |
| Haptics | partial | no | SDL rumble mapped to five named effects; no rich `VibrationEffect`/CoreHaptics |
| Permissions | yes (Android) | **no** | Android JNI; no NotDetermined/rationale distinction; no iOS mapping |
| Connectivity | yes (query) | no | online/metered only; no network type or change stream |
| Share | partial | no | text + optional URL; no files/images |
| Local notifications | partial | no | fixed channel, no actions, tap routing, cancel, schedule or push |
| Location | partial | no | enabled + last-known only; no stream/background |
| Biometrics | partial | no | Android BiometricPrompt only; prompt verified as unavailable on emulator |
| System bars | partial | no | edge-to-edge + icon appearance only |
| Clipboard | text only | unverified | SDL text clipboard |
| File dialog | partial | no | Picker opens but returned URIs cannot be read/written by default |
| App data / preferences | **no** | no | `AppDataDir` not installed from SDL pref path |
| Camera | **no** | no | Permission only; no camera API |
| Photo picker / library | no | no | File picker is not a media picker |
| Audio / microphone | no | no | No audio capability |
| Secure storage | **no** | no | No Keystore/Keychain abstraction |
| Contacts / calendar / photos data | no | no | Permissions exist, data APIs do not |
| Bluetooth / BLE / NFC | no | no | Deliberate escape hatch; no JNI helper for it |
| Deep links / app links / file associations | no | no | No host routing or manifest generation |
| Push notifications | no | no | Local notifications only |
| Screen keep-awake / orientation lock | no | no | No API |
| Device info / locale / OS version | no | no | Not on the neutral surface |
| Accessibility semantics | no | no | Not audited or exposed |
| Multi-window / foldables | partial | no | Resize is handled; no semantic states |
| Predictive back / iOS swipe-back | no | no | Android back is a key event; manifest disables predictive callback |
| Native escape hatch | yes | no | Raw `JNIHandle`; no Objective-C equivalent |

## Android: what is real

The Android implementation is a genuine, testable slice:

- `MeuiActivity` owns the system bars, density, insets, IME, permissions,
  connectivity, share, notifications, location and biometrics through JNI.
- `meui-gl` reports logical dimensions and converts canvas, input, text-input
  area, resize and insets exactly once.
- `platform.Sensors`, `Haptics`, `Power` and `SystemTheme` come from SDL and do
  not need a second native bridge.
- The emulator runs the full shell, safe area, keyboard and APK path.

The Android **limitations** are mostly feature depth and lifecycle:

- The activity does not forward `onPause`/`onResume`/`onLowMemory`/`onDestroy`
  into the neutral lifecycle hook.
- `shareText` only calls `ACTION_SEND` with `text/plain`.
- `notify` creates a fixed `"MeUi"` channel and one default importance; there is
  no cancel, action, data URI or tap intent.
- `lastLocation` reads `getLastKnownLocation` only; there is no request or
  subscription for a fresh fix.
- Permission mapping is version-blind: `POST_NOTIFICATIONS` (33),
  `READ_MEDIA_IMAGES` (33), Bluetooth permissions (31) and
  `READ_EXTERNAL_STORAGE` are all treated as if they existed on every supported
  API level. `PermissionDenied` also conflates "never asked" with "asked and
  refused" because `shouldShowRequestPermissionRationale` is not consulted.
- The Java class is a single static utility; it is easy to extend, but it is not
  a capability registry and has no manifest/Info.plist generation.

## iOS: what exists

Only the **visual idiom** exists:

- `mobile.Style.IOS` and the `ios-*` presets produce a large title, grouped list,
  action sheet and search view in the shell.
- `examples/phone -ui ios` runs that style on the desktop.
- `meui-gl` has no `//go:build ios` implementation, no Xcode/`c-archive` host,
  no Objective-C shim and no iOS APK-equivalent build. `Permissions`,
  `Connectivity`, `Share`, `Notifications`, `Location`, `Biometrics`,
  `SystemBars` and `Native` all return false from the `_other` files.
- `MOBILE-PLAN.md` P6 is still an open macOS workstream. `meui` cannot claim
  device-level iOS support until that changes.

**Decision needed:** either commit to P6 (SDL iOS + an Objective-C bridge and a
macOS CI/host) or explicitly document iOS as an idiom only and stop implying
device support in the public README.

## Common abstraction: strengths and weaknesses

Strong parts of the seam:

- neutral names/types, no OS names in `platform/capability.go`;
- runtime `(T, bool)` discovery rather than build tags;
- a single UI-thread contract for callbacks;
- permission state separated from the capability itself;
- one deliberate, documented escape hatch.

Weak parts:

1. **No process lifecycle.** This is the common dependency underneath every
   mobile service; it should be fixed before more features are added.
2. **No service for files/app data.** `FileRef` is a good start, but the backend
   that makes URIs usable is missing, and `AppDataDir` is not wired.
3. **No event streams.** Orientation, theme, connectivity and lifecycle are
   queries or absent. Apps end up polling and cannot react to resume.
4. **No permission UX model.** Statuses are too coarse for Android and there is
   no rationale/can-ask distinction; permission availability is not tied to the
   manifest.
5. **No capability metadata.** There is no `Known()`/reason/OS-version surface
   for capabilities, only for permissions.
6. **Shell and services are disconnected.** `mobile.Shell.Bind` takes only a
   `platform.Window`; it cannot react to lifecycle, deep links or orientation
   without the app threading those through manually.
7. **The escape hatch is Android-only.** iOS has no equivalent handle in the
   neutral API.
8. **No accessibility or state-restoration abstraction.**

## Specific inconsistencies to fix first

These are actionable and verifiable:

- `SensorMagnetometer` is defined but `sensorKindForType` never maps a
  magnetometer; `Has(SensorMagnetometer)` can never be true.
- `MOBILE-CAPABILITIES.md` shows `Camera()` in the proposed `platform.App`; the
  implemented interface has no camera.
- `DisplayOrientation` is only on the concrete `sdl3.App`, not on
  `platform.App`, and no orientation change event is delivered.
- `SetOnLifecycle` stores a callback and nothing calls it.
- The SDL file picker returns URI refs on Android, while the installed
  `platform.FileIO` only handles paths; reading a picked file returns
  `ErrUnsupportedRef`.
- `AppDataDir` falls back to the desktop config directory on Android.
- `Share.Text` is the only share method; `Share` has no files.
- `Notification` has no channel/action/data/cancel; the channel is hard-coded.
- `Location` has no stream and no background story.
- The Android permission bridge has no API-level fallback for newer permission
  names.
- The shell's `Back` decrements the active destination index (tab order) rather
  than a navigation stack; at the first tab it lets the platform close.
- The generated Android manifest declares only a small default permission set;
  an app that uses camera/microphone/notifications must add them manually.

## Recommended sequencing

### P0 — make an app viable on a phone

1. **Lifecycle event delivery**
   - Watch SDL's `WILL/DID_ENTER_BACKGROUND`, `WILL/DID_ENTER_FOREGROUND`,
     `LOW_MEMORY` and `TERMINATING`.
   - Deliver `platform.LifecycleEvent` on the UI thread through the existing
     `SetOnLifecycle` hook.
   - Add a small `Lifecycle` state/notification surface and let `mobile.Shell`
     expose `OnLifecycle`.
   - Have the shell/app stop sensor subscriptions and animation on pause, and
     restore/refresh on resume.
2. **File I/O and app data**
   - Install an Android `FileIO` backed by `ContentResolver` (and persistable
     URI grants for recents).
   - Install `platform.AppDataDir` from `SDL_GetPrefPath`.
   - Make the SDL dialog result round-trip: pick → read → write.
3. **Orientation and display changes**
   - Add `Orientation()`/`OrientationChanged` to the neutral surface.
   - Map SDL display-orientation events.
4. **Permission correctness**
   - Version-map Android permission names and fallbacks.
   - Add a "can ask / rationale" answer where the platform exposes it.
   - Tie generated manifests to requested permissions.
5. **iOS decision and qualification**
   - Either start P6 or change the public wording to "iOS visual idiom".

### P1 — common app services

- Camera and photo picker (SDL camera first; native only for advanced controls).
- Share files/images, not only text.
- Notifications: channels, cancel, actions, tap/deep-link payload.
- Secure storage (Android Keystore / iOS Keychain).
- Connectivity change stream and network type.
- Screen keep-awake and orientation lock.
- Device/OS/locale info.
- Deep links/app links with a shell route hook.
- Accessibility labels/roles for the common widgets.

### P2 — depth and delight

- Rich haptics (`VibrationEffect` / CoreHaptics).
- Continuous location with foreground/background policy.
- Magnetometer/step counter/barometer if the product needs them; SDL does not
  cover them, so they need a native bridge.
- Push notifications (FCM/APNs) if the product needs remote delivery.
- Audio/microphone only if a concrete product requires it.

### Escape hatch, not abstraction

Keep BLE/GATT, NFC, AR, contacts/calendar writes, health, telephony, in-app
purchase and advanced camera controls behind `App.Native()` (and add an iOS
equivalent when iOS is built). Wrapping those would create a worse SDK and a
maintenance burden.

## Proposed API shape

Small, additive extensions to the existing seam:

```go
// Lifecycle — the missing cross-cutting service.
type LifecycleState int // Active, Inactive, Background, Terminating

type Lifecycle interface {
    State() LifecycleState
    OnChange(func(LifecycleState)) (stop func())
}

type App interface {
    // ...
    Lifecycle() (Lifecycle, bool)
    Orientation() (Orientation, bool)
    DeviceInfo() DeviceInfo
    Files() (Files, bool)          // read/write/app-data/persist-uri
    SecureStorage() (SecureStorage, bool)
    Camera() (Camera, bool)
    DeepLinks() (DeepLinks, bool)
}
```

Keep `(T, bool)` discovery for optional services. Do not add build tags to the
public API. Prefer a **small number of grouped services** (`Lifecycle`, `Files`,
`Camera`) over one method per tiny query.

For the shell, add an optional service context:

```go
type Services struct {
    App       platform.App
    Lifecycle platform.Lifecycle
}

shell.Bind(wnd, root, services) // or SetServices before Bind
```

or keep `Bind` and add `shell.SetServices(...)`, so existing apps compile.

## Test plan

- Android capability matrix in CI or a documented emulator matrix: API 26, 33
  and 35; notch and gesture navigation; phone and tablet; permission grant,
  deny and "don't ask again".
- A round-trip test for pick → read → write on a real Android document URI.
- Lifecycle test: background/foreground pauses sensor delivery and resumes.
- Orientation test: rotate and assert layout/insets/orientation.
- iOS: no test story until a macOS host exists; do not claim it in release notes.
- Keep the desktop path honest: capabilities return false rather than pretending.

## Decisions requested

1. Is iOS a supported v1 target or a visual idiom only?
2. Which P1 services are in the product's first release: camera, files,
   notifications, secure storage, deep links?
3. Do we allow background location/audio/sync, and if so what is the policy?
4. Is push a framework concern or an app/escape-hatch concern?
5. What is the minimum Android API and iOS deployment target?
6. Do we add a `mobile.Services` context, or keep passing `platform.App`
   separately to the app?

The first two answers determine whether the next work is a **mobile platform
release** (lifecycle + files + permissions) or a **product-feature release**
(camera/files/secure storage/deep links).

# iOS status and bridge plan

iOS is **in scope**. An iOS platform bridge module, `github.com/sixnineone/meui-ios`, now provides Go
build-tagged Keychain, device-info and share services plus the Objective-C
bridge in the Xcode host. A host scaffold lives in the private
`flipmode.dev/meui-ios` checkout (`MeUIHost`, `project.yml`, the Go c-archive
entry point and an SDL3 `SDL_RunApp` boot path). It is **not buildable yet** on
this Linux host and has not been compiled or run: no macOS/Xcode is available.

iOS is **not a supported device target yet**. The `ios` preset and
`mobile.Style.IOS` are a visual idiom: they run on the desktop and in the
Android host, but there is no iOS application host, no `c-archive`/Xcode
project and no Objective-C bridge.

## What is missing

- An Xcode host that links the Go code as a static library and SDL3 as a
  framework.
- An Objective-C bridge for the services that Android gets through JNI:
  permissions, connectivity, sharing, notifications, location, biometrics,
  secure storage, screen control, media picker/camera, audio and accessibility.
- A UIKit view/controller shell around SDL's window, including safe-area,
  keyboard and lifecycle forwarding.
- A macOS CI runner. This checkout is Linux and has no Xcode, so iOS code
  cannot be compiled or tested here.
- An iOS GL context path in `mobilegles`; its current non-Android renderer uses
  EGL, while iOS exposes its context through SDL/EAGL.
- An SDL loading strategy that does not `dlopen("libSDL3.so")` on iOS.

## What can be reused

The neutral seam and the shell are already platform-independent. The bridge
should implement the same `platform.App` capabilities and feed
`mobile.Services`; no widget or QML code should change.

## Recommended order

1. Build a minimal Xcode host that links `meui-gl` + `mobilegles` and shows a
   plain MeUI scene.
2. Forward UIApplication lifecycle, safe-area insets and orientation.
3. Implement permissions, files/document picker, secure storage (Keychain) and
   connectivity.
4. Add photo picker/camera, audio, notifications and deep links.
5. Add accessibility labels through UIAccessibility; the GL semantic tree
   remains the same open problem as Android.

Until step 1 exists, release notes and the README must say **iOS idiom only**.

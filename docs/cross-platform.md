# Cross-platform build verification

This Linux environment has no macOS or Windows runner, but the pure-Go core is
cross-compiled in CI and locally:

```sh
sh scripts/crossbuild.sh
```

Targets:

- `windows/amd64`
- `darwin/amd64`
- `darwin/arm64`

All core packages (`meui`, widgets, theme, view, graphics, platform) compile
with `CGO_ENABLED=0`.

## What this proves

- source portability and absence of accidental Linux-only imports in the core;
- the build graph has no cgo dependency.

## What this does **not** prove

- SDL3/GL window creation on macOS or Windows;
- swapchain, input, IME, accessibility and packaging behaviour;
- runtime screenshots or performance numbers.

Those require real macOS/Windows hardware and remain tracked as
`DESKTOP-1` / `A11Y-2` / `IOS-1`.

# Hot reload design

## What exists

- `qmlpreview` reloads a QML scene and its `resources/` while keeping the OS
  window alive.
- `meui run --watch` restarts the whole `go run` process when Go/QML/resource
  files change.

Both are **live reload** paths. Neither preserves Go object state.

## Why native Go cannot do Flutter-style hot reload

Flutter hot reload swaps Dart/bytecode in a running VM and rebuilds the widget
tree while retaining `State` objects. A MeUI desktop app is native machine code:

- the Go runtime has no supported in-process code replacement;
- `plugin` loading is Linux/macOS-specific, cannot replace a loaded plugin, and
  is unsafe across type changes;
- swapping a process image means restarting the process, which discards state.

No amount of QML reloading recovers closures, structs, or widget objects owned
by the old binary.

## Options

| Option | State preserved | Verdict |
|---|---|---|
| QML preview reload | widget tree only, no Go state | implemented (DEV-1) |
| process restart + app state serialization | app-defined state only | recommended next step |
| Go plugin/shared-library reload | none across ABI changes; platform-limited | not recommended |
| embed an interpreter/VM for behavior | yes in principle | out of scope for native Go |

## Recommended design for state-preserving reload

1. Add a small `StateStore` contract: widgets expose `SaveState()/RestoreState`
   for user-visible state (text, selection, scroll, selected tab).
2. QML reload serializes that state by stable object ID, rebuilds the scene,
   then restores state.
3. Go behavior callbacks are re-registered by the app bootstrap; closures that
   captured old objects must be rebuilt.
4. For Go code changes, restart the process and restore the same serialized
   state (DEV-2l).

This gives Flutter-like **state preservation across QML changes**, not general
Go code hot swap. It should be documented as such; no native-Go claim is made.

## State-store progress

`meui.Stateful` now exists, with TextField, TextArea (incl. selection/scroll), ComboBox, ListView, TabPanel,
ScrollPane, Collapsible and Table snapshots. `qmlpreview` restores those values across a scene reload by
stable widget-tree path; tests restore a TextField across two built trees.
Go behavior closures are still rebuilt from scratch.

## Status

DEV-2 remains blocked in the native-binary sense. The state-store phase is the
actionable next step if state-preserving UI reload is required.

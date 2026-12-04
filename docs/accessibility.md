# Accessibility semantics

Status: neutral model landed 2026-12-04; platform bridges still pending.

## What exists

- [`platform.AccessibilityNode`](https://github.com/sixnineone/meui/blob/main/platform/accessibility.go)
  with label, role, bounds, value, hint, disabled/focused/selected state,
  tri-state checked/expanded and action lists.
- [`meui.AccessibilityTree`](https://github.com/sixnineone/meui/blob/main/accessibility.go)
  flattens a widget tree into window-local absolute nodes.
- `BaseWidget` metadata:
  - `SetAccessibilityLabel`
  - `SetAccessibilityRole`
  - `SetAccessibilityHint`
  - `SetAccessibilityValue`
  - `SetAccessibilityClickable`
  - `SetAccessibilityChecked`
  - `SetAccessibilityExpanded`
  - `SetAccessibilitySelected`
  - `SetAccessibilityActions`
- Stable traversal-path IDs so an action can be routed back to the same node
  across frames.
- Hidden widgets are skipped; disabled widgets remain announced as disabled;
  bare layout containers are omitted while their children are traversed.
- An optional `AccessibilityActionHandler` interface for backends that can
  report which action fired.

```go
save.SetAccessibilityRole("button")
save.SetAccessibilityLabel("Save changes")
save.SetAccessibilityClickable(true)

nodes := meui.AccessibilityTree(root)
```

## What is not done

- **No backend publishes the tree yet.** Android/iOS/desktop bridges still
  need to call `SetNodes` and translate actions.
- **No automatic roles.** Widgets such as `Button`, `Label`, `TextField`,
  `Tab` and `Slider` do not set roles/labels by default; callers must annotate
  them until widget-level defaults land.
- **No focus order model.** Tree order is paint order, not the screen-reader
  traversal order.
- **No semantics actions.** `AccessibilityActionHandler` is defined, but no
  adapter dispatches activate/increment/scroll back into the widget.
- **No text semantics.** Text selection, cursor position, selection range and
  text-field editing actions are not represented.
- **No tests against a real screen reader.**

## Next steps

1. Add widget defaults and QML properties for roles/labels.
2. Publish the tree from the SDL/Android/iOS adapters.
3. Route actions to a widget-level `AccessibilityAction` interface.
4. Add traversal order and modal scoping.
5. Add screen-reader smoke tests on Android, macOS and iOS.

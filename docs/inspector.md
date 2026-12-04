# Frame inspector

`MEUI_INSPECTOR=1` draws a small HUD in the GL window after app content:

```sh
MEUI_INSPECTOR=1 ./yourapp
```

![Inspector HUD](diagrams/inspector-hud.png)

It shows frames in the previous second and the current frame's elapsed paint
time. It is a debug overlay, not a widget-tree inspector yet.

`MEUI_INSPECTOR_TREE=1` overlays widget bounds, cycling red/green/blue by
depth. It runs after all content and layers.

![Inspector tree bounds](diagrams/inspector-tree.png)

Planned additions: a widget tree panel, paint breakdown, and a toggle key.

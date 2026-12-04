# Frame inspector

`MEUI_INSPECTOR=1` draws a small HUD in the GL window after app content:

```sh
MEUI_INSPECTOR=1 ./yourapp
```

![Inspector HUD](diagrams/inspector-hud.png)

It shows frames in the previous second and the current frame's elapsed paint
time. It is a debug overlay, not a widget-tree inspector yet.

Planned additions: widget bounds/tree, paint breakdown, and a toggle key.

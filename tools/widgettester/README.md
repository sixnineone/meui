# Widget tester (inside meui)

This is the all-catalog tester, kept as a **nested module** under `meui/tools`
so the core `meui` module never depends on chart/data/dev/rich widgets.

The dependency direction is:

```text
meui-widgets-*  ->  meui
widgettester    ->  meui + all meui-widgets-*
```

Because widget modules import core, a tester that imports every widget cannot
be part of the core module itself without an import cycle. The nested module
keeps it in this repository while isolating the dependency.

## Run

```bash
cd meui/tools/widgettester
go run . -list
go run . -case pie
go run . -all
```

`-all` stops at the first failure; later widgets are not attempted.

Live SDL/GL mode:

```bash
go run . -live -case pie
go run . -live -all
```

Failure screenshots:

```bash
go run . -update -case spreadsheet
```

## Local development

`go.mod` has local `replace` directives pointing at sibling `publish/meui-*`
checkouts. Remove them once the widget modules are published so the tester can
be built from the Go proxy.

## Adding a widget

Add one `Case` in `cases.go`:

```go
cases["mywidget"] = Case{
    Name: "mywidget", W: 620, H: 360,
    Build: func() meui.Widget { return widgets.NewMyWidget() },
    Run: func(h *Harness) {
        h.click(40, 30)
        h.expect(/* expected state */, "message")
    },
    Visual: func(h *Harness, img image.Image) {
        // pixel assertions
    },
}
```

Run `-case mywidget` until it passes, then `-all`, then `-live -case mywidget`.

# Widget tester (inside meui)

This nested module tests the **public core widgets** one at a time. It uses only
`github.com/sixnineone/meui` and the public SDL/GL adapter.

The private `meui-widgets-*` extensions are deliberately not imported here, so a
checkout of the public `meui` repository can build the tester without private
modules.

## Run

```bash
cd tools/widgettester
go run . -list
go run . -case splitbutton
go run . -all
```

`-all` stops at the first failure; later widgets are not attempted.

Live SDL/GL mode:

```bash
go run . -live -case splitbutton
go run . -live -all
```

Failure screenshots:

```bash
go run . -update -case splitbutton
```

## Adding a core widget

Add one `Case` in `cases.go`:

```go
cases["mywidget"] = Case{
    Name: "mywidget", W: 620, H: 360,
    Build: func() meui.Widget { return widgets.NewMyWidget() },
    Run: func(h *Harness) {
        h.click(40, 30)
        h.expect(/* expected state */, "message")
    },
}
```

Run `-case mywidget` until it passes, then `-all`, then `-live -case mywidget`.

# Widget catalog

The public `meui` repository is self-contained. It does not import or require
the private widget extensions.

## Core (`github.com/sixnineone/meui/widgets`)

- `CommandPalette`
- `BreadcrumbBar`
- `SegmentedControl`
- `RangeSlider`
- `TagInput`
- `Pagination`
- `SplitButton` / `MenuButton`
- `Banner` / `InfoBar`
- `EmptyState`
- `Skeleton`
- `NotificationCenter` / `Toast`
- `Stepper`
- `DateRangePicker`
- `MultiSelectComboBox`
- `TransferList`
- `FormFieldGroup`
- `ValidationSummary`

These are the supported public widgets. They build with the core module alone.

## Tester

The per-widget tester lives inside this repository as a nested module at
[`tools/widgettester`](../tools/widgettester/README.md). It tests the core
widgets one at a time and stops at the first failure.

```bash
cd tools/widgettester
go run . -all
go run . -live -all
```

## Private extensions

Data, developer, chart, rich-productivity and gallery widgets are kept in
private/local modules while they are developed. They are **not** published from
this repository and are not needed to build or test `meui`.

A checkout of the public repository must always build with:

```bash
go build ./...
go test ./...
```

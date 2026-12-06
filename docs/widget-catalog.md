# Widget catalog

MeUI is split so apps only import what they use.

## Core (`github.com/sixnineone/meui/widgets`)

Commands, navigation and forms:

- `CommandPalette`
- `BreadcrumbBar`
- `SegmentedControl`
- `RangeSlider`
- `TagInput`
- `Pagination`
- `SplitButton`
- `Banner`
- `EmptyState`
- `Skeleton`
- `NotificationCenter`
- `Stepper`
- `DateRangePicker`
- `MultiSelectComboBox`
- `TransferList`
- `FormFieldGroup`
- `ValidationSummary`

## `github.com/sixnineone/meui-widgets-data`

- `PropertyGrid`
- `TreeTable`
- `FilterBar`
- `QueryBuilder`
- `Spreadsheet`

## `github.com/sixnineone/meui-widgets-dev`

- `DiffViewer`
- `LogViewer`
- `FileTree`

## `github.com/sixnineone/meui-widgets-charts`

- `Sparkline`
- `LineChart`
- `AreaChart`
- `PieChart`
- `CandlestickChart`
- `Heatmap`
- `Gantt`
- `GraphView`

## `github.com/sixnineone/meui-widgets-rich`

- `RichTextEditor`
- `Kanban`
- `Scheduler`

## Versions

| module | version |
|---|---|
| `meui` | v0.5.87 |
| `meui-widgets-data` | v0.2.0 |
| `meui-widgets-dev` | v0.1.9 |
| `meui-widgets-charts` | v0.1.8 |
| `meui-widgets-rich` | v0.1.7 |
| `meui-widgets-demo` | v0.2.6 |

The four widget modules and the demo are local git repositories under
`publish/` on this machine; their remotes have not been created yet, so the Go
proxy cannot resolve them until those repositories are pushed.

## Tester

`meui-widgets-tester` isolates one widget per case, drives real window-level
input, asserts state and samples pixels in both software and live SDL/GL modes.
`-all` stops at the first failure so the next widget is not attempted.

```bash
cd publish/meui-widgets-tester
go run . -all
go run . -live -all
```

## Demo

The catalog is showcased by the standalone
[`meui-widgets-demo`](https://github.com/sixnineone/meui-widgets-demo) project,
outside `meui-examples`, so the core examples module never depends on chart,
data, devtool or rich widgets just to build.

```bash
cd publish/meui-widgets-demo
go run .
```

## Rule of thumb

Core gets small, universally useful controls with no optional dependencies.
Data-heavy, developer, chart and rich-productivity surfaces live in their own
modules. Each module paints with the active theme, has no timer-driven repaint
and can be imported independently.

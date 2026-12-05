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

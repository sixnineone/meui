# QML model + delegate lists

`ListView` accepts two model shapes:

```qml
// Legacy, still supported: values only.
ListView {
  model: ["row 01", "row 02"]
}

// Model/delegate: one custom template, repeated with data.
ListView {
  rowHeight: 56
  model: [
    { id: "tidal", title: "Tidal Almanac", subtitle: "Low Orbit Choir" },
    { id: "condensation", title: "Condensation", subtitle: "Aunt Fern's Radio" }
  ]
  delegate: ListItem {
    text: model.title
    secondary: model.subtitle
  }
}
```

`delegate` is parsed once and instantiated per visible item. Rows are built
lazily for the viewport plus one row of buffer; rows that leave the viewport are
released. `rowHeight` determines the uniform scroll geometry. If it is omitted,
the delegate's `height` is used, then 56px.

## Binding scope

The QML parser does not evaluate JavaScript. In a delegate, these values are
resolved from the current model record:

- `model.title` — the record's `title` field (dotted paths allowed)
- `model` — the record itself (useful for string models)
- `model.index` or `index` — the row index

Everything else is a normal static QML value. This is deliberately small: it
keeps delegates declarative and avoids adding an expression engine.

## Selection and touch

The list owns touch gestures. A tap selects on release; a drag scrolls and
never selects. Selection is reported through `OnItemSelected`; the selected
record's `id` is available through `SelectedID()`. Delegates that implement
`SetSelected(bool)` (such as `ListItem`) are updated automatically.

The same touch rules apply to `Repeater`, whose children are repeated into the
parent layout:

```qml
VStack {
  Repeater {
    model: [{ title: "One" }, { title: "Two" }]
    delegate: ListItem { text: model.title }
  }
}
```

`Repeater` is not virtualized; use `ListView` for large or scrolling models.

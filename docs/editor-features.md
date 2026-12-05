# CodeEditor and Markdown features

Released in `meui` v0.5.70.

## CodeEditor

### Editing

- Mouse click and drag selection; Shift + arrows/Home/End extend selection.
- `Ctrl+A` select all, `Ctrl+C/X/V` copy, cut and paste.
- `Ctrl+Z` undo, `Ctrl+Shift+Z` / `Ctrl+Y` redo. Consecutive typing groups
  into one undo step; edits are capped at 200 history entries.
- Smart Home (first non-space, then column zero), End, word movement with
  `Ctrl+Left/Right`, document ends with `Ctrl+Home/End`, PageUp/PageDown.
- Auto-indent on Enter; the new line keeps the previous indentation and adds
  one level after `{`, `[`, `(` or `:`.
- Tab inserts to the next four-space stop; Tab/Shift+Tab indents or unindents
  the selected block.
- `Ctrl+S` calls `OnSave`.
- Selections are painted in the editor, and selection replaces are one undo
  step.

### Productivity

- `Ctrl+F` opens the in-editor find bar, `Ctrl+H` opens replace.
- Find bar: Enter next, Shift+Enter previous, Tab switches the Find/Replace
  field, `Ctrl+Enter` replaces all, Escape closes.
- `Ctrl+G` opens go-to-line; type a 1-based line and press Enter.
- Matched bracket pairs are highlighted while the caret is next to a bracket.
- The identifier under the caret is highlighted across visible lines.
- Tabs are expanded to four-space stops when a file is loaded so indentation
  never renders as tofu.

## MarkdownView

- Inline bold, italic, strike-through, highlight, inline code and links.
- Heading hierarchy using the theme's heading sizes/inks.
- Wrapped paragraphs, ordered/unordered lists, task checkboxes, blockquotes
  and rules.
- Fenced code blocks with language labels and code surfaces.
- Tables with header rows, alternating row surfaces, cell padding and borders.
- Clickable links through `platform.OpenURL`.
- Drag selection, `Ctrl+A`, `Ctrl+C` copy, and `SelectAll`/`SelectedText`.

## MarkdownEditor

The two panes inherit the source editor's editing/find features and the
preview's rich rendering/selection. The demo toolbar exposes Split, Source
only, Preview only, Read-only, Undo, Redo, Find and Replace.

## Benchmarks

On the development machine:

- CodeEditor paint (700×300 software): ~5.5 ms/frame.
- Single-character insert: well under 1 µs at the benchmark's 50-iteration
  sample.
- Markdown paint (80 blocks, 900×600): ~11 ms/frame.

Idle CPU remains governed by the paint gate; neither widget owns a timer.

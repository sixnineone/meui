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
- IME preedit composition is supported, and caret movement, deletion, mouse
  hit-testing and find/replace are UTF-8 safe.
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
- `Ctrl+D` adds the next occurrence as a multi-cursor selection;
  `Ctrl+Alt+Down` adds a cursor below; Escape clears extras.
- Auto-close `()[]{}` and quotes; typing a closing character steps over it,
  and wrapping a selection is one undo step.
- `Ctrl+/` toggles line comments; `Ctrl+Shift+D` duplicates, `Ctrl+Shift+K`
  deletes, `Alt+Up/Down` moves lines, `Ctrl+Enter` inserts a line below.
- Find supports `Alt+C` case, `Alt+W` whole word and `Alt+R` regex toggles.
- `Ctrl+Shift+P` opens the command palette.
- Optional minimap (`ShowMinimap`) compresses the document and supports
  click/drag scrolling.
- Optional word wrap wraps leading/trailing display rows while keeping logical
  lines and line numbers intact; clicks and the caret follow the wrapped row.
- Brace-delimited multi-line regions fold from the gutter; folded regions are
  skipped in the visible-line model and can be toggled from the command
  palette.
- Indent guides are painted for visible indentation.

## MarkdownView

- Inline bold, italic, strike-through, highlight, inline code and links.
- Heading hierarchy using the theme's heading sizes/inks.
- Wrapped paragraphs, ordered/unordered lists, task checkboxes, blockquotes
  and rules.
- Fenced code blocks with language labels and code surfaces.
- Tables with header rows, alternating row surfaces, cell padding and borders.
- Clickable links through `platform.OpenURL`.
- Drag selection, `Ctrl+A`, `Ctrl+C` copy, and `SelectAll`/`SelectedText`.
- YAML front matter is omitted from the preview; footnotes, local images,
  `[TOC]`, heading outline (`Headings()`), word count and inline preview find
  are supported.
- Table columns honor `:---`, `:---:` and `---:` alignment and inline emphasis
  inside cells.
- Fenced code blocks use the shared syntax lexer when a language is named.
- `Ctrl+F` in the preview opens its find bar; Enter/Shift+Enter cycle matches.

## MarkdownEditor

The two panes inherit the source editor's editing/find features and the
preview's rich rendering/selection. The demo toolbar exposes Split, Source
only, Preview only, Read-only, Undo, Redo, Find, Replace, Bold, Italic, Code,
Link, Heading and List; the status line includes the live word count.

## Benchmarks

On the development machine:

- CodeEditor paint (700×300 software): ~5.5 ms/frame.
- Single-character insert: well under 1 µs at the benchmark's 50-iteration
  sample.
- Markdown paint (80 blocks, 900×600): ~11 ms/frame.

Idle CPU remains governed by the paint gate; neither widget owns a timer.

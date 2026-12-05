# Editor and Markdown rewrite

The legacy **CodeEditor** and **Markdown** implementations were removed in
`meui` v0.5.62 and rebuilt from scratch.

## Why

The old editor was over 4,600 lines and carried folding, a minimap,
completion popups, inline diagnostics, embedded markdown widgets and several
timers. The old Markdown stack was another ~4,000 lines with a parse tree,
selection engine and embedded-widget machinery. They were difficult to reason
about and kept expensive paths alive after tabs were switched away.

## New shape

### CodeEditor

- Lines are stored as strings; only the visible viewport is painted.
- Only visible lines are tokenized, with a small keyword/string/comment lexer.
- No timers, minimap, folding, completion or embedded widgets.
- Supports text editing, cursor motion, Home/End/Page keys, wheel scrolling,
  line numbers, read-only mode, language detection, file/resource loading and
  the existing callback contract (`OnTextChanged`, `OnCursorChanged`, `OnSave`).
- Public fields/API used by QML, flow and the enterprise demo are preserved.

### MarkdownView

- Block-level rendering only: headings, wrapped prose, lists, quotes, rules,
  code fences and simple table rows.
- No timers, parse tree, embedded-widget resolver or selection engine.
- Streaming (`Append`/`SetStreaming`) and light/dark palettes remain.
- Scrolling uses the existing `ScrollbarHost`.

### MarkdownEditor

- Composed from the new CodeEditor, MarkdownView and SplitView.
- Source/Preview accessors, split/source/preview modes, split ratio, read-only
  state and `OnTextChanged` are preserved.

## Deliberately removed

- Editor folding, minimap, completion popups, parameter hints, diagnostics,
  bracket matching, multi-cursor/selection features and embedded Markdown
  widgets. The embed resolver and its harness test were removed with the old
  implementation.
- Markdown selection/copy (the preview still scrolls and can be configured with
  `SetLightPalette`); this needs a new selection design if it returns.

## Performance follow-up

The rewrite removes the editor/markdown timers and full-document work.
`TestLeanEditorsStayIdleWithoutInput` proves the new widgets request no frame
over a 650ms idle window.

The enterprise shell still showed high idle CPU in local measurements after
the rewrite, while its remaining demo timers/updates were disabled. The idle
gate, opt-in update ticker and paint-state fixes are separate (v0.5.61 /
meui-gl v0.5.20). Do not claim the CPU issue is solved until the remaining
enterprise repaint source is identified and re-measured.

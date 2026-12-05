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

The remaining idle loop was in `ScrollBar.SetValue`: `ScrollbarHost.SetExtents`
calls it on every layout pass, and it marked the window dirty even when the
value was unchanged. v0.5.63 skips that redundant redraw.

Local measurement with the enterprise shell idle on the Markdown tab:

- before the scrollbar fix: ~80–97% CPU
- after the rewritten editors and scrollbar fix: ~3% CPU (measured v0.5.63 /
  examples v0.1.70)

`TestScrollbarUnchangedValueDoesNotDirtyWindow` pins the fix.

Benchmarks on this machine:

- editor paint (700×300 software): ~5.9 ms/frame
- single character insert: ~2.8 µs
- idle CPU (enterprise Markdown tab): ~3%
- editor/Markdown scrolling uses `ScrollbarHost`; bottom-of-file tests pass
- `TestLeanEditorsStayIdleWithoutInput`: no frame request over 650 ms
- `TestMarkdownEditorUsesDesktopWidth`: panes grow from 1024 to 1440
- `TestMarkdownSourceClickUsesLocalCoordinates`: clicks map to the correct source line
- `TestCodeEditorExpandsTabsForTheViewport`: indentation never renders as tofu

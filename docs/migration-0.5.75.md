# Migration notes — 0.5.75

## Editor input

- CodeEditor now implements IME `OnComposition`. Hosts that forwarded
  composition to the old widget can keep doing so; empty text cancels the
  preedit.
- Cursor columns remain byte offsets, but all public movement/deletion paths
  now snap to UTF-8 rune boundaries.

## Markdown

- The embedded-widget resolver API (`WidgetContext`, `FenceResolver`,
  `MarkdownWidget`) is not part of the lean implementation. Render fenced
  blocks as code; embed host widgets outside the Markdown surface.
- `MarkdownView` selection/copy operates on rendered text, not the original
  Markdown source. `MarkdownEditor` source copy still returns Markdown.
- Task checkbox clicks are routed through `MarkdownEditor` and rewrite the
  source marker; a standalone `MarkdownView` exposes `OnTaskToggle` instead.
- The outline is opt-in through `MarkdownEditor.SetOutlineVisible`; headings
  are available from `MarkdownView.Headings()`.

## Renderer

- Light-theme dark text requires `meui-render-gl` v0.3.17 or newer. Older GL
  backends blend grayscale coverage by glyph colour and can make dark-on-light
  text effectively invisible.

## Behavior changes

- Tabs are expanded to four-space stops on load.
- Code folding is skipped above 8,000 lines.
- Word-wrapped rows now carry selection/find/current-word decorations.

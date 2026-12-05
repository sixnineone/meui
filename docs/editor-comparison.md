# Comparison with leading editor widgets

The feature pass in `meui` v0.5.71 targets the interaction model of
VS Code/Monaco for code and Typora/Obsidian for Markdown. It is a native,
timer-free widget set, not an embedding of those products.

## Code editor

| Capability | Reference behaviour | MeUI status |
|---|---|---|
| Selection, clipboard, undo/redo | VS Code basic editing | Done, with grouped undo |
| Multi-cursor and multi-selection | VS Code multiple selections | Done: Ctrl+D next occurrence, Ctrl+Alt+Down add cursor, Esc clears |
| Find / replace / regex / whole word | VS Code find widget | Done through the in-editor find bar |
| Auto-close pairs and wrap selection | VS Code auto-closing | Done for brackets, quotes and backticks |
| Line operations | VS Code duplicate/move/delete line | Done: Ctrl+Shift+D, Ctrl+Shift+K, Alt+Up/Down, Ctrl+Enter |
| Comment toggle | VS Code toggle line comment | Done for the common language families |
| Word navigation / smart Home / document ends | VS Code cursor movement | Done |
| Indent guides | VS Code guides | Done for visible indent levels |
| Code folding | VS Code folding | Done for multi-line brace regions |
| Word wrap | VS Code wrapping | Done, visual wrapping with click mapping |
| Minimap | VS Code minimap | Done, optional `ShowMinimap` |
| Command palette | VS Code quick command | Done: Ctrl+Shift+P |
| IntelliSense / diagnostics / LSP | VS Code language features | Out of scope for the lean widget; no LSP client is embedded |

Reference: [VS Code Basic Editing](https://code.visualstudio.com/docs/editing/codebasics),
[Code Navigation](https://code.visualstudio.com/docs/editing/editingevolved),
[Monaco Editor](https://microsoft.github.io/monaco-editor/).

## Markdown

| Capability | Reference behaviour | MeUI status |
|---|---|---|
| Live source/preview split | Typora live preview, Obsidian editor | Done through MarkdownEditor |
| Inline emphasis/code/links | GFM / CommonMark | Done |
| Tables with alignment and inline formatting | Markdown Guide extended syntax | Done |
| Task lists / checkboxes | GFM | Done |
| Footnotes | Markdown Guide extended syntax | Done, with in-document jump |
| Front matter | Typora YAML front matter | Skipped from preview |
| Fenced code with language highlighting | Typora syntax highlighting | Done for the shared lexer |
| Images | Typora/Obsidian image rendering | Local images done; remote URLs intentionally not fetched |
| Table of contents | Typora `[TOC]` | Done |
| Outline | Typora outline panel | Headings API done (`Headings()`); panel UI not yet |
| Find in preview | Obsidian/Typora find | Done |
| Word count | Typora word count | Done API and demo status |
| Formatting toolbar | Typora shortcuts | Done in the MarkdownEditor demo |
| Focus/typewriter mode | Typora | Not yet |
| Math / diagrams (MathJax/Mermaid) | Typora | Not yet; would require a renderer dependency |
| Drag/drop images, export/import | Typora | Not yet |

References: [Typora](https://www.typora.io/),
[Markdown Guide Extended Syntax](https://www.markdownguide.org/extended-syntax/),
[Obsidian](https://obsidian.md/).

## Deliberate constraints

- No timers: idle widgets do not request animation frames.
- The editor paints only the visible viewport; the Markdown view lays out its
  document but paints only visible rows.
- No remote network fetches for Markdown images; local files/resources only.
- No LSP/AI completion: those are host-service features, not widget internals.

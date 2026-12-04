# Architecture diagrams

D2 sources for the diagrams used by the README and
[`../architecture.md`](../architecture.md).

| Source | Output | Used by |
|---|---|---|
| `stack.d2` | `stack.png`, `stack.svg` | README "How it fits together" |
| `renderers.d2` | `renderers.png`, `renderers.svg` | architecture guide |

Regenerate with D2 v0.10.1:

```sh
d2 --theme 0 --layout elk --pad 30 stack.d2 stack.svg
d2 --theme 0 --layout elk --pad 30 stack.d2 stack.png
d2 --theme 0 --layout tala --pad 30 renderers.d2 renderers.svg
d2 --theme 0 --layout tala --pad 30 renderers.d2 renderers.png
```

`stack.d2` uses ELK for the layered vertical layout; `renderers.d2` uses TALA
for the compact left-to-right flow. The theme is D2 theme 0 with explicit
per-node fills/strokes so the diagrams match the docs.

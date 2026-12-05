# Performance notes

Measured on the development machine (Intel i7-8650U, software renderer for the
paint benchmarks). These are regression signals, not hardware guarantees.

## Editor and Markdown

| Benchmark | Result |
|---|---|
| 20,000-line Go file `SetText` | ~13.5 ms |
| 20,000-line paint with fold scan | ~20–70 ms (fold scan is bounded below 8,000 lines) |
| 700×300 editor paint | ~5.5 ms |
| 400-block Markdown paint | ~24 ms |
| Markdown `SetText` (400 blocks) | ~0.12 ms |
| Single character insert | sub-microsecond in the sampled benchmark |
| Idle editor/Markdown | no timer, no requested frame over 650 ms |

## Bounded work

- Folding is disabled above **8,000 lines** so a huge file cannot make every
  paint pay for a full-document brace scan.
- The editor paints only visible rows; the minimap samples rows.
- Markdown lays out the document once per width/text change and paints only
  visible rows.
- Scroll sync is proportional and only runs from host scroll callbacks; it
  does not add a timer.

## Reproduce

```bash
cd github.com/sixnineone/meui
go test ./widgets -run '^$' -bench 'Benchmark(CodeEditor|Markdown)' -benchtime=3x
```

Live idle CPU should be measured separately with `ps`/`pidstat`; the paint gate
is the only thing that prevents idle frames.

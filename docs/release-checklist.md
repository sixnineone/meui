# Release checklist

1. `gofmt -l` is clean; `go vet ./...` and `go test ./...` pass in core.
2. Core, examples and backend modules are tagged from their own repositories.
3. `docs/rendering-platforms.md` and `docs/parity-evidence.md` version tables
   match the tags.
4. Examples module has no local `replace` directives.
5. Capture live light and dark launcher/dashboard windows (software `-shot`
   does not catch GL text-blending bugs).
6. Re-run idle CPU measurement and the large-file benchmarks.
7. Record visual evidence in `docs/visual-evidence.md` and migration notes.
8. Check that published tags resolve through the Go proxy, not only locally.

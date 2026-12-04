#!/bin/sh
# crossbuild — compile the pure-Go core for the desktop targets we cannot run in
# this environment. This proves source portability, not a window/swapchain run.
set -eu
cd "$(dirname "$0")/.."
for target in windows/amd64 darwin/amd64 darwin/arm64; do
	os=${target%/*}
	arch=${target#*/}
	printf '== %s/%s\n' "$os" "$arch"
	GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build ./...
done
printf 'ok: core cross-builds for windows/amd64, darwin/amd64, darwin/arm64\n'

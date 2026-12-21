#!/usr/bin/env bash
# Build the MeshBench window (cmd/meshbench3) for a release.
#
#   packaging/build-window.sh <output binary> <version>
#
# GOOS, GOARCH, CGO_ENABLED and CC are taken from the environment, so the
# Windows leg cross-builds it the way it cross-builds everything else.
#
# One script for all three platforms because the window is three builds in a
# row, each feeding the next, and a leg that forgot one would still compile:
#
#   the guest agent      embedded by internal/firmware/linuxvm; without it a
#                        Windows or macOS build has a Linux VM it cannot start
#   the bindings         TypeScript generated from the Go bridge, never tracked
#   the page             Vite's build, embedded by the Go binary as its window
#
# The bindings need wails3 at exactly the version go.mod pins: its generator
# and its runtime are released together, and a newer generator writes calls
# an older runtime does not answer.
set -euo pipefail

out=${1:?where the binary goes}
ver=${2:?the version, without its v}
root=$(cd "$(dirname "$0")/.." && pwd)
case "$out" in /*) ;; *) out="$PWD/$out" ;; esac

for t in go node npm; do
  command -v "$t" >/dev/null || { echo "::error::build-window needs $t on this runner" >&2; exit 1; }
done

cd "$root"
echo "--- the guest agent"
# For the machine doing the build, whatever the target: go generate runs a
# Linux build of its own.
env -u GOOS -u GOARCH -u CC -u CGO_ENABLED go generate ./internal/firmware/linuxvm
test -s internal/firmware/linuxvm/guestbin/meshbench-guest

cd "$root/cmd/meshbench3"
echo "--- what is copied in"
mkdir -p data frontend/public/fonts
cp "$root/docs/verbs.json" data/
for f in Inter.ttf SpaceGrotesk.ttf JetBrainsMono-Regular.ttf JetBrainsMono-Bold.ttf; do
  cp "$root/internal/ui/theme/brandfont/$f" frontend/public/fonts/
done

echo "--- the bindings"
want=$(awk '$1 == "github.com/wailsapp/wails/v3" { print $2 }' go.mod)
[ -n "$want" ] || { echo "::error::go.mod names no wails version" >&2; exit 1; }
tools=$(mktemp -d)
# Without cgo, so the generator needs no GTK or WebKit headers of its own: it
# reads Go source and never opens a window.
env -u GOOS -u GOARCH -u CC CGO_ENABLED=0 GOBIN="$tools" \
  go install "github.com/wailsapp/wails/v3/cmd/wails3@$want"
env -u GOOS -u GOARCH -u CC -u CGO_ENABLED \
  "$tools/wails3" generate bindings -f '-tags gtk3' -clean=true -ts -i
rm -rf "$tools"

echo "--- the page"
(cd frontend && npm ci --no-audit --no-fund && npx vite build)
test -s frontend/dist/index.html

echo "--- the binary"
gui=""
[ "${GOOS:-$(go env GOOS)}" = windows ] && gui="-H windowsgui"
go build -trimpath -tags gtk3 \
  -ldflags "$gui -X github.com/MeshBench/meshbench/internal/app/version.Version=v$ver" \
  -o "$out" .
ls -la "$out"

#!/bin/bash
#
# Build MeshBench.app. Run from the repository root on a Mac:
#
#     packaging/macos-app.sh 0.1.0
#
# This is deliberately a script rather than only workflow YAML, because
# MeshBench's macOS builds run on a Mac we own and this is the same work either
# way: a self-hosted runner calls this, and so can a person. The 10x rate on
# hosted macOS minutes is what first bought the Mac, and that reason went with
# the repository going public; what the script still buys is being able to
# build and inspect the bundle by hand on the machine in front of you.
#
# What it does NOT do is notarise. Ad-hoc signing is enough to run on the
# machine that built it, and not enough for anybody else - Gatekeeper will
# refuse a downloaded copy until there is a Developer ID and a notarisation
# step. That needs an Apple account, so it waits for one.
set -euo pipefail

VER="${1:-0.0.0}"
OUT="${OUT:-dist/macos}"
APP="$OUT/MeshBench.app"

command -v go >/dev/null || { echo "go is not on PATH" >&2; exit 1; }
[ -f go.mod ] || { echo "run this from the repository root" >&2; exit 1; }

# A release is X.Y.Z, or X.Y.Z-dev.N on the development channel, everywhere it
# is spelled - version.plainRelease keeps the suffix - and the control socket's
# pairing rule reads exactly that: a workbench stamped vv0.1.0 is not a release
# at all as far as it can tell, and pairs happily with every client of every
# version. The client publisher already refuses anything else, so half a
# release would go out. A dev build says so in its own name and is exempt.
case "$VER" in
  *-dev-*) ;;
  *) echo "$VER" | grep -qE '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?$' ||
       { echo "version '$VER' is not X.Y.Z or X.Y.Z-dev.N" >&2; exit 1; } ;;
esac

# Without this a build only opens on the macOS it was made on, or later.
export MACOSX_DEPLOYMENT_TARGET=13.0

rm -rf "$OUT"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"

echo "--- the window"
# First, because its script also builds the Linux VM's guest agent, which the
# command-line binary below embeds as well.
packaging/build-window.sh "$APP/Contents/MacOS/meshbench3" "$VER"

echo "--- binary"
# The CARTO key comes from the workflow's own environment, the same secret the
# Linux and Windows builds are stamped with. Without it a downloaded macOS
# build had no default basemap key at all, so the one platform nobody checked
# was the one shipping without the thing every other platform ships with.
go build -trimpath \
  -ldflags "-X gioui.org/app.ID=io.github.meshbench.meshbench \
            -X github.com/MeshBench/meshbench/internal/world/basemap.defaultCartoKey=${CARTO_API_KEY} \
            -X github.com/MeshBench/meshbench/internal/app/version.Version=v$VER" \
  -o "$APP/Contents/MacOS/meshbench-bin" ./cmd/meshbench

for b in meshbench3 meshbench-bin; do
  min=$(otool -l "$APP/Contents/MacOS/$b" | awk '$1 == "minos" { print $2; exit }')
  [ "$(printf '%s\n' "$min" "$MACOSX_DEPLOYMENT_TARGET" | sort -V | tail -1)" = "$MACOSX_DEPLOYMENT_TARGET" ] ||
    { echo "$b needs macOS $min, want $MACOSX_DEPLOYMENT_TARGET or older" >&2; exit 1; }
done

echo "--- icon"
ICONSET=$(mktemp -d)/meshbench.iconset
mkdir -p "$ICONSET"
# The names iconutil insists on, mapped from the committed sizes.
cp packaging/icons/meshbench-16.png  "$ICONSET/icon_16x16.png"
cp packaging/icons/meshbench-32.png  "$ICONSET/icon_16x16@2x.png"
cp packaging/icons/meshbench-32.png  "$ICONSET/icon_32x32.png"
cp packaging/icons/meshbench-64.png  "$ICONSET/icon_32x32@2x.png"
cp packaging/icons/meshbench-128.png "$ICONSET/icon_128x128.png"
cp packaging/icons/meshbench-256.png "$ICONSET/icon_128x128@2x.png"
cp packaging/icons/meshbench-256.png "$ICONSET/icon_256x256.png"
cp packaging/icons/meshbench-512.png "$ICONSET/icon_256x256@2x.png"
cp packaging/icons/meshbench-512.png "$ICONSET/icon_512x512.png"
iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/MeshBench.icns"

echo "--- what travels with it"
cp -r fixtures "$APP/Contents/Resources/fixtures"
go run ./tools/licgen -text "$APP/Contents/Resources/LICENCES" >/dev/null

# macOS ends an application that touches Bluetooth without saying why, so the
# usage line below is what stands between "serve over Bluetooth" and a crash.
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>MeshBench</string>
  <key>CFBundleDisplayName</key><string>MeshBench</string>
  <key>CFBundleIdentifier</key><string>io.github.meshbench.meshbench</string>
  <key>CFBundleVersion</key><string>$VER</string>
  <key>CFBundleShortVersionString</key><string>$VER</string>
  <key>CFBundleExecutable</key><string>meshbench</string>
  <key>CFBundleIconFile</key><string>MeshBench</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>LSMinimumSystemVersion</key><string>$MACOSX_DEPLOYMENT_TARGET</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSBluetoothAlwaysUsageDescription</key><string>MeshBench offers a simulated node over Bluetooth, so a phone or a MeshCore app can connect to it.</string>
</dict>
</plist>
PLIST

# Double-clicking the bundle opens the window, meshbench3. meshbench-bin beside
# it is the command line: headless runs, the clients' own launches, and the
# older window under "workbench".
cat > "$APP/Contents/MacOS/meshbench" <<'SH'
#!/bin/sh
here=$(dirname "$0")
exec "$here/meshbench3" "$@"
SH
chmod +x "$APP/Contents/MacOS/meshbench"

echo "--- sign"
codesign --force --deep --sign - "$APP"
codesign --verify --verbose=2 "$APP"

"$APP/Contents/MacOS/meshbench-bin" workbench -version

# The application, and no image. This used to write one of its own, named for
# the version and the architecture, from before assets carried the variant
# instead - and the caller now cuts one image per variant from this same .app.
# So that third file was a build nobody asked for, under a name nothing looks
# for, and the release refused the set: "3 dist/*dmg, want 0 or 2 - one per
# variant". Only a tag runs that check, which is why it stood this long.
#
# For an image by hand, ask for the one you mean:
#
#   packaging/macos-dmg.sh "$VER" "$OUT" dist/MeshBench-arm64-compact.dmg
#
echo "--- built $APP"
echo "    an image is packaging/macos-dmg.sh, one per variant"

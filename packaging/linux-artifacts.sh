#!/usr/bin/env bash
#
# The three Linux downloads, from one tree.
#
#   packaging/linux-artifacts.sh <tree> <variant> <version> <outdir>
#
# Called twice by the packaging job: once over the application on its own, and
# again over the same tree once the emulators have been unpacked into it. The
# bundled tree is a strict superset of the compact one, so this is one build and
# two packaging passes rather than two of everything.
#
# It is a script rather than forty lines inlined twice, because the second copy
# is where the two would drift - and a bundled AppImage that quietly lost its
# emulators would look exactly like a working one until somebody started a
# board.
set -euo pipefail

tree=${1:?the assembled tree to package}
variant=${2:?bundled or compact}
version=${3:?the version, for the deb}
# Debian reads what follows a dash as a packaging revision, which makes
# 3.0.0-alpha.1 newer than the 3.0.0 it leads to. A tilde sorts before nothing
# at all, so the finished release is offered to somebody on its alpha.
debversion=${version/-/\~}
out=${4:?where the artifacts go}

case "$variant" in
  bundled|compact) ;;
  *) echo "linux-artifacts: variant must be bundled or compact, got $variant" >&2; exit 2 ;;
esac

here=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$out"

# The tree says what it is, and the application reads it back. Without this the
# updater has only the filename to go on, and once both variants are published
# every suffix match finds two - so a bundled install could be updated into a
# compact one and lose its emulators, silently, on a machine where emulated
# boards had been working.
echo "$variant" > "$tree/VARIANT"

# --- the archive -------------------------------------------------------------
# The archive brings no libraries and nothing checks for them, so it carries a
# way to start that says which are missing, rather than the loader's one line
# in a terminal nobody opened. Only in the archive: a package has its
# dependencies and an AppImage its own copies.
cp "$here/packaging/start-meshbench.sh" "$tree/start-meshbench.sh"
chmod 755 "$tree/start-meshbench.sh"
tar czf "$out/meshbench-linux-x86_64-${variant}.tar.gz" -C "$(dirname "$tree")" "$(basename "$tree")"
rm -f "$tree/start-meshbench.sh"

# --- the AppImage ------------------------------------------------------------
# An AppDir is the tree an installed application would have. linuxdeploy turns
# it into one file that runs on any distribution above the glibc floor.
app="$out/AppDir-$variant"
rm -rf "$app"
mkdir -p "$app/usr/bin" "$app/usr/share/applications" \
         "$app/usr/share/metainfo" "$app/usr/share/meshbench"

# Everything beside the binary travels: the chip model, the emulators where this
# is the bundled pass, and Renode's support files, which it reads at runtime.
cp "$tree/meshbench" "$app/usr/bin/"
# The window. It sits beside the command-line binary because both find the
# radio model, the emulators and the fixtures beside themselves.
cp "$tree/meshbench3" "$app/usr/bin/"
cp "$tree/VARIANT" "$app/usr/bin/"
for extra in libvirtualsx1262.so renode-support qemu qemu-meshbench \
             qemu-system-xtensa renode; do
  [ -e "$tree/$extra" ] && cp -r "$tree/$extra" "$app/usr/bin/"
done
# Renode unpacks into a directory carrying its own version, so it cannot be
# listed above.
for d in "$tree"/renode*-portable; do
  [ -e "$d" ] && cp -r "$d" "$app/usr/bin/"
done
cp -r "$tree/fixtures" "$tree/fonts" "$tree/LICENCES" "$app/usr/share/meshbench/"
cp "$here/packaging/meshbench.desktop" "$app/usr/share/applications/"
cp "$here/packaging/io.github.meshbench.meshbench.metainfo.xml" "$app/usr/share/metainfo/"
for px in 16 24 32 48 64 128 256 512; do
  d="$app/usr/share/icons/hicolor/${px}x${px}/apps"
  mkdir -p "$d"
  cp "$here/packaging/icons/meshbench-${px}.png" "$d/io.github.meshbench.meshbench.png"
done

if [ ! -x /tmp/linuxdeploy ]; then
  curl -fsSL -o /tmp/linuxdeploy \
    https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/linuxdeploy-x86_64.AppImage
  chmod +x /tmp/linuxdeploy
fi
if [ ! -x /tmp/linuxdeploy-plugin-gtk.sh ]; then
  curl -fsSL -o /tmp/linuxdeploy-plugin-gtk.sh \
    https://raw.githubusercontent.com/linuxdeploy/linuxdeploy-plugin-gtk/master/linuxdeploy-plugin-gtk.sh
  chmod +x /tmp/linuxdeploy-plugin-gtk.sh
fi
# No FUSE on the runner, so the tools have to unpack themselves.
export APPIMAGE_EXTRACT_AND_RUN=1

# The window is drawn by WebKitGTK, and an AppImage has to carry all of it or
# none: the library alone is not enough, because it starts two programs of its
# own (the network and web processes) from a directory compiled into it, and a
# computer without WebKitGTK, or with another version, has nothing there that
# fits. So the helpers travel too, and the library is told to look for them
# relative to where it is started from, which the hook below makes the
# AppImage's own usr/. The path is rewritten in place, same length, because
# WebKitGTK reads no environment variable for it outside a developer build.
wk="$(pkg-config --variable=libdir webkit2gtk-4.1)/webkit2gtk-4.1"
mkdir -p "$app$wk" "$app/apprun-hooks"
cp -r "$wk/." "$app$wk/"
# WebKit fetches over HTTPS through GLib's TLS module, which is loaded by name
# at run time and so is in nobody's dependency list. Without it the window
# opens and the map under it stays blank. Ours only, because the GLib in here
# is ours too and a module built for the computer's own may not fit it.
gio="$(pkg-config --variable=giomoduledir gio-2.0)"
mkdir -p "$app/usr/lib/gio/modules"
cp "$gio/libgiognutls.so" "$app/usr/lib/gio/modules/"
cat > "$app/apprun-hooks/webkit-helpers.sh" <<'HOOK'
# WebKit's helper programs are found relative to the working directory: see
# packaging/linux-artifacts.sh. OWD is where the person started it from, which
# the AppImage's runtime sets only when it mounts rather than unpacks.
export OWD="${OWD:-$PWD}"
export LD_LIBRARY_PATH="$APPDIR/usr/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
export GIO_MODULE_DIR="$APPDIR/usr/lib/gio/modules"
cd "$APPDIR/usr"
HOOK

appimage=no
if PATH="/tmp:$PATH" DEPLOY_GTK_VERSION=3 /tmp/linuxdeploy --appdir "$app" --plugin gtk \
     --deploy-deps-only "$app$wk" \
     --deploy-deps-only "$app/usr/lib/gio/modules" \
     -d "$here/packaging/meshbench.desktop" \
     -i "$here/packaging/icons/meshbench-256.png"; then
  find "$app/usr/lib" -name 'libwebkit2gtk-4.1.so*' -type f -exec sed -i 's|/usr|././|g' {} +
  if /tmp/linuxdeploy --appdir "$app" --output appimage \
       -d "$here/packaging/meshbench.desktop" \
       -i "$here/packaging/icons/meshbench-256.png"; then
    mv MeshBench*.AppImage "$out/meshbench-x86_64-${variant}.AppImage"
    appimage=yes
  fi
fi
[ "$appimage" = yes ] || echo "::warning::the $variant AppImage did not build; its tarball still stands"

# --- the deb -----------------------------------------------------------------
# The package name carries the variant, which is why its filename does not have
# to: apt asks the question and the name answers it. Conflicts and Provides mean
# a machine has exactly one and can swap without uninstalling first.
if [ "$variant" = bundled ]; then
  pkg=meshbench-bundled
  extra_control="Conflicts: meshbench
Provides: meshbench
Replaces: meshbench"
else
  pkg=meshbench
  extra_control="Conflicts: meshbench-bundled"
fi

deb="$out/deb-$variant"
rm -rf "$deb"
mkdir -p "$deb/DEBIAN" "$deb/usr/bin" "$deb/usr/share/applications" \
         "$deb/usr/share/metainfo" "$deb/usr/share/meshbench"
# From packaging/, not from the AppDir: linuxdeploy drops its own copy of the
# icon in there under the source file's name, and that stray meshbench-256.png
# would ride into the deb's icon theme where nothing looks for it.
for px in 16 24 32 48 64 128 256 512; do
  d="$deb/usr/share/icons/hicolor/${px}x${px}/apps"
  mkdir -p "$d"
  cp "$here/packaging/icons/meshbench-${px}.png" "$d/io.github.meshbench.meshbench.png"
done
cp -r "$app/usr/bin/." "$deb/usr/bin/"
cp -r "$app/usr/share/meshbench/." "$deb/usr/share/meshbench/"
cp "$here/packaging/meshbench.desktop" "$deb/usr/share/applications/"
cp "$here/packaging/io.github.meshbench.meshbench.metainfo.xml" "$deb/usr/share/metainfo/"

cat > "$deb/DEBIAN/control" <<CONTROL
Package: ${pkg}
Version: ${debversion}
Section: science
Priority: optional
Architecture: amd64
Maintainer: MeshBench <noreply@github.com>
Depends: libc6 (>= 2.34), libgl1, libegl1, libx11-6, libx11-xcb1, libxcursor1, libxfixes3, libxkbcommon0, libxkbcommon-x11-0, libwayland-client0, libwayland-cursor0, libwayland-egl1, libvulkan1, libgtk-3-0, libwebkit2gtk-4.1-0
${extra_control}
Description: Plan and test MeshCore LoRa networks against real firmware
 MeshBench runs real MeshCore firmware against a sample-accurate LoRa
 channel over real terrain, and says what arrived at the antenna and why.
CONTROL
dpkg-deb --build --root-owner-group "$deb" "$out/${pkg}_${version}_amd64.deb"

rm -rf "$app" "$deb"
echo "linux-artifacts: $variant done"

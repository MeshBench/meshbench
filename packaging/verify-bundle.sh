#!/usr/bin/env bash
# Assert that an assembled bundle contains the emulators it claims to.
#
#   packaging/verify-bundle.sh <dir> <linux-amd64|darwin-arm64|windows-amd64>
#
# <dir> is the directory MeshBench's own binary sits in, because that is where
# a node looks: beside the executable, then the emulators' own unpacked
# layouts under it. The search below is the same one internal/firmware/emulated
# does, deliberately, so this answers "would a node find it" rather than "is
# there a file somewhere in the tree".
#
# What is required comes from packaging/emulator-pins.env and not from a list
# here, so a platform the forks publish no emulator for is not asserted into
# existence, and the day one is published the assertion arrives with the pin.
#
# The failure this exists to stop: 0.0.1 through 0.0.3 shipped two emulators
# and no radio model, then a fork renamed its assets and three platforms
# shipped no emulators at all. Both were green builds. A bundle that quietly
# lacks an emulator is the thing to design out, not to document.
set -euo pipefail

dir=${1:?the directory the MeshBench binary sits in}
platform=${2:?linux-amd64, darwin-arm64 or windows-amd64}

here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=packaging/emulator-pins.env
. "$here/emulator-pins.env"

case "$platform" in
  linux-amd64)   qemux86=$QEMUX86_ASSET_LINUX_AMD64;   qemu=$QEMU_ASSET_LINUX_AMD64;  renode=$RENODE_ASSET_LINUX_AMD64;  chip=$CHIPMODEL_ASSET_LINUX_AMD64;  chipfile=libvirtualsx1262.so ;;
  darwin-arm64)  qemux86=$QEMUX86_ASSET_DARWIN_ARM64;  qemu=$QEMU_ASSET_DARWIN_ARM64; renode=$RENODE_ASSET_DARWIN_ARM64; chip=$CHIPMODEL_ASSET_DARWIN_ARM64; chipfile=libvirtualsx1262.dylib ;;
  windows-amd64) qemux86=$QEMUX86_ASSET_WINDOWS_AMD64; qemu=$QEMU_ASSET_WINDOWS_AMD64; renode=$RENODE_ASSET_WINDOWS_AMD64; chip=$CHIPMODEL_ASSET_WINDOWS_AMD64; chipfile=libvirtualsx1262.dll ;;
  *) echo "verify-bundle: unknown platform $platform" >&2; exit 2 ;;
esac

# find_tool prints where a node starting from <dir> would find a binary.
#
# A zip cannot carry the symlink the tarball and the app bundle use, so the
# emulators' own unpacked directories are searched too. Renode's carries its
# version, so it is matched on shape.
find_tool() {
  local name=$1 sub cand p
  for sub in "" qemu/bin qemu-meshbench/bin qemu-x86_64/qemu/bin $(cd "$dir" 2>/dev/null && ls -d renode*-portable 2>/dev/null || true); do
    for cand in "$name" "$name.exe"; do
      p=$dir${sub:+/$sub}/$cand
      # -e, so a symlink that points at nothing fails here rather than at a
      # user's first emulated board.
      [ -e "$p" ] && { echo "$p"; return 0; }
    done
  done
  return 1
}

# What the tree says it is. A bundled tree missing an emulator is the failure
# this script exists for; a compact one is *meant* to have none, so checking it
# against the same list would refuse a correct artifact.
#
# An unlabelled tree is checked as bundled, which is the stricter of the two.
# Every tree the packaging builds carries a VARIANT, so reaching this means
# somebody ran the script by hand, and a checker that quietly checks less when
# it is unsure is the wrong kind of quiet.
variant=bundled
[ -f "$dir/VARIANT" ] && variant=$(tr -d '[:space:]' < "$dir/VARIANT")
echo "verify-bundle: $dir says it is $variant"

fail=0
require() {
  local name=$1 asset=$2 why=$3 found
  if [ -z "$asset" ]; then
    echo "verify-bundle: no $name is published for $platform, and the bundle does not claim one"
    return 0
  fi
  if found=$(find_tool "$name"); then
    echo "verify-bundle: $name -> $found ($(wc -c <"$found" | tr -d ' ') bytes)"
    return 0
  fi
  echo "::error::$platform bundle has no $name, so $why. Expected $asset from the pinned release" >&2
  fail=1
}

# The chip is looked for by its own file name rather than by a tool name: a
# shared library is named by its platform, and that is the name the emulator
# will be handed.
# The window, in every variant: it is what the launcher opens.
if found=$(find_tool meshbench3); then
  echo "verify-bundle: meshbench3 -> $found ($(wc -c <"$found" | tr -d ' ') bytes)"
else
  echo "::error::$platform bundle has no meshbench3, so its launcher opens nothing" >&2
  fail=1
fi
require "$chipfile" "$chip" "no emulated board can start at all"

# Renode's platform descriptions and our own peripherals. Renode reads them at
# runtime rather than having them compiled in, so a bundle that carries both
# emulators and not these can start an ESP32 board and not an nRF52 one - which
# reads as a broken emulator rather than as a missing file, and is exactly the
# shape of thing a bundle check is for.
if [ -f "$dir/renode-support/peripherals/VirtualSX1262.cs" ]; then
  echo "verify-bundle: renode-support -> $(ls "$dir"/renode-support/peripherals/*.cs | wc -l | tr -d ' ') peripherals"
else
  echo "::error::$platform bundle has no renode-support, so nRF52 boards cannot emulate" >&2
  fail=1
fi
if [ "$variant" = bundled ]; then
  require qemu-system-xtensa "$qemu" "ESP32 boards cannot emulate"
  require renode "$renode" "nRF52 boards cannot emulate"
  require qemu-system-x86_64 "$qemux86" "a build for a Linux board cannot start in the Linux VM"
else
  # A compact tree carries no emulators on purpose, and one that does is a
  # packaging mistake worth catching: it would ship as the small download and
  # cost the user the large one.
  for unwanted in qemu-system-xtensa renode qemu-system-x86_64; do
    if found=$(find_tool "$unwanted"); then
      echo "::error::a compact bundle carries $unwanted at $found" >&2
      fail=1
    fi
  done
  echo "verify-bundle: no emulators, as a compact bundle should have none"
fi

# The emoji font, in every variant. It is fetched with curl and a warning
# rather than an error, so a fetch that fails leaves a bundle that builds,
# installs, runs and draws a box where every emoji in a node name should be -
# and ScotMesh names use them heavily, so that is ten of fifty-eight names in
# one shipped fixture. On Linux and macOS a system copy usually covers it; on
# Windows there is no Noto to fall back to, which is where it was found.
# macOS is the exception: Apple Color Emoji is part of the operating system, at
# a path withEmoji() already looks in, so shipping ten megabytes of Noto beside
# it would buy nothing. Windows has no such guarantee - which is where the boxes
# were reported - and a Linux box may or may not have a Noto installed.
emoji=$(find "$dir" -name NotoColorEmoji.ttf -print -quit 2>/dev/null)
case "$platform" in
  darwin-*) emoji=${emoji:-"(macOS ships Apple Color Emoji)"} ;;
esac
if [ -z "$emoji" ]; then
  echo "::error::no NotoColorEmoji.ttf in $dir - emoji in node names will draw" \
       "as boxes on any machine without a system emoji font" >&2
  fail=1
else
  echo "verify-bundle: emoji font at ${emoji#"$dir"/}"
fi

# The Wireshark dissectors, in every variant. capture.wireshark looks for them
# beside the binary and streams frames whether or not it finds them, so a
# bundle without them opens Wireshark on undissected UDP: a window full of
# anonymous datagrams, which reads as a capture that does not work rather than
# as two scripts nobody packaged. They shipped in no bundle on any platform
# until this check existed - the LICENCES entry for the vendored dissector was
# the only trace of them in a release.
for lua in meshbench.lua meshcore_dissector.lua; do
  if [ -f "$dir/tools/dissector/$lua" ]; then
    echo "verify-bundle: dissector tools/dissector/$lua"
  else
    echo "::error::no tools/dissector/$lua in $dir - Wireshark would open on" \
         "undissected UDP" >&2
    fail=1
  fi
done

if [ "$fail" -ne 0 ]; then
  echo "verify-bundle: $dir is not shippable" >&2
  exit 1
fi
echo "verify-bundle: $platform bundle carries everything it claims"

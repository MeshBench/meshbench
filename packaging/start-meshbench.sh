#!/bin/sh
# Starts MeshBench from the plain archive, or says what this computer lacks
# and the command that installs it.
here=$(cd "$(dirname "$0")" && pwd)
missing=$(ldd "$here/meshbench3" 2>/dev/null | sed -n 's/^[[:space:]]*\(.*\) => not found.*/\1/p' | sort -u)
[ -z "$missing" ] && exec "$here/meshbench3" "$@"

if command -v apt-get >/dev/null 2>&1; then
  how="sudo apt install libwebkit2gtk-4.1-0 libgtk-3-0 libegl1 libx11-xcb1 libxcursor1 libxfixes3 libxkbcommon-x11-0 libwayland-cursor0 libwayland-egl1"
elif command -v dnf >/dev/null 2>&1; then
  how="sudo dnf install webkit2gtk4.1 gtk3 mesa-libEGL libX11-xcb libXcursor libXfixes libxkbcommon-x11 libwayland-cursor libwayland-egl"
elif command -v pacman >/dev/null 2>&1; then
  how="sudo pacman -S --needed webkit2gtk-4.1 gtk3 libglvnd libx11 libxcursor libxfixes libxkbcommon-x11 wayland"
else
  how=""
fi

say="MeshBench cannot start: this computer has no $(echo "$missing" | tr '\n' ' ' | sed 's/ $//; s/ /, /g')."
if [ -n "$how" ]; then
  say="$say

To install what it needs, run:
  $how"
fi
say="$say

The AppImage download brings these with it and needs nothing installed."
printf '%s\n' "$say" >&2
# Somebody who double-clicked this has no terminal to read.
if [ ! -t 2 ]; then
  if command -v zenity >/dev/null 2>&1; then zenity --error --no-wrap --text="$say"
  elif command -v kdialog >/dev/null 2>&1; then kdialog --error "$say"
  elif command -v xmessage >/dev/null 2>&1; then xmessage "$say"
  fi
fi
exit 1

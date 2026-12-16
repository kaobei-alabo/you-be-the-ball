#!/usr/bin/env bash
# make-icon.sh: draw the app icon again and pack it for macOS.
#
#   scripts/make-icon.sh
#
# Runs packaging/macos/icon/main.go, keeps its 1024-pixel source as
# packaging/macos/icon/icon_1024.png and packs packaging/macos/AppIcon.icns
# with iconutil (macOS only). Commit both after changing the drawing.
set -euo pipefail

[ "$(uname -s)" = Darwin ] || { echo "make-icon: iconutil needs macOS" >&2; exit 1; }
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

(cd "$root" && go run packaging/macos/icon/main.go -out "$work")
cp "$work/icon_1024.png" "$root/packaging/macos/icon/icon_1024.png"
iconutil -c icns -o "$root/packaging/macos/AppIcon.icns" "$work/AppIcon.iconset"
echo "make-icon: wrote packaging/macos/AppIcon.icns ($(stat -f %z "$root/packaging/macos/AppIcon.icns") bytes)"

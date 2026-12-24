#!/usr/bin/env bash
# Builds MissionFlow.app for Macs (Apple silicon and Intel in one), then the
# .dmg people install from and the .zip the app's updater downloads.
# Runs on a Mac, from the repository root, after `make build-web build-docs`:
#
#   server/cmd/desktop/build/mac/bundle.sh 2026.12.21 dist
#
# The app is not signed with an Apple Developer ID yet, only "ad hoc", which
# Apple silicon needs before it will run anything.
set -euo pipefail

version="$1"
# The Finder wants plain numbers: 1.3.0-rc.1 is 1.3.0 there.
number="${version%%-*}"
out="$(mkdir -p "$2" && cd "$2" && pwd)"
here="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
app="$work/MissionFlow.app"
commit="$(git rev-parse --short HEAD)"
pkg=github.com/clutchlabsapp/mission-flow/server/internal/version

# The window code is Objective-C, so cgo is on. Go itself needs macOS 13 or
# later, so the app does too. Go adds the -arch flag for
# the Intel build itself.
export CGO_ENABLED=1
export MACOSX_DEPLOYMENT_TARGET=13.0
export CGO_CFLAGS="-mmacosx-version-min=13.0"
export CGO_LDFLAGS="-framework UniformTypeIdentifiers -mmacosx-version-min=13.0"
for arch in arm64 amd64; do
  (cd server && GOARCH=$arch go build -trimpath -tags desktop,production \
    -ldflags "-s -w -X $pkg.Number=$version -X $pkg.Commit=$commit" \
    -o "$work/MissionFlow-$arch" ./cmd/desktop)
  (cd server && GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X $pkg.Number=$version -X $pkg.Commit=$commit" \
    -o "$work/missionflow-command-$arch" ./cmd/desktop-command)
done

mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
lipo -create -output "$app/Contents/MacOS/MissionFlow" "$work/MissionFlow-arm64" "$work/MissionFlow-amd64"
# The command line beside it, for resetting a password.
lipo -create -output "$app/Contents/MacOS/missionflow-command" \
  "$work/missionflow-command-arm64" "$work/missionflow-command-amd64"
sed "s/VERSION/$number/g" "$here/Info.plist" > "$app/Contents/Info.plist"

# The icon, at every size the Finder and Dock ask for.
iconset="$work/MissionFlow.iconset"
mkdir "$iconset"
for size in 16 32 128 256 512; do
  sips -z $size $size "$here/../icon.png" --out "$iconset/icon_${size}x${size}.png" >/dev/null
  double=$((size * 2))
  sips -z $double $double "$here/../icon.png" --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$iconset" -o "$app/Contents/Resources/MissionFlow.icns"

codesign --force --deep --sign - "$app"

ditto -c -k --keepParent "$app" "$out/MissionFlow-$version-mac.zip"

# The disk image: the app next to a shortcut to Applications to drag it onto.
staging="$work/dmg"
mkdir "$staging"
cp -R "$app" "$staging/"
ln -s /Applications "$staging/Applications"
hdiutil create -volname MissionFlow -srcfolder "$staging" -ov -format UDZO "$out/MissionFlow-$version-mac.dmg"

rm -rf "$work"

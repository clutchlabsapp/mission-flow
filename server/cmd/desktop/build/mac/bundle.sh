#!/usr/bin/env bash
# Builds MissionFlow.app for Macs (Apple silicon and Intel in one), then the
# .dmg people install from and the .zip the app's updater downloads.
# Runs on a Mac, from the repository root, after `make build-web build-docs`:
#
#   server/cmd/desktop/build/mac/bundle.sh 2026.12.21 dist
#
# To sign it, so a Mac opens it without a warning, set:
#
#   MAC_SIGN_AS         a "Developer ID Application" certificate in the
#                       keychain, by name or fingerprint
#   APPLE_ID            the developer account's email
#   APPLE_APP_PASSWORD  an app-specific password for it
#   APPLE_TEAM_ID       the account's team
#
# Apple then checks ("notarizes") the app, usually within minutes. Without
# MAC_SIGN_AS it's signed "ad hoc", which is enough to run it on this Mac.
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

# Apple checks only apps that run under its stricter rules (--options runtime).
# Those limit a program writing code as it runs, which is how plugins run, so
# entitlements.plist asks for that one thing back. Plugins ran without it on
# Apple silicon, but on Intel the engine asks for memory it can write and run at
# once. The file has no comments because macOS can refuse one that does.
sign() {
  if [ -n "${MAC_SIGN_AS:-}" ]; then
    codesign --force --sign "$MAC_SIGN_AS" --options runtime --timestamp "$@"
  else
    codesign --force --sign - "$@"
  fi
}

# Sends a file to Apple, waits for the answer, and attaches Apple's ticket to
# $2, so a Mac can check it with no internet.
notarize() {
  local answer id
  answer="$(xcrun notarytool submit "$1" --wait --timeout 45m --output-format json \
    --apple-id "$APPLE_ID" --password "$APPLE_APP_PASSWORD" --team-id "$APPLE_TEAM_ID")" || true
  if ! grep -q '"status" *: *"Accepted"' <<< "$answer"; then
    echo "Apple didn't accept $(basename "$1"): $answer" >&2
    id="$(sed -n 's/.*"id" *: *"\([^"]*\)".*/\1/p' <<< "$answer" | head -1)"
    if [ -n "$id" ]; then
      xcrun notarytool log "$id" --apple-id "$APPLE_ID" --password "$APPLE_APP_PASSWORD" --team-id "$APPLE_TEAM_ID" >&2 || true
    fi
    exit 1
  fi
  xcrun stapler staple "$2"
}

# The program inside first: signing the app seals what's in it.
sign "$app/Contents/MacOS/missionflow-command"
sign --entitlements "$here/entitlements.plist" "$app"
codesign --verify --deep --strict "$app"

# Without the Finder's extra details: the updater would unpack them as files of
# their own, and an app with files added no longer matches its signature.
pack() { ditto -c -k --norsrc --noextattr --noqtn --keepParent "$app" "$1"; }
if [ -n "${MAC_SIGN_AS:-}" ]; then
  pack "$work/to-check.zip"
  notarize "$work/to-check.zip" "$app"
fi
pack "$out/MissionFlow-$version-mac.zip"

# The disk image: the app next to a shortcut to Applications to drag it onto.
staging="$work/dmg"
mkdir "$staging"
ditto "$app" "$staging/MissionFlow.app"
ln -s /Applications "$staging/Applications"
hdiutil create -volname MissionFlow -srcfolder "$staging" -ov -format UDZO "$out/MissionFlow-$version-mac.dmg"
if [ -n "${MAC_SIGN_AS:-}" ]; then
  sign "$out/MissionFlow-$version-mac.dmg"
  notarize "$out/MissionFlow-$version-mac.dmg" "$out/MissionFlow-$version-mac.dmg"
fi

rm -rf "$work"

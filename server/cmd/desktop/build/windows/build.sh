#!/usr/bin/env bash
# Builds the Windows installer. Runs on Linux or a Mac (Windows needs no cgo
# for the window), from the repository root, after `make build-web
# build-docs`, with makensis installed:
#
#   server/cmd/desktop/build/windows/build.sh 2026.12.21 dist
#
# The installer is not signed yet, so Windows shows a SmartScreen warning.
set -euo pipefail

version="$1"
# Windows wants plain numbers: 1.3.0-rc.1 is 1.3.0 there.
number="${version%%-*}"
out="$(mkdir -p "$2" && cd "$2" && pwd)"
here="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
commit="$(git rev-parse --short HEAD)"
pkg=github.com/clutchlabsapp/mission-flow/server/internal/version

# The icon, version details and the manifest Windows reads from the .exe.
(cd server/cmd/desktop && go run github.com/tc-hib/go-winres@v0.3.3 simply \
  --arch amd64 --manifest gui --icon build/icon.png \
  --product-name MissionFlow --file-description MissionFlow \
  --product-version "$number" --file-version "$number" \
  --original-filename MissionFlow.exe --copyright "Clutch Labs" --out rsrc)

(cd server && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -tags desktop,production \
  -ldflags "-s -w -H windowsgui -X $pkg.Number=$version -X $pkg.Commit=$commit" \
  -o "$work/MissionFlow.exe" ./cmd/desktop)
rm server/cmd/desktop/rsrc_windows_amd64.syso

# The command line beside it, for resetting a password. A terminal program,
# so without -H windowsgui.
(cd server && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X $pkg.Number=$version -X $pkg.Commit=$commit" \
  -o "$work/missionflow-command.exe" ./cmd/desktop-command)

(cd "$here" && makensis -V2 -DVERSION="$version" -DNUMBER="$number" -DAPP="$work/MissionFlow.exe" \
  -DCOMMAND="$work/missionflow-command.exe" \
  -DOUTFILE="$out/MissionFlow-$version-windows-x64-setup.exe" installer.nsi)

rm -rf "$work"

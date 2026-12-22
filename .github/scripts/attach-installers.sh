#!/usr/bin/env bash
# Attaches the installers in a folder to a release, and adds them to its
# SHA256SUMS, keeping the lines already there for other systems:
#
#   GH_TOKEN=… .github/scripts/attach-installers.sh v2026.12.21 owner/repository dist
#
# The desktop app's updater checks every download against SHA256SUMS. Run one
# at a time for a release, or one run could drop the other's lines.
set -euo pipefail
tag="$1"
repo="$2"
cd "$3"

old="$(mktemp -d)"
listed="$(gh release view "$tag" --repo "$repo" --json assets --jq '.assets[].name')"
if grep -qx SHA256SUMS <<< "$listed"; then
  gh release download "$tag" --repo "$repo" --pattern SHA256SUMS --dir "$old"
else
  touch "$old/SHA256SUMS"
fi

sha256sum MissionFlow-* > new-sums
# The old lines, less any for a file being replaced.
awk 'NR == FNR { replaced[$2] = 1; next } !($2 in replaced)' new-sums "$old/SHA256SUMS" > kept-sums
sort -k2 kept-sums new-sums > SHA256SUMS
cat SHA256SUMS

# The installers first, so the list never names a file that isn't there yet.
gh release upload "$tag" MissionFlow-* --clobber --repo "$repo"
gh release upload "$tag" SHA256SUMS --clobber --repo "$repo"

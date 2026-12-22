// Package version is MissionFlow's own version: the date of the release, as
// year.month.day with no leading zeros, such as 2026.1.5.
//
// A release's number comes from its git tag: the build sets Number from the
// tag (v2026.12.21 gives 2026.12.21), so the image tag and the number the app
// reports always agree. A pre-release, such as 2026.12.21-rc6, counts as its
// date when a plugin asks for a version. Add each release to CHANGELOG.md.
package version

import (
	"strconv"
	"strings"
)

// Number is this release, set at build time with
// -ldflags "-X .../version.Number=2026.12.21". A build without it, such as go run
// or the tests, reports the number below. Raise it when a plugin needs
// something newer, or these builds refuse that plugin.
var Number = "2026.12.21"

// Commit is the git commit the binary was built from, set at build time with
// -ldflags "-X .../version.Commit=abc1234". Empty in a development build.
var Commit = ""

// String is the version as people see it: 2026.12.21, or 2026.12.21 (abc1234).
func String() string {
	if Commit == "" {
		return Number
	}
	return Number + " (" + Commit + ")"
}

// Parse reads a version such as 2026.12.21 or v2026.12.21. A pre-release or
// build suffix (-rc6, +abc) is ignored.
func Parse(text string) (parts [3]int, ok bool) {
	text = strings.TrimPrefix(strings.TrimSpace(text), "v")
	if cut := strings.IndexAny(text, "-+"); cut >= 0 {
		text = text[:cut]
	}
	fields := strings.Split(text, ".")
	if len(fields) != 3 {
		return parts, false
	}
	for i, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil || n < 0 || (len(field) > 1 && field[0] == '0') {
			return parts, false
		}
		parts[i] = n
	}
	return parts, true
}

// AtLeast reports whether this release is the version given or newer. A
// version that cannot be read is not met.
func AtLeast(minimum string) bool {
	want, ok := Parse(minimum)
	if !ok {
		return false
	}
	have, _ := Parse(Number)
	for i := range have {
		if have[i] != want[i] {
			return have[i] > want[i]
		}
	}
	return true
}

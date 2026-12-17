// Package version is Mission Flow's own version: major.minor.patch.
//
// Until 1.0.0, a minor release (0.2.0) may change how things work, and a
// patch release (0.1.1) only fixes them. From 1.0.0 on, only a major release
// may break what worked before. A release's number comes from its git tag:
// the build sets Number from the tag (v1.2.3 gives 1.2.3), so the image tag
// and the number the app reports always agree. Add each release to
// CHANGELOG.md.
package version

import (
	"strconv"
	"strings"
)

// Number is this release, set at build time with
// -ldflags "-X .../version.Number=1.2.3". A build without it, such as go run
// or the tests, reports the number below.
var Number = "0.1.0"

// Commit is the git commit the binary was built from, set at build time with
// -ldflags "-X .../version.Commit=abc1234". Empty in a development build.
var Commit = ""

// String is the version as people see it: 0.1.0, or 0.1.0 (abc1234).
func String() string {
	if Commit == "" {
		return Number
	}
	return Number + " (" + Commit + ")"
}

// Parse reads a version such as 0.1.0 or v0.1.0. A pre-release or build
// suffix (-beta.1, +abc) is ignored.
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

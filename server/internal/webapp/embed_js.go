//go:build js

package webapp

import "embed"

// embedded is empty in the browser demo, whose web app the static host
// serves beside it (see demo/build.mjs).
var embedded embed.FS

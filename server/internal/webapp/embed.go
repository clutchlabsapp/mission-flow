//go:build !js

package webapp

import "embed"

// embedded is the web app the build copied into site/.
//
//go:embed all:site
var embedded embed.FS

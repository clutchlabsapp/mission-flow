//go:build js

package db

// The browser demo: SQLite only, in memory, through the page's SQLite.
import _ "github.com/clutchlabsapp/mission-flow/server/internal/db/jssqlite"

// requireWritableFolder has nothing to check: the demo's database is in memory.
func requireWritableFolder(string) error { return nil }

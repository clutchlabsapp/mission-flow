//go:build !js

package db

import (
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
)

// requireWritableFolder fails with a plain explanation when SQLite could not
// write its file and journal, which otherwise surfaces as a bare "unable to
// open database file" — typically a host folder bind-mounted into a container.
func requireWritableFolder(path string) error {
	folder := filepath.Dir(path)
	probe, err := os.CreateTemp(folder, ".mission-flow-write-check-*")
	if err == nil {
		probe.Close()
		os.Remove(probe.Name())
		return nil
	}
	message := fmt.Sprintf("Cannot write to %s, where the SQLite database %s lives.", folder, path)
	if uid := os.Getuid(); uid >= 0 {
		message += fmt.Sprintf(" The app runs as user ID %d. Give that user the folder"+
			" (for a bind-mounted host folder: sudo chown -R %d:%d <host folder>),"+
			" use a named volume, or point DATABASE_URL somewhere writable."+
			" In Docker, leaving out --user (compose: user:) lets the image fix the folder"+
			" itself; set PUID and PGID to choose who owns it.", uid, uid, os.Getgid())
	} else {
		message += " Give this user the folder, or point DATABASE_URL somewhere writable."
	}
	return startup.Error(message)
}

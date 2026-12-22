package desktop

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

const (
	// backupPrefix starts every backup's file name, so pruning never
	// touches anything else in the folder.
	backupPrefix = "MissionFlow-backup-"
	backupSuffix = ".sqlite"
	// KeepBackups is how many backups a folder keeps; older ones go.
	KeepBackups = 30
	// BackupEvery is how often a backup is due.
	BackupEvery = 24 * time.Hour
)

// Backup is one backup file.
type Backup struct {
	Name  string    `json:"name"`
	Path  string    `json:"path"`
	Size  int64     `json:"size"`
	Taken time.Time `json:"taken"`
}

// BackUp copies the database into folder as one consistent file, while the
// app keeps running, then removes all but the newest KeepBackups. It
// writes under a temporary name first, so a half-written backup never
// looks like a real one.
func BackUp(ctx context.Context, d *db.DB, folder string, now time.Time) (Backup, error) {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return Backup{}, err
	}
	name := backupPrefix + now.Format("2006-01-02-150405") + backupSuffix
	path := filepath.Join(folder, name)
	partial := path + ".partial"
	os.Remove(partial)
	if _, err := d.Write.ExecContext(ctx, "VACUUM INTO ?", partial); err != nil {
		os.Remove(partial)
		return Backup{}, fmt.Errorf("could not write the backup: %w", err)
	}
	err := finish(partial, path)
	var info os.FileInfo
	if err == nil {
		info, err = os.Stat(path)
	}
	if err != nil {
		return Backup{}, err
	}
	backups, err := Backups(folder)
	if err == nil && len(backups) > KeepBackups {
		for _, old := range backups[KeepBackups:] {
			os.Remove(old.Path)
		}
	}
	return Backup{Name: name, Path: path, Size: info.Size(), Taken: now}, nil
}

// Backups are the backups in folder, newest first.
func Backups(folder string) ([]Backup, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var found []Backup
	for _, entry := range entries {
		name := entry.Name()
		stamp, ok := strings.CutPrefix(name, backupPrefix)
		if !ok || entry.IsDir() {
			continue
		}
		stamp, ok = strings.CutSuffix(stamp, backupSuffix)
		if !ok {
			continue
		}
		taken, err := time.ParseInLocation("2006-01-02-150405", stamp, time.Local)
		info, gone := entry.Info()
		if err != nil || gone != nil {
			continue
		}
		found = append(found, Backup{Name: name, Path: filepath.Join(folder, name), Size: info.Size(), Taken: taken})
	}
	slices.SortFunc(found, func(a, b Backup) int { return b.Taken.Compare(a.Taken) })
	return found, nil
}

// CheckBackup makes sure a file is a whole MissionFlow database before it
// replaces the one in use: SQLite's own check passes, and it has accounts.
// It opens the file read-only, so checking changes nothing.
func CheckBackup(ctx context.Context, path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("can't read %s", filepath.Base(path))
	}
	conn := must.Get(sql.Open("sqlite", db.SQLiteURI(path)+"?mode=ro"))
	defer conn.Close()
	var check string
	if err := conn.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&check); err != nil || check != "ok" {
		return fmt.Errorf("%s isn't a MissionFlow backup, or it is damaged", filepath.Base(path))
	}
	var users int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&users); err != nil || users == 0 {
		return fmt.Errorf("%s isn't a MissionFlow backup: it has no accounts", filepath.Base(path))
	}
	return nil
}

// ScheduleRestore copies a checked backup into the data folder, to replace
// the database the next time the app starts. Copying now means the backup
// can be on a drive that's gone by then.
func ScheduleRestore(ctx context.Context, p Paths, backup string) error {
	from, err := os.Open(backup)
	if err != nil {
		return fmt.Errorf("can't read %s", filepath.Base(backup))
	}
	defer from.Close()
	if err := CheckBackup(ctx, backup); err != nil {
		return err
	}
	partial := p.Restore + ".partial"
	to, err := os.OpenFile(partial, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(to, from)
	if err = errors.Join(err, to.Close()); err != nil {
		os.Remove(partial)
		return err
	}
	return finish(partial, p.Restore)
}

// sqliteFiles are a database and the files SQLite keeps beside it.
func sqliteFiles(path string) []string {
	return []string{path, path + "-wal", path + "-shm"}
}

// applyRestore puts a scheduled backup in place of the database, before it
// is opened. The database it replaces is kept as before-restore, which
// undoRestore puts back if the backup won't open. It says whether there
// was a restore to apply. When it can't, the database is left in place and
// the restore is dropped: tried again at some later start, it would undo the
// work done since.
func applyRestore(p Paths, now time.Time) (string, error) {
	if !exists(p.Restore) {
		return "", nil
	}
	aside := filepath.Join(p.Data, "before-restore-"+now.Format("2006-01-02-150405"))
	var moved [][2]string
	move := func(from, to string) error {
		err := os.Rename(from, to)
		if err == nil {
			moved = append(moved, [2]string{from, to})
		}
		return err
	}
	err := os.MkdirAll(aside, 0o700)
	for _, file := range sqliteFiles(p.Database) {
		if err == nil && exists(file) {
			err = move(file, filepath.Join(aside, filepath.Base(file)))
		}
	}
	if err == nil {
		err = move(p.Restore, p.Database)
	}
	if err == nil {
		return aside, nil
	}
	for _, m := range moved {
		err = errors.Join(err, os.Rename(m[1], m[0]))
	}
	os.RemoveAll(p.Restore)
	os.Remove(aside)
	return "", err
}

// undoRestore puts back the database a restore set aside.
func undoRestore(p Paths, aside string) error {
	for _, file := range sqliteFiles(p.Database) {
		os.Remove(file)
	}
	for _, file := range sqliteFiles(p.Database) {
		kept := filepath.Join(aside, filepath.Base(file))
		if exists(kept) {
			if err := os.Rename(kept, file); err != nil {
				return err
			}
		}
	}
	os.Remove(aside)
	return nil
}

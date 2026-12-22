package desktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// Settings are this computer's choices, kept beside the database rather than
// in it, so restoring a backup doesn't change where backups go.
type Settings struct {
	// Port is the 127.0.0.1 port the app last served on. Keeping it keeps
	// the window's saved preferences, which belong to an address.
	Port int `json:"port,omitempty"`
	// BackupFolder is where daily backups go; empty until someone picks one.
	BackupFolder string    `json:"backupFolder,omitempty"`
	LastBackup   time.Time `json:"lastBackup,omitzero"`
	// LastBackupError is why the last backup failed, cleared when one works.
	LastBackupError string `json:"lastBackupError,omitempty"`
	// LastUpdateCheck and Latest are the last look at GitHub's releases.
	LastUpdateCheck time.Time `json:"lastUpdateCheck,omitzero"`
	Latest          *Release  `json:"latest,omitempty"`
}

// settingsFile reads and writes Settings, one change at a time.
type settingsFile struct {
	path string
	mu   sync.Mutex
}

// Load reads the settings; a missing or unreadable file is no settings.
func (f *settingsFile) Load() Settings {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.load()
}

func (f *settingsFile) load() Settings {
	var s Settings
	if data, err := os.ReadFile(f.path); err == nil {
		json.Unmarshal(data, &s)
	}
	return s
}

// Update changes the settings and saves them, replacing the file whole so a
// crash midway leaves the old one.
func (f *settingsFile) Update(change func(*Settings)) (Settings, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.load()
	change(&s)
	return s, writeAtomically(f.path, must.Get(json.MarshalIndent(s, "", "  ")))
}

// writeAtomically replaces a file whole.
func writeAtomically(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	partial := path + ".partial"
	if err := os.WriteFile(partial, data, 0o600); err != nil {
		os.Remove(partial)
		return err
	}
	return finish(partial, path)
}

// finish gives a file written in full its real name, or removes it.
func finish(partial, path string) error {
	if err := os.Rename(partial, path); err != nil {
		os.Remove(partial)
		return err
	}
	return nil
}

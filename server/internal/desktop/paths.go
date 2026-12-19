// Package desktop runs MissionFlow as an application on one computer: the
// server on 127.0.0.1 for the app's own window, with its data in the
// person's own folders, a key made on first start, daily backups, and
// updates from GitHub releases. The window itself is in cmd/desktop.
package desktop

import (
	"os"
	"path/filepath"
)

// Paths are where the desktop app keeps everything.
type Paths struct {
	// Data is the app's folder: %AppData%\MissionFlow on Windows,
	// ~/Library/Application Support/MissionFlow on a Mac.
	Data string
	// Database is the SQLite file, in Data.
	Database string
	// Key is the encryption key, a hidden file in the home folder of the
	// person who installed the app, kept apart from the data and backups.
	Key string
	// Settings holds this computer's choices: the port, the backup folder,
	// when the last backup and update check ran.
	Settings string
	// Restore names a backup to put in place at the next start.
	Restore string
	// Updates is where downloaded installers wait to run.
	Updates string
}

// KeyFileName is the hidden file in the home folder that holds the key.
const KeyFileName = ".missionflow-key"

// DefaultPaths are the folders for the person running the app.
func DefaultPaths() (Paths, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	return PathsIn(filepath.Join(config, "MissionFlow"), home), nil
}

// PathsIn are the paths for a data folder and a home folder.
func PathsIn(data, home string) Paths {
	return Paths{
		Data:     data,
		Database: filepath.Join(data, "mission-flow.sqlite"),
		Key:      filepath.Join(home, KeyFileName),
		Settings: filepath.Join(data, "desktop.json"),
		Restore:  filepath.Join(data, "restore-pending"),
		Updates:  filepath.Join(data, "updates"),
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

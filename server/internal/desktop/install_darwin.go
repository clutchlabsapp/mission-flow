package desktop

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// install replaces the running MissionFlow.app with the one in a downloaded
// zip and starts the new one once this app quits. The old app is kept in the
// updates folder until the next update, in case the swap fails midway.
func install(p Paths, archive string) error {
	current, err := appBundle()
	if err != nil {
		return err
	}
	unpacked := filepath.Join(p.Updates, "unpacked")
	os.RemoveAll(unpacked)
	if err := unzip(archive, unpacked); err != nil {
		return err
	}
	fresh := filepath.Join(unpacked, "MissionFlow.app")
	if !exists(filepath.Join(fresh, "Contents", "MacOS", "MissionFlow")) {
		return fmt.Errorf("the download has no MissionFlow.app")
	}
	old := filepath.Join(p.Updates, "previous-"+time.Now().Format("20060102150405")+".app")
	if err := os.Rename(current, old); err != nil {
		return fmt.Errorf("could not move the old app aside: %w", err)
	}
	if err := os.Rename(fresh, current); err != nil {
		os.Rename(old, current)
		return fmt.Errorf("could not put the new app in place: %w", err)
	}
	return Relaunch(filepath.Join(current, "Contents", "MacOS", "MissionFlow"))
}

// appBundle is the .app the running program is inside.
func appBundle() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	executable, _ = filepath.EvalSymlinks(executable)
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(executable)))
	if !strings.HasSuffix(bundle, ".app") {
		return "", fmt.Errorf("MissionFlow isn't running from an app bundle, so it can't update itself")
	}
	return bundle, nil
}

// appExecutable is the running program.
func appExecutable() (string, error) { return os.Executable() }

// unzip extracts an archive, keeping file modes (the app's program must stay
// runnable) and symbolic links (frameworks use them), and refusing any entry
// that would land outside the folder.
func unzip(archive, folder string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	root, err := filepath.Abs(folder)
	if err != nil {
		return err
	}
	for _, entry := range reader.File {
		target := filepath.Join(root, entry.Name)
		if target != root && !strings.HasPrefix(target, root+string(os.PathSeparator)) {
			return fmt.Errorf("the download has a file outside its folder: %s", entry.Name)
		}
		mode := entry.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		case mode&os.ModeSymlink != 0:
			link, err := readAll(entry)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(string(link), target); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := writeEntry(entry, target, mode.Perm()); err != nil {
			return err
		}
	}
	return nil
}

func readAll(entry *zip.File) ([]byte, error) {
	from, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer from.Close()
	return io.ReadAll(io.LimitReader(from, 1<<16))
}

func writeEntry(entry *zip.File, target string, perm os.FileMode) error {
	from, err := entry.Open()
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm|0o200)
	if err != nil {
		return err
	}
	if _, err := io.Copy(to, from); err != nil {
		to.Close()
		return err
	}
	return to.Close()
}

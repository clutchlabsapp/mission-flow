package main

import (
	"context"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// shell is the window's side of desktop.Shell: the system's own dialogs,
// the browser, and quitting.
type shell struct {
	ctx context.Context
}

func (s *shell) SaveFile(title, name string, content []byte) (string, error) {
	return save(content, func() (string, error) {
		return runtime.SaveFileDialog(s.ctx, runtime.SaveDialogOptions{Title: title, DefaultFilename: name,
			CanCreateDirectories: true})
	})
}

// save writes content where the person chooses, or nowhere if they cancel.
func save(content []byte, choose func() (string, error)) (string, error) {
	path, err := choose()
	if err != nil || path == "" {
		return "", err
	}
	return path, os.WriteFile(path, content, 0o644)
}

func (s *shell) ChooseFolder(title string) (string, error) {
	return runtime.OpenDirectoryDialog(s.ctx, runtime.OpenDialogOptions{Title: title, CanCreateDirectories: true})
}

func (s *shell) ChooseFile(title string) (string, error) {
	return runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{Title: title,
		Filters: []runtime.FileFilter{{DisplayName: "MissionFlow backups (*.sqlite)", Pattern: "*.sqlite"}}})
}

func (s *shell) OpenURL(url string) { runtime.BrowserOpenURL(s.ctx, url) }

func (s *shell) Quit() { runtime.Quit(s.ctx) }

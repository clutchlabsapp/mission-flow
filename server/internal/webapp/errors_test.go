package webapp

import (
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"testing"
)

// failing is a site whose script goes wrong at one step of being sent.
type failing struct {
	fs.FS
	step string
}

type failingFile struct {
	fs.File
	step string
}

var errDisk = errors.New("the disk failed")

func (f failing) Stat(name string) (fs.FileInfo, error) { return fs.Stat(f.FS, name) }

func (f failing) Open(name string) (fs.File, error) {
	if f.step == "open" {
		return nil, errDisk
	}
	file, err := f.FS.Open(name)
	if err != nil {
		return nil, err
	}
	if f.step == "seekless" {
		return struct{ fs.File }{file}, nil
	}
	return failingFile{file, f.step}, nil
}

func (f failingFile) Stat() (fs.FileInfo, error) {
	if f.step == "stat" {
		return nil, errDisk
	}
	return f.File.Stat()
}

func (f failingFile) Read(p []byte) (int, error) {
	if f.step == "read" {
		return 0, errDisk
	}
	return f.File.Read(p)
}

func (f failingFile) Seek(offset int64, whence int) (int64, error) {
	if f.step == "seek" {
		return 0, errDisk
	}
	return f.File.(io.Seeker).Seek(offset, whence)
}

// A file that can't be sent is an error the browser won't keep: the script's
// name means it may be cached for a year.
func TestAFileThatCannotBeReadIsAnError(t *testing.T) {
	if w := get(t, Handler(failing{site(), ""}, nil), "GET", "/assets/app-abc.js", nil); w.Code != 200 || w.Body.String() != "console.log(1)" {
		t.Fatalf("working: %d %s", w.Code, w.Body)
	}
	for step, code := range map[string]int{"open": 404, "stat": 500, "seekless": 500, "read": 500, "seek": 500} {
		w := get(t, Handler(failing{site(), step}, nil), "GET", "/assets/app-abc.js", map[string]string{"Accept-Encoding": "br"})
		if w.Code != code || w.Header().Get("Cache-Control") != "" || w.Header().Get("ETag") != "" || w.Header().Get("Content-Encoding") != "" {
			t.Errorf("%s: %d %v", step, w.Code, w.Header())
		}
	}
	if _, err := Folder(filepath.Join(t.TempDir(), "nothing")); err == nil {
		t.Error("a missing folder was accepted")
	}
}

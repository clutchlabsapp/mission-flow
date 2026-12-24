package pluginrun

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"path"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// A file is too big to pass through a plugin's memory, so the server holds
// it for the length of one run and gives the code a handle. The code reads
// it a piece at a time, or passes the handle on: from a download to a
// record, or from a record to a web request.

// maxFilePiece is the most of a file the code may read or add in one call.
const maxFilePiece = 1 << 20

// maxHeldFiles is the most files one run may have open.
const maxHeldFiles = 100

// heldFile is a file one run is working with.
type heldFile struct {
	name string
	// declared is the type its sender gave it.
	declared string
	data     []byte
	// size is the whole file's, or 0 when it is too big and nobody said.
	size int64
	// tooBig is over the size an administrator allows: its bytes were
	// dropped, and attaching it only leaves a note.
	tooBig bool
}

// fileView is a file as the plugin's code sees it.
type fileView struct {
	Handle      string `json:"handle"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	TooBig      bool   `json:"tooBig"`
}

// held are the files one run is working with.
type held struct {
	runner *Runner
	files  map[string]*heldFile
	last   int
	limit  int
}

func (r *Runner) newHeld() *held { return &held{runner: r, files: map[string]*heldFile{}} }

// maximum is the largest file allowed, in bytes, as it was when the run
// first asked.
func (h *held) maximum(ctx context.Context) (int, error) {
	if h.limit == 0 {
		limit, err := store.FileLimit(ctx, h.runner.DB)
		if err != nil {
			return 0, err
		}
		h.limit = limit
	}
	return h.limit, nil
}

// room is an error when holding more bytes would take the run past twice
// the largest file: one being read and one being made.
func (h *held) room(more int) error {
	total := more
	for _, f := range h.files {
		total += len(f.data)
	}
	if total > 2*h.limit {
		return fmt.Errorf("a run can hold %d MB of files at once: close the ones it is done with", 2*h.limit>>20)
	}
	return nil
}

func (h *held) add(ctx context.Context, f *heldFile) (fileView, error) {
	limit, err := h.maximum(ctx)
	if err != nil {
		return fileView{}, err
	}
	if len(h.files) >= maxHeldFiles {
		return fileView{}, fmt.Errorf("a run can hold %d files at once: close the ones it is done with", maxHeldFiles)
	}
	if len(f.data) > limit {
		f.tooBig, f.data = true, nil
	}
	if err := h.room(len(f.data)); err != nil {
		return fileView{}, err
	}
	f.name = files.SafeName(f.name)
	h.last++
	handle := strconv.Itoa(h.last)
	h.files[handle] = f
	return f.view(handle), nil
}

func (f *heldFile) view(handle string) fileView {
	return fileView{Handle: handle, Filename: f.name, ContentType: files.ContentType(f.data, f.name, f.declared),
		Size: f.size, TooBig: f.tooBig}
}

func (h *held) find(handle string) (*heldFile, error) {
	if h == nil {
		return nil, errors.New("files can't be used here")
	}
	f := h.files[handle]
	if f == nil {
		return nil, errors.New("that file isn't open: a file lasts for one run")
	}
	return f, nil
}

// fileHosts adds the functions for files, those the plugin's permissions
// allow.
func (r *Runner) fileHosts(h map[string]jsvm.Host, l *plugins.Loaded, caller *auth.Context, m mode, open *held) {
	service := r.Service(caller)
	h["files.read"] = func(_ context.Context, raw json.RawMessage) (any, error) {
		var handle string
		var options struct {
			Offset   int    `json:"offset"`
			Length   *int   `json:"length"`
			Encoding string `json:"encoding"`
		}
		if err := args(raw, &handle, &options); err != nil {
			return nil, err
		}
		f, err := open.find(handle)
		if err != nil {
			return nil, err
		}
		if f.tooBig {
			return nil, errors.New("that file is too big to read")
		}
		start := min(max(options.Offset, 0), len(f.data))
		length := len(f.data) - start
		if options.Length != nil {
			length = min(max(*options.Length, 0), length)
		}
		if length > maxFilePiece {
			return nil, fmt.Errorf("a file is read up to %d MB at a time: give an offset and a length", maxFilePiece>>20)
		}
		return encode(f.data[start:start+length], options.Encoding)
	}
	h["files.close"] = func(_ context.Context, raw json.RawMessage) (any, error) {
		var handle string
		if err := args(raw, &handle); err != nil {
			return nil, err
		}
		delete(open.files, handle)
		return nil, nil
	}
	h["files.create"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var file struct {
			Filename    string `json:"filename"`
			ContentType string `json:"contentType"`
			Content     string `json:"content"`
			Encoding    string `json:"encoding"`
		}
		if err := args(raw, &file); err != nil {
			return nil, err
		}
		data, err := decode(file.Content, file.Encoding)
		if err != nil {
			return nil, err
		}
		return open.add(ctx, &heldFile{name: file.Filename, declared: file.ContentType, data: data, size: int64(len(data))})
	}
	h["files.append"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
		var handle, content, encoding string
		if err := args(raw, &handle, &content, &encoding); err != nil {
			return nil, err
		}
		f, err := open.find(handle)
		if err != nil {
			return nil, err
		}
		data, err := decode(content, encoding)
		if err != nil {
			return nil, err
		}
		limit, err := open.maximum(ctx)
		if err != nil {
			return nil, err
		}
		if f.size += int64(len(data)); f.tooBig || len(f.data)+len(data) > limit {
			f.tooBig, f.data = true, nil
			return f.view(handle), nil
		}
		if err := open.room(len(data)); err != nil {
			f.size -= int64(len(data))
			return nil, err
		}
		f.data = append(f.data, data...)
		return f.view(handle), nil
	}
	if slices.Contains(l.Manifest.Permissions, plugins.FilesRead) {
		h["files.list"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
			var object, id string
			if err := args(raw, &object, &id); err != nil {
				return nil, err
			}
			schema, err := r.schema(ctx, caller, object)
			if err != nil {
				return nil, err
			}
			found, err := service.Attachments(ctx, schema, id)
			if err != nil {
				return nil, err
			}
			type listed struct {
				FileID      string `json:"fileId"`
				Filename    string `json:"filename"`
				ContentType string `json:"contentType"`
				Size        int64  `json:"size"`
			}
			list := []listed{}
			for _, a := range found {
				list = append(list, listed{a.FileID, a.Filename, a.ContentType, a.Size})
			}
			return list, nil
		}
		h["files.open"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
			var id string
			if err := args(raw, &id); err != nil {
				return nil, err
			}
			file, err := service.File(ctx, id)
			if err != nil {
				return nil, err
			}
			return open.add(ctx, &heldFile{name: file.Filename, declared: file.ContentType, data: file.Bytes, size: file.Size})
		}
	}
	if m == readWrite && slices.Contains(l.Manifest.Permissions, plugins.FilesWrite) {
		h["files.attach"] = func(ctx context.Context, raw json.RawMessage) (any, error) {
			var object, id, handle string
			if err := args(raw, &object, &id, &handle); err != nil {
				return nil, err
			}
			f, err := open.find(handle)
			if err != nil {
				return nil, err
			}
			schema, err := r.schema(ctx, caller, object)
			if err != nil {
				return nil, err
			}
			if f.tooBig {
				limit, err := open.maximum(ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{"attached": false}, service.NoteSkippedFile(ctx, schema, id, f.name, f.size, limit)
			}
			attached, err := service.Attach(ctx, schema, id, records.Upload{Bytes: f.data, Filename: f.name, DeclaredType: f.declared})
			if err != nil {
				return nil, err
			}
			return map[string]any{"attached": true, "fileId": attached.Attachment.FileID}, nil
		}
	}
}

// encode is bytes as the code asked for them: text, the default, or
// base64.
func encode(data []byte, encoding string) (any, error) {
	switch encoding {
	case "", "text":
		if !utf8.Valid(data) {
			return nil, errors.New("those bytes aren't text: read them as base64")
		}
		return string(data), nil
	case "base64":
		return base64.StdEncoding.EncodeToString(data), nil
	}
	return nil, fmt.Errorf("the encoding is text or base64, not '%s'", encoding)
}

func decode(content, encoding string) ([]byte, error) {
	data := []byte(content)
	switch encoding {
	case "", "text":
	case "base64":
		var err error
		if data, err = base64.StdEncoding.DecodeString(content); err != nil {
			return nil, errors.New("the content isn't base64")
		}
	default:
		return nil, fmt.Errorf("the encoding is text or base64, not '%s'", encoding)
	}
	if len(data) > maxFilePiece {
		return nil, fmt.Errorf("a file is written up to %d MB at a time: add the rest with files.append", maxFilePiece>>20)
	}
	return data, nil
}

// headerName is the filename a Content-Disposition header gives, or "".
func headerName(header http.Header) string {
	_, params, err := mime.ParseMediaType(header.Get("Content-Disposition"))
	if err != nil {
		return ""
	}
	return params["filename"]
}

// download holds a response's body as a file.
func (h *held) download(ctx context.Context, resp *http.Response) (fileView, error) {
	limit, err := h.maximum(ctx)
	if err != nil {
		return fileView{}, err
	}
	name := headerName(resp.Header)
	if name == "" && resp.Request != nil {
		if name = path.Base(resp.Request.URL.Path); name == "/" || name == "." {
			name = ""
		}
	}
	data, size, err := readUpTo(resp.Body, limit)
	if err != nil {
		return fileView{}, err
	}
	f := &heldFile{name: name, declared: resp.Header.Get("Content-Type"), data: data, size: size}
	if data == nil {
		f.tooBig, f.size = true, max(resp.ContentLength, 0)
	}
	return h.add(ctx, f)
}

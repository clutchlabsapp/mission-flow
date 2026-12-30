package app

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Files on records: list, upload, remove, and download.
func (a *App) attachmentRoutes(router *api.Router) {
	router.Handle("GET /api/records/{object}/{id}/attachments", a.listAttachments)
	// Room for the largest file an administrator can allow, and the form
	// around it.
	router.HandleUpTo("POST /api/records/{object}/{id}/attachments", (files.MostLimitMB+1)<<20, a.uploadAttachment)
	router.Handle("DELETE /api/records/{object}/{id}/attachments/{attachmentId}", a.detachAttachment)
	router.HandleWriter("GET /api/files/{fileId}", a.downloadFile)
}

func (a *App) listAttachments(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	return service.Attachments(r.Context(), schema, r.PathValue("id"))
}

// uploadAttachment takes a multipart form: "file", and optionally "role".
func (a *App) uploadAttachment(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	limit, err := store.FileLimit(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	upload, err := readUpload(r, limit)
	if err != nil {
		return nil, err
	}
	attached, err := service.Attach(r.Context(), schema, r.PathValue("id"), upload)
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFileAttached, AuditOptions{Target: schema.APIName, TargetID: r.PathValue("id"),
		Detail: map[string]any{
			"filename": attached.Attachment.Filename, "size": attached.Attachment.Size,
			"sha256": attached.SHA256, "deduplicated": attached.Deduplicated,
		}})
	return attached.Attachment, nil
}

func readUpload(r *http.Request, limit int) (records.Upload, error) {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return records.Upload{}, records.FileTooBig(limit)
		}
		return records.Upload{}, api.Fail(http.StatusBadRequest, "Send the file as multipart form data, under 'file'")
	}
	defer r.MultipartForm.RemoveAll()
	content, header, err := formFile(r, "file", int64(limit))
	if header == nil {
		return records.Upload{}, api.Fail(http.StatusBadRequest, "Send the file as multipart form data, under 'file'")
	}
	if err != nil {
		return records.Upload{}, err
	}
	upload := records.Upload{Bytes: content, Filename: header.Filename, DeclaredType: header.Header.Get("Content-Type")}
	switch role := records.AttachmentRole(r.FormValue("role")); role {
	case "", records.RoleAttachment, records.RoleInline:
		upload.Role = role
	default:
		return records.Upload{}, api.Fail(http.StatusBadRequest, "'role' must be attachment or inline")
	}
	return upload, nil
}

// formFile reads the file sent under name, up to one byte past limit, so the
// caller can tell it was too big. The header is nil when none was sent.
func formFile(r *http.Request, name string, limit int64) ([]byte, *multipart.FileHeader, error) {
	part, header, err := r.FormFile(name)
	if err != nil {
		return nil, nil, err
	}
	defer part.Close()
	data, err := io.ReadAll(io.LimitReader(part, limit+1))
	return data, header, err
}

func (a *App) detachAttachment(r *http.Request) (any, error) {
	service, schema, err := a.recordService(r)
	if err != nil {
		return nil, err
	}
	file, err := service.Detach(r.Context(), schema, r.PathValue("id"), r.PathValue("attachmentId"))
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFileDetached, AuditOptions{Target: schema.APIName, TargetID: r.PathValue("id"),
		Detail: map[string]any{"filename": file.Filename, "sha256": file.SHA256}})
	return nil, nil
}

// downloadFile sends a file's bytes. The hash is the content, so it is the
// ETag, and the bytes never change, so they cache hard, but privately: a
// shared cache must not hand them to someone else. Uploaded markup is
// sandboxed so a browser never runs it.
func (a *App) downloadFile(w http.ResponseWriter, r *http.Request) (any, error) {
	caller, err := auth.Require(r)
	if err != nil {
		return nil, err
	}
	file, err := a.newRecordService(caller).File(r.Context(), r.PathValue("fileId"))
	if err != nil {
		return nil, err
	}
	disposition := "attachment"
	if files.ShownInPlace(file.ContentType) {
		disposition = "inline"
	}
	return sendFile(w, r, served{Type: file.ContentType, Bytes: file.Bytes, ETag: file.SHA256,
		Cache: "private, max-age=31536000, immutable", Policy: "default-src 'none'; style-src 'unsafe-inline'; sandbox",
		Disposition: disposition, Name: file.Filename})
}

// served is a stored file sent as it is. Its Policy sandboxes it, so a
// browser never runs it as one of the app's own pages.
type served struct {
	Type   string
	Bytes  []byte
	ETag   string // when set, a browser that already has it is told so
	Cache  string
	Policy string
	// Disposition is inline or attachment, with the file's Name; or empty.
	Disposition, Name string
}

func sendFile(w http.ResponseWriter, r *http.Request, f served) (any, error) {
	headers := w.Header()
	headers.Set("Content-Type", f.Type)
	if f.ETag != "" {
		headers.Set("ETag", `"`+f.ETag+`"`)
	}
	headers.Set("Cache-Control", f.Cache)
	headers.Set("X-Content-Type-Options", "nosniff")
	if f.Policy != "" {
		headers.Set("Content-Security-Policy", f.Policy)
	}
	if f.Disposition != "" {
		headers.Set("Content-Disposition", mime.FormatMediaType(f.Disposition, map[string]string{"filename": f.Name}))
	}
	if f.ETag != "" && strings.Contains(r.Header.Get("If-None-Match"), f.ETag) {
		w.WriteHeader(http.StatusNotModified)
		return api.Written{}, nil
	}
	_, _ = w.Write(f.Bytes)
	return api.Written{}, nil
}

package app

import (
	"errors"
	"io"
	"mime"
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
	part, header, err := r.FormFile("file")
	if err != nil {
		return records.Upload{}, api.Fail(http.StatusBadRequest, "Send the file as multipart form data, under 'file'")
	}
	defer part.Close()
	content, err := io.ReadAll(io.LimitReader(part, int64(limit)+1))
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
	headers := w.Header()
	headers.Set("Content-Type", file.ContentType)
	headers.Set("ETag", `"`+file.SHA256+`"`)
	headers.Set("Cache-Control", "private, max-age=31536000, immutable")
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	headers.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": file.Filename}))
	if strings.Contains(r.Header.Get("If-None-Match"), file.SHA256) {
		w.WriteHeader(http.StatusNotModified)
		return api.Written{}, nil
	}
	w.Write(file.Bytes)
	return api.Written{}, nil
}

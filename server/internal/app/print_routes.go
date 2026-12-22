package app

import (
	"bytes"
	"context"
	"fmt"
	"mime"
	"net/http"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/document"
	"github.com/clutchlabsapp/mission-flow/server/internal/document/pdf"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// MaxPrintedEntries is how many entries one combined PDF holds.
const MaxPrintedEntries = 200

// printOptions are the organisation's name and logo, for a printout's header.
func (a *App) printOptions(ctx context.Context) (document.Options, error) {
	b, err := store.CurrentBranding(ctx, a.DB)
	if err != nil {
		return document.Options{}, err
	}
	return document.Options{Name: b.AppName, Logo: b.Logo, Generated: time.Now()}, nil
}

// entriesPDF prints entries, each on its own pages, as caller sees them:
// lookups are named only where caller may read the record.
func (a *App) entriesPDF(ctx context.Context, caller *auth.Context, f forms.Form, entries []forms.Entry) ([]byte, error) {
	labels, err := a.lookupLabels(ctx, caller, f, entries)
	if err != nil {
		return nil, err
	}
	return a.printEntries(ctx, f, entries, labels)
}

// printEntries prints entries with lookup answers named by labels, by id.
func (a *App) printEntries(ctx context.Context, f forms.Form, entries []forms.Entry, labels map[string]string) ([]byte, error) {
	options, err := a.printOptions(ctx)
	if err != nil {
		return nil, err
	}
	contents := make([]document.Content, len(entries))
	for i, e := range entries {
		e.Data = forms.OpenAnswers(a.Cipher, f, e.Data)
		contents[i] = f.Content(e, labels)
	}
	var out bytes.Buffer
	if err := pdf.Render(document.Build(options, contents...), &out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// entryFilename is a PDF's name: the form's slug and the entry's id.
func entryFilename(f forms.Form, e forms.Entry) string {
	id := e.ID
	if len(id) > 8 {
		id = id[:8]
	}
	return fmt.Sprintf("%s-%s.pdf", f.Slug, id)
}

func sendPDF(w http.ResponseWriter, name string, data []byte) (any, error) {
	headers := w.Header()
	headers.Set("Content-Type", "application/pdf")
	headers.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Cache-Control", "private, no-store")
	_, _ = w.Write(data)
	return api.Written{}, nil
}

// formEntryPDF is one entry as a PDF.
func (a *App) formEntryPDF(w http.ResponseWriter, r *http.Request) (any, error) {
	f, e, caller, err := a.findEntry(r)
	if err != nil {
		return nil, err
	}
	data, err := a.entriesPDF(r.Context(), caller, *f, []forms.Entry{*e})
	if err != nil {
		return nil, err
	}
	return sendPDF(w, entryFilename(*f, *e), data)
}

// formEntriesPDF is several entries, by id and in that order, in one PDF.
func (a *App) formEntriesPDF(w http.ResponseWriter, r *http.Request) (any, error) {
	f, caller, err := a.findEntryForm(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		IDs []string `json:"ids"`
	}
	if err := api.DecodeRequired(r, &input, "ids"); err != nil {
		return nil, err
	}
	if len(input.IDs) == 0 {
		return nil, api.Fail(http.StatusBadRequest, "Choose at least one entry")
	}
	if len(input.IDs) > MaxPrintedEntries {
		return nil, api.Fail(http.StatusBadRequest, fmt.Sprintf("Print at most %d entries at a time", MaxPrintedEntries))
	}
	entries := make([]forms.Entry, 0, len(input.IDs))
	seen := map[string]bool{}
	for _, id := range input.IDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		e, err := forms.EntryByID(r.Context(), a.DB, f.ID, id)
		if err != nil {
			return nil, err
		}
		if e == nil || a.entryJSON(caller, *f, *e) == nil {
			return nil, api.Fail(http.StatusNotFound, "Entry not found")
		}
		entries = append(entries, *e)
	}
	data, err := a.entriesPDF(r.Context(), caller, *f, entries)
	if err != nil {
		return nil, err
	}
	return sendPDF(w, fmt.Sprintf("%s-%d-entries.pdf", f.Slug, len(entries)), data)
}

// saveEntryPDF puts an entry's PDF in the files of a record the caller
// may edit, such as the person the entry is about.
func (a *App) saveEntryPDF(r *http.Request) (any, error) {
	f, e, caller, err := a.findEditableEntry(r)
	if err != nil {
		return nil, err
	}
	var input struct {
		Object   string `json:"object"`
		RecordID string `json:"recordId"`
	}
	if err := api.DecodeRequired(r, &input, "object", "recordId"); err != nil {
		return nil, err
	}
	schema, err := a.schema(r.Context(), input.Object)
	if err != nil {
		return nil, err
	}
	data, err := a.entriesPDF(r.Context(), caller, *f, []forms.Entry{*e})
	if err != nil {
		return nil, err
	}
	var attached records.Attached
	err = a.DB.InTx(r.Context(), func(d *db.DB) error {
		service := a.newRecordService(caller)
		service.DB = d
		attached, err = service.Attach(r.Context(), *schema, input.RecordID,
			records.Upload{Bytes: data, Filename: entryFilename(*f, *e), DeclaredType: "application/pdf"})
		return err
	})
	if err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFileAttached, AuditOptions{Target: schema.APIName, TargetID: input.RecordID,
		Detail: map[string]any{
			"filename": attached.Attachment.Filename, "size": attached.Attachment.Size,
			"sha256": attached.SHA256, "deduplicated": attached.Deduplicated,
			"form": f.Slug, "entry": e.ID,
		}})
	return attached.Attachment, nil
}

// formLabels names lookup answers the way the form showed them to the
// person filling it in, so a PDF sent to them tells them nothing new.
func (a *App) formLabels(ctx context.Context, f forms.Form, e forms.Entry) (map[string]string, error) {
	labels := map[string]string{}
	reader := a.lookupReader()
	for _, p := range f.Definition.Pickers() {
		schema, err := a.lookupSchema(ctx, p)
		if api.IsAbort(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, c := range picks(p, e.Data) {
			if labels[c.id] != "" {
				continue
			}
			record, err := reader.Get(ctx, schema, c.id)
			if api.IsAbort(err) {
				continue
			}
			if err != nil {
				return nil, err
			}
			labels[c.id] = choiceLabel(p, schema, record)
		}
	}
	return labels, nil
}

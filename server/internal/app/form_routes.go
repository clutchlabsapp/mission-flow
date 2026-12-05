package app

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Forms are built by administrators and filled in by anyone with the link.
// Each entry is a record of the form's object.
func (a *App) formRoutes(router *api.Router) {
	router.Handle("GET /api/admin/forms", a.adminForms)
	router.Handle("POST /api/admin/forms", a.createForm)
	router.Handle("GET /api/admin/forms/{id}", a.adminForm)
	router.Handle("PUT /api/admin/forms/{id}", a.updateForm)
	router.Handle("DELETE /api/admin/forms/{id}", a.deleteForm)
	router.Handle("GET /api/forms/{slug}", a.publicForm)
	router.Handle("POST /api/forms/{slug}/submit", a.submitForm)
}

type formSummary struct {
	forms.Form
	ObjectLabel string    `json:"objectLabel"`
	CreatedAt   *api.Time `json:"createdAt,omitempty"`
	UpdatedAt   *api.Time `json:"updatedAt,omitempty"`
}

func (a *App) summarizeForm(ctx context.Context, f forms.Form) (formSummary, error) {
	summary := formSummary{Form: f, ObjectLabel: f.ObjectAPIName,
		CreatedAt: api.TimeOf(f.CreatedAt), UpdatedAt: api.TimeOf(f.UpdatedAt)}
	schema, err := store.Schema(ctx, a.DB, f.ObjectAPIName)
	if schema != nil {
		summary.ObjectLabel = schema.Label
	}
	return summary, err
}

func (a *App) adminForms(r *http.Request) (any, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	all, err := forms.List(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	out := make([]formSummary, 0, len(all))
	for _, f := range all {
		summary, err := a.summarizeForm(r.Context(), f)
		if err != nil {
			return nil, err
		}
		out = append(out, summary)
	}
	return out, nil
}

func (a *App) findForm(r *http.Request) (*forms.Form, error) {
	if _, err := auth.RequireAdmin(r); err != nil {
		return nil, err
	}
	f, err := forms.ByID(r.Context(), a.DB, r.PathValue("id"))
	if err == nil && f == nil {
		err = api.Fail(http.StatusNotFound, "Form not found")
	}
	return f, err
}

func (a *App) adminForm(r *http.Request) (any, error) {
	f, err := a.findForm(r)
	if err != nil {
		return nil, err
	}
	return a.summarizeForm(r.Context(), *f)
}

type formInput struct {
	Name          string           `json:"name"`
	Slug          string           `json:"slug"`
	ObjectAPIName string           `json:"objectApiName"`
	Definition    forms.Definition `json:"definition"`
	IsActive      *bool            `json:"isActive"`
	OwnerID       *string          `json:"ownerId"`
}

// apply checks the input and copies it onto the form. The owner must be an
// active user: entries are theirs.
func (a *App) applyForm(ctx context.Context, f *forms.Form, input formInput) error {
	f.Name, f.Slug, f.ObjectAPIName, f.Definition = strings.TrimSpace(input.Name), input.Slug, input.ObjectAPIName, input.Definition
	if input.IsActive != nil {
		f.IsActive = *input.IsActive
	}
	if input.OwnerID != nil {
		owner, err := a.activeUser(ctx, strings.ToUpper(*input.OwnerID))
		if err != nil {
			return err
		}
		if owner == nil {
			return api.Fail(http.StatusBadRequest, "The entries' owner must be an active user")
		}
		f.OwnerID = &owner.ID
	}
	schema, err := a.schema(ctx, f.ObjectAPIName)
	if err != nil {
		return err
	}
	if err := forms.Validate(*f, *schema); err != nil {
		return err
	}
	taken, err := forms.SlugTaken(ctx, a.DB, f.Slug, f.ID)
	if err == nil && taken {
		err = api.Fail(http.StatusConflict, "Another form already uses the link '"+f.Slug+"'")
	}
	return err
}

func (a *App) createForm(r *http.Request) (any, error) {
	caller, err := auth.RequireAdmin(r)
	if err != nil {
		return nil, err
	}
	var input formInput
	if err := api.DecodeRequired(r, &input, "name", "slug", "objectApiName", "definition"); err != nil {
		return nil, err
	}
	f := forms.Form{IsActive: true, OwnerID: &caller.UserID, CreatedBy: &caller.UserID}
	if err := a.applyForm(r.Context(), &f, input); err != nil {
		return nil, err
	}
	if err := forms.Save(r.Context(), a.DB, &f); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFormCreated, AuditOptions{Target: "form", TargetID: f.ID,
		Detail: map[string]any{"name": f.Name, "slug": f.Slug, "object": f.ObjectAPIName}})
	return a.summarizeForm(r.Context(), f)
}

func (a *App) updateForm(r *http.Request) (any, error) {
	f, err := a.findForm(r)
	if err != nil {
		return nil, err
	}
	var input formInput
	if err := api.DecodeRequired(r, &input, "name", "slug", "objectApiName", "definition"); err != nil {
		return nil, err
	}
	if err := a.applyForm(r.Context(), f, input); err != nil {
		return nil, err
	}
	if err := forms.Save(r.Context(), a.DB, f); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFormUpdated, AuditOptions{Target: "form", TargetID: f.ID,
		Detail: map[string]any{"name": f.Name, "slug": f.Slug, "isActive": f.IsActive}})
	return a.summarizeForm(r.Context(), *f)
}

func (a *App) deleteForm(r *http.Request) (any, error) {
	f, err := a.findForm(r)
	if err != nil {
		return nil, err
	}
	if err := forms.Delete(r.Context(), a.DB, f.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditFormDeleted, AuditOptions{Target: "form", TargetID: f.ID,
		Detail: map[string]any{"name": f.Name, "slug": f.Slug}})
	return nil, nil
}

// openForm is a form taking entries, its object, and the user who will own
// them. A closed form, a retired object or a departed owner all read as
// closed: the stranger at the link can do nothing about any of them.
func (a *App) openForm(r *http.Request) (*forms.Form, meta.ObjectSchema, *auth.Context, error) {
	ctx := r.Context()
	f, err := forms.BySlug(ctx, a.DB, r.PathValue("slug"))
	if err != nil {
		return nil, meta.ObjectSchema{}, nil, err
	}
	if f == nil {
		return nil, meta.ObjectSchema{}, nil, api.Fail(http.StatusNotFound, "Form not found")
	}
	closed := api.Fail(http.StatusGone, "This form is not taking entries")
	if !f.IsActive || f.OwnerID == nil {
		return nil, meta.ObjectSchema{}, nil, closed
	}
	schema, err := store.Schema(ctx, a.DB, f.ObjectAPIName)
	if err != nil {
		return nil, meta.ObjectSchema{}, nil, err
	}
	owner, err := a.activeUser(ctx, *f.OwnerID)
	if err != nil {
		return nil, meta.ObjectSchema{}, nil, err
	}
	if schema == nil || owner == nil {
		return nil, meta.ObjectSchema{}, nil, closed
	}
	guest := &auth.Context{UserID: owner.ID, Name: "Guest", Guest: true, Permissions: meta.PermissionSet{
		Objects: map[string]meta.ObjectPermission{schema.APIName: {Create: true}},
		Fields:  map[string]meta.FieldAccess{},
	}}
	return f, *schema, guest, nil
}

// publicQuestion is a question with its field's definition, worded as the
// form words it.
type publicQuestion struct {
	meta.FieldDef
	ShowWhen *string `json:"showWhen,omitempty"`
}

type publicSection struct {
	Label  *string          `json:"label,omitempty"`
	Fields []publicQuestion `json:"fields"`
}

type publicFormBody struct {
	Title       string          `json:"title"`
	Description *string         `json:"description,omitempty"`
	SubmitLabel *string         `json:"submitLabel,omitempty"`
	Sections    []publicSection `json:"sections"`
}

// publicForm is what the page needs to draw the form: the questions, never
// the hidden values or anything else about the object.
func (a *App) publicForm(r *http.Request) (any, error) {
	f, schema, _, err := a.openForm(r)
	if err != nil {
		return nil, err
	}
	body := publicFormBody{Title: f.Definition.Title, Description: f.Definition.Description,
		SubmitLabel: f.Definition.SubmitLabel, Sections: []publicSection{}}
	for _, section := range f.Definition.Sections {
		out := publicSection{Label: section.Label, Fields: []publicQuestion{}}
		for _, question := range section.Fields {
			field, ok := schema.Field(question.FieldAPIName)
			if !ok {
				continue
			}
			field.Unique, field.Indexed, field.Encrypted = false, false, false
			if question.Label != nil && *question.Label != "" {
				// Reworded, the field's own help may no longer fit.
				field.Label, field.HelpText = *question.Label, nil
			}
			if question.HelpText != nil && *question.HelpText != "" {
				field.HelpText = question.HelpText
			}
			field.Required = field.Required || question.Required
			out.Fields = append(out.Fields, publicQuestion{FieldDef: field, ShowWhen: question.ShowWhen})
		}
		body.Sections = append(body.Sections, out)
	}
	return body, nil
}

type submission struct {
	Values map[string]any `json:"values"`
	// Check is a bot check's answer, for a Guard.
	Check string `json:"check"`
}

// submitForm saves an entry as a new record, owned by the form's owner and
// logged as made by a guest.
func (a *App) submitForm(r *http.Request) (any, error) {
	if a.FormLimiter != nil && !a.FormLimiter.Allow(a.ClientIP(r)) {
		return nil, api.Fail(http.StatusTooManyRequests, "Too many entries from your address. Please try again later.")
	}
	f, schema, guest, err := a.openForm(r)
	if err != nil {
		return nil, err
	}
	var input submission
	if err := api.Decode(r, &input); err != nil {
		return nil, err
	}
	if a.FormGuard != nil {
		if err := a.FormGuard.Allow(r, *f, input.Check); err != nil {
			return nil, err
		}
	}
	data, err := forms.Entry(f.Definition, schema, input.Values)
	if err != nil {
		return nil, err
	}
	service := a.newRecordService(guest)
	err = service.Write(r.Context(), "form entry on "+schema.APIName, func(tx *sql.Tx) error {
		_, err := service.CreateIn(r.Context(), tx, schema, data, nil)
		return err
	})
	if err != nil {
		return nil, err
	}
	message := "Thank you. Your entry has been received."
	if f.Definition.SuccessMessage != nil && strings.TrimSpace(*f.Definition.SuccessMessage) != "" {
		message = *f.Definition.SuccessMessage
	}
	return map[string]string{"message": message}, nil
}

package app

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// The objects an email is logged on. They come with every install, but an
// administrator can change them, so each field is used only if it is there.
const (
	interactionObject = "interaction"
	personObject      = "person"
)

// LogEmailInteraction records a sent email as an Interaction on the person
// it went to: the person it was sent from, or else the person with the
// recipient's address. An email sent from another record, such as a group,
// is linked to that record too. Logging never fails the email: a problem is
// only written to the server log.
func (a *App) LogEmailInteraction(ctx context.Context, m email.Message) {
	if err := a.logEmailInteraction(ctx, m); err != nil {
		a.Log.Warn("email sent but not logged as an interaction", "message", m.ID, "to", m.ToAddress, "error", err)
	}
}

func (a *App) logEmailInteraction(ctx context.Context, m email.Message) error {
	// About someone's own account, not the organization's work with them.
	if m.Kind != "" {
		return nil
	}
	owner, err := a.emailOwner(ctx, m)
	if err != nil {
		return err
	}
	// It is written as its owner, so the record's history names them.
	service := a.newRecordService(&auth.Context{UserID: *owner, IsAdmin: true, Name: "Email"})
	schemas, err := service.Schemas(ctx)
	if err != nil {
		return err
	}
	interaction, ok := schemas[interactionObject]
	if !ok {
		return nil
	}
	data := meta.Data{}
	// Sent from a record: link it where the Interaction has a lookup to its
	// object.
	if m.ObjectAPIName != nil && m.RecordID != nil {
		if field, ok := lookupTo(interaction, *m.ObjectAPIName); ok {
			data[field] = *m.RecordID
		}
	}
	personField, hasPerson := lookupTo(interaction, personObject)
	if hasPerson && data[personField] == nil {
		if person, ok := schemas[personObject]; ok {
			// The first To who is a person here; copies are by the way.
			for _, address := range m.To() {
				id, err := a.personWithAddress(ctx, person, address)
				if err != nil {
					return err
				}
				if id != "" {
					data[personField] = id
					break
				}
			}
		}
	}
	if len(data) == 0 {
		// Nobody here to log it on.
		return nil
	}
	sent := time.Now()
	if m.SentAt != nil {
		sent = *m.SentAt
	}
	set := func(name string, value any) {
		if _, ok := interaction.Field(name); ok {
			data[name] = value
		}
	}
	set("subject", truncate(m.Subject, 255))
	set("type", "email")
	set("interactionDate", sent.Local().Format(meta.DateLayout))
	sentTo := "To " + m.ToAddress
	if len(m.Cc) > 0 {
		sentTo += "\nCc " + email.JoinAddresses(m.Cc)
	}
	set("summary", sentTo+"\n\n"+m.Body)
	_, err = service.Create(ctx, interaction, data, nil)
	return err
}

// lookupTo is the first lookup field on schema that points to target.
func lookupTo(schema meta.ObjectSchema, target string) (string, bool) {
	for _, field := range schema.ReferenceFields() {
		if field.ReferenceTo != nil && *field.ReferenceTo == target {
			return field.APIName, true
		}
	}
	return "", false
}

// personWithAddress is the person whose email field holds the address,
// ignoring case, or "" if none. Encrypted fields cannot be searched and are
// skipped. If several people share it, the one added first is used.
func (a *App) personWithAddress(ctx context.Context, person meta.ObjectSchema, address string) (string, error) {
	query := records.Query{Schema: person, Dialect: records.Dialect{Flavor: a.DB.Flavor}}
	for _, field := range person.Fields {
		if field.Type != meta.TypeEmail || field.Encrypted {
			continue
		}
		value := must.Get(query.Expression(field.APIName)) // a saved field
		var id db.NullID
		err := sqlq.Q("SELECT id FROM records WHERE object_api_name = ", sqlq.Arg(person.APIName),
			" AND deleted_at IS NULL AND LOWER(", value, ") = ", sqlq.Arg(strings.ToLower(strings.TrimSpace(address))),
			" ORDER BY created_at LIMIT 1").QueryRow(ctx, a.DB.Read).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return "", err
		}
		return id.ID, nil
	}
	return "", nil
}

// emailOwner owns the Interaction: whoever sent the email, or for a form's
// confirmation the person who made the form, or else the first
// administrator.
func (a *App) emailOwner(ctx context.Context, m email.Message) (*string, error) {
	if m.CreatedBy != nil {
		return m.CreatedBy, nil
	}
	var id db.NullID
	if m.FormID != nil {
		err := a.DB.Read.QueryRowContext(ctx, `SELECT created_by FROM forms WHERE id = $1`, a.DB.ID(*m.FormID)).Scan(&id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if id.ID != "" {
			return &id.ID, nil
		}
	}
	err := a.DB.Read.QueryRowContext(ctx, `SELECT id FROM users WHERE is_admin = $1 AND is_active = $1 ORDER BY created_at LIMIT 1`,
		true).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("no administrator to own it")
	}
	return &id.ID, err
}

func truncate(text string, n int) string {
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	return string(runes[:n])
}

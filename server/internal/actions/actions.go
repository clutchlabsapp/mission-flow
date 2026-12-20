// Package actions tracks work a plugin starts with an outside service and
// that finishes later, such as a payment. Each action keeps what
// MissionFlow asked for, the account it went to, each step, and what the
// service says happened. A service's word counts only when MissionFlow asks
// the service itself: a webhook just says when to ask.
package actions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// Status is where an action is.
type Status string

const (
	// Created is saved, before the service has heard of it.
	Created Status = "created"
	// Pending is waiting on the service or the person, such as a payer
	// still on the checkout page.
	Pending   Status = "pending"
	Completed Status = "completed"
	Failed    Status = "failed"
	Cancelled Status = "cancelled"
	// Expired waited too long.
	Expired Status = "expired"
	// Mismatch is the service reporting something other than what
	// MissionFlow asked for, such as a different amount, or the connection
	// now pointing at another account. Someone has to look at it.
	Mismatch Status = "mismatch"
	Refunded Status = "refunded"
)

// moves are the changes each status allows.
var moves = map[Status][]Status{
	Created:   {Pending, Failed, Cancelled},
	Pending:   {Completed, Failed, Cancelled, Expired, Mismatch, Refunded},
	Completed: {Refunded},
}

// Open is an action still waiting on the service.
func (s Status) Open() bool { return s == Created || s == Pending }

// CanMove says whether an action can go from one status to another.
func CanMove(from, to Status) bool { return slices.Contains(moves[from], to) }

// ErrMoved is an action that changed while it was being worked on, such
// as by a webhook and the scheduled check at once. Read it again.
var ErrMoved = errors.New("the action changed while it was being worked on")

// ErrBadMove is a change its status doesn't allow.
var ErrBadMove = errors.New("the action can't make that change")

// Step is one thing that happened to an action.
type Step struct {
	At     time.Time `json:"at"`
	Status Status    `json:"status"`
	Note   string    `json:"note,omitempty"`
	// By is who or what made the step: a user's id, "check", or "webhook".
	By string `json:"by,omitempty"`
}

// maxSteps keeps an action's history bounded.
const maxSteps = 50

// Action is one piece of outside work.
type Action struct {
	ID           string `json:"id"`
	PluginID     string `json:"pluginId"`
	ConnectionID string `json:"connectionId"`
	// AccountID is the account the connection pointed at when it started.
	AccountID  string         `json:"accountId"`
	Kind       string         `json:"kind"`
	Status     Status         `json:"status"`
	ExternalID string         `json:"externalId,omitempty"`
	Expected   map[string]any `json:"expected"`
	Actual     map[string]any `json:"actual,omitempty"`
	FormID     string         `json:"formId,omitempty"`
	EntryID    string         `json:"entryId,omitempty"`
	// FormVersion is the form as it was, so a later edit can't change what
	// was asked for.
	FormVersion string `json:"formVersion,omitempty"`
	// Code is a fingerprint of the plugin's code that started it.
	Code        string     `json:"code"`
	RedirectURL string     `json:"redirectUrl,omitempty"`
	Steps       []Step     `json:"steps"`
	Version     int        `json:"-"`
	Error       string     `json:"error,omitempty"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// Store reads and writes actions.
type Store struct {
	DB *db.DB
	// OnChange, if set, hears of each change of status after it is saved.
	OnChange func(ctx context.Context, a Action)
	// Now is the clock, for tests.
	Now func() time.Time
}

func (s Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

const columns = `id, plugin_id, connection_id, account_id, kind, status, external_id, expected, actual, form_id,
	entry_id, form_version, code, redirect_url, steps, error, expires_at, version, created_at, updated_at`

func scan(scan func(...any) error) (*Action, error) {
	var (
		a                                      Action
		id, formID, entryID                    db.NullID
		external, version, redirect, errorText sql.NullString
		expected, actual, steps                []byte
		expires                                db.NullTime
		created, updated                       db.NullTime
	)
	if err := scan(&id, &a.PluginID, &a.ConnectionID, &a.AccountID, &a.Kind, &a.Status, &external, &expected, &actual,
		&formID, &entryID, &version, &a.Code, &redirect, &steps, &errorText, &expires, &a.Version, &created, &updated); err != nil {
		return nil, err
	}
	a.ID, a.FormID, a.EntryID = id.ID, formID.ID, entryID.ID
	a.ExternalID, a.FormVersion, a.RedirectURL, a.Error = external.String, version.String, redirect.String, errorText.String
	a.ExpiresAt, a.CreatedAt, a.UpdatedAt = expires.Ptr(), created.Time, updated.Time
	if err := json.Unmarshal(expected, &a.Expected); err != nil {
		return nil, err
	}
	if len(actual) > 0 {
		if err := json.Unmarshal(actual, &a.Actual); err != nil {
			return nil, err
		}
	}
	if err := json.Unmarshal(steps, &a.Steps); err != nil {
		return nil, err
	}
	return &a, nil
}

// Create saves a new action as created. It takes the id it is given, so
// return addresses can name it first.
func (s Store) Create(ctx context.Context, a *Action) error {
	if a.ID == "" {
		a.ID = db.NewID()
	}
	now := s.now()
	a.Status, a.CreatedAt, a.UpdatedAt, a.Version = Created, now, now, 1
	a.Steps = []Step{{At: now, Status: Created}}
	expected, err := json.Marshal(a.Expected)
	if err != nil {
		return err
	}
	steps, err := json.Marshal(a.Steps)
	if err != nil {
		return err
	}
	var expires any
	if a.ExpiresAt != nil {
		expires = s.DB.Time(*a.ExpiresAt)
	}
	_, err = s.DB.Write.ExecContext(ctx, `INSERT INTO plugin_actions (id, plugin_id, connection_id, account_id, kind,
		status, expected, form_id, entry_id, form_version, code, steps, expires_at, version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, 1, $14, $14)`,
		s.DB.ID(a.ID), a.PluginID, a.ConnectionID, a.AccountID, a.Kind, string(a.Status), string(expected),
		nullID(s.DB, a.FormID), nullID(s.DB, a.EntryID), nullText(a.FormVersion), a.Code, string(steps), expires,
		s.DB.Time(now))
	return err
}

func nullID(d *db.DB, id string) any {
	if id == "" {
		return nil
	}
	return d.ID(id)
}

func nullText(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// Get is one action, or nil.
func (s Store) Get(ctx context.Context, id string) (*Action, error) {
	a, err := scan(s.DB.Read.QueryRowContext(ctx, `SELECT `+columns+` FROM plugin_actions WHERE id = $1`,
		s.DB.ID(id)).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

func (s Store) list(ctx context.Context, where string, args ...any) ([]Action, error) {
	rows, err := s.DB.Read.QueryContext(ctx, `SELECT `+columns+` FROM plugin_actions WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Action{}
	for rows.Next() {
		a, err := scan(rows.Scan)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

// ByExternal is the plugin's actions with the service's id.
func (s Store) ByExternal(ctx context.Context, pluginID, connectionID, externalID string) ([]Action, error) {
	return s.list(ctx, `plugin_id = $1 AND connection_id = $2 AND external_id = $3 ORDER BY created_at`,
		pluginID, connectionID, externalID)
}

// ForEntry is a form entry's actions, newest first.
func (s Store) ForEntry(ctx context.Context, entryID string) ([]Action, error) {
	return s.list(ctx, `entry_id = $1 ORDER BY created_at DESC`, s.DB.ID(entryID))
}

// Due is open actions to ask the service about again: those not touched
// in two minutes, or in fifteen once they are an hour old.
func (s Store) Due(ctx context.Context, limit int) ([]Action, error) {
	now := s.now()
	return s.list(ctx, `status IN ($1, $2) AND updated_at < $3 AND (created_at > $4 OR updated_at < $5)
		ORDER BY updated_at LIMIT $6`, string(Created), string(Pending), s.DB.Time(now.Add(-2*time.Minute)),
		s.DB.Time(now.Add(-time.Hour)), s.DB.Time(now.Add(-15*time.Minute)), limit)
}

// Change is a move to a new status, or a note on the same one.
type Change struct {
	To          Status
	ExternalID  string
	RedirectURL string
	Actual      map[string]any
	Error       string
	Note        string
	By          string
}

// Move saves a change to the action, if no one else changed it first. A
// change to the same status only adds a step when it has a note, and
// otherwise just marks the action checked.
func (s Store) Move(ctx context.Context, a *Action, c Change) error {
	if c.To != a.Status && !CanMove(a.Status, c.To) {
		return ErrBadMove
	}
	next := *a
	now := s.now()
	next.Status, next.UpdatedAt, next.Version = c.To, now, a.Version+1
	if c.ExternalID != "" {
		next.ExternalID = c.ExternalID
	}
	if c.RedirectURL != "" {
		next.RedirectURL = c.RedirectURL
	}
	if c.Actual != nil {
		next.Actual = c.Actual
	}
	if c.Error != "" {
		next.Error = c.Error
	}
	if c.To != a.Status || c.Note != "" {
		next.Steps = append(slices.Clone(a.Steps), Step{At: now, Status: c.To, Note: c.Note, By: c.By})
		if len(next.Steps) > maxSteps {
			next.Steps = append(next.Steps[:1:1], next.Steps[len(next.Steps)-maxSteps+1:]...)
		}
	}
	steps, err := json.Marshal(next.Steps)
	if err != nil {
		return err
	}
	var actual any
	if next.Actual != nil {
		raw, err := json.Marshal(next.Actual)
		if err != nil {
			return err
		}
		actual = string(raw)
	}
	result, err := s.DB.Write.ExecContext(ctx, `UPDATE plugin_actions SET status = $1, external_id = $2,
		redirect_url = $3, actual = $4, error = $5, steps = $6, updated_at = $7,
		version = $8 WHERE id = $9 AND version = $10`,
		string(next.Status), nullText(next.ExternalID), nullText(next.RedirectURL), actual, nullText(next.Error),
		string(steps), s.DB.Time(now), next.Version, s.DB.ID(a.ID), a.Version)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return errors.Join(ErrMoved, err)
	}
	moved := next.Status != a.Status
	*a = next
	if moved && s.OnChange != nil {
		s.OnChange(ctx, *a)
	}
	return nil
}

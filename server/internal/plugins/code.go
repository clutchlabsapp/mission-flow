package plugins

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// UserEmail is the address of the user a plugin acts as. The .invalid
// domain can never receive mail.
func UserEmail(pluginID string) string { return pluginID + store.PluginUserDomain }

// EventCursorKey is where a plugin's place in the event log is kept.
const EventCursorKey = "events.cursor"

// noPassword is a password hash no password matches, so a plugin's user
// can never sign in.
const noPassword = "!plugin"

// pluginUser is the id of the user the plugin acts as, made the first time.
// It is of the plugin kind and locked: inactive, not an admin, with no
// password, so it cannot sign in, hold a token or own records people
// assign, and the plugin's access comes from its manifest alone. A person's
// account that happens to have the plugin's address is never taken over.
func pluginUser(ctx context.Context, q sqlq.Querier, d *db.DB, m Manifest) (string, error) {
	var id db.NullID
	var kind string
	err := q.QueryRowContext(ctx, `SELECT id, kind FROM users WHERE email = $1`, UserEmail(m.ID)).Scan(&id, &kind)
	if err == nil {
		if kind != store.UserKindPlugin {
			return "", api.BadRequest("A person's account already uses %s, so this plugin cannot have its user. "+
				"Deactivate that account or change its address first", UserEmail(m.ID))
		}
		_, err = q.ExecContext(ctx, `UPDATE users SET name = $1, password_hash = $2, is_admin = $3, is_active = $4,
			profile_id = NULL, updated_at = $5 WHERE id = $6`,
			m.Name+" (plugin)", noPassword, false, false, d.Time(time.Now()), d.ID(id.ID))
		return id.ID, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	created := db.NewID()
	now := d.Time(time.Now())
	_, err = q.ExecContext(ctx, `INSERT INTO users (id, email, password_hash, name, is_admin, is_active, kind, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)`,
		d.ID(created), UserEmail(m.ID), noPassword, m.Name+" (plugin)", false, false, store.UserKindPlugin, now)
	return created, err
}

// saveCode keeps a plugin's built code and sources, replacing any before.
// A plugin with no logic keeps no code. An update goes on through the changes
// where the release before left off, so none is missed.
func (i Installer) saveCode(ctx context.Context, m Manifest, code Code, update bool) error {
	tx, err := i.DB.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE plugins SET logic = NULL, sources = NULL, user_id = NULL WHERE plugin_id = $1`, m.ID); err != nil {
		return err
	}
	if m.Logic != nil {
		userID, err := pluginUser(ctx, tx, i.DB, m)
		if err != nil {
			return err
		}
		sources := must.Get(json.Marshal(code.Sources))
		now := i.DB.Time(time.Now())
		if _, err := tx.ExecContext(ctx, `UPDATE plugins SET logic = $1, sources = $2, user_id = $3, updated_at = $4 WHERE plugin_id = $5`,
			code.Logic, string(sources), i.DB.ID(userID), now, m.ID); err != nil {
			return err
		}
		var places int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM plugin_state WHERE plugin_id = $1 AND key = $2`,
			m.ID, EventCursorKey).Scan(&places); err != nil {
			return err
		}
		// Events reach the plugin from the moment it is installed: not
		// every change kept before, nor those while it was hidden.
		if !update || places == 0 {
			if err := i.startEvents(ctx, tx, m.ID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// startEvents points a plugin's events at the latest change, so it hears
// only of changes from now on.
func (i Installer) startEvents(ctx context.Context, tx *db.Tx, pluginID string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM plugin_state WHERE plugin_id = $1 AND key = $2`, pluginID, EventCursorKey); err != nil {
		return err
	}
	var cursor int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) FROM events`).Scan(&cursor); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO plugin_state (id, plugin_id, key, value, updated_at)
		VALUES ($1, $2, $3, $4, $5)`, i.DB.ID(db.NewID()), pluginID, EventCursorKey, strconv.FormatInt(cursor, 10),
		i.DB.Time(time.Now()))
	return err
}

// forget drops what a plugin's logic kept: its logs and saved state. Its
// code goes with its row in plugins. Its user stays, so changes it made
// still name it.
func (i Installer) forget(ctx context.Context, pluginID string) error {
	for _, table := range []string{"plugin_logs", "plugin_state", "webhook_calls", "user_sign_ins"} {
		if _, err := i.DB.Write.ExecContext(ctx, `DELETE FROM `+table+` WHERE plugin_id = $1`, pluginID); err != nil {
			return err
		}
	}
	return nil
}

// EndpointKeys starts the plugin_state keys that say which endpoints an
// administrator turned on. Plugin code cannot reach them.
const EndpointKeys = "endpoints."

// Loaded is an installed plugin's code, ready to run.
type Loaded struct {
	Manifest Manifest
	Logic    string
	// Objects are the objects it added.
	Objects []string
	// UserID is who it acts as.
	UserID string
	// Enabled is turned on. A plugin that is off only checks keys for its
	// connections.
	Enabled bool
	// Readable, Writable and Deletable are the objects, not its own, an
	// administrator lets it read, change or delete records in, whatever its
	// manifest asks for.
	Readable  []string
	Writable  []string
	Deletable []string
}

// loadQuery reads the installed plugins that have code, on or off.
const loadQuery = `SELECT p.manifest, p.objects, p.logic, p.user_id, p.is_enabled FROM plugins p
	WHERE p.logic IS NOT NULL AND p.is_active = $1`

func scanLoaded(scan db.Scan) (*Loaded, error) {
	var (
		manifest, objects []byte
		logic             sql.NullString
		userID            db.NullID
		enabled           bool
	)
	if err := scan(&manifest, &objects, &logic, &userID, &enabled); err != nil {
		return nil, err
	}
	loaded := &Loaded{Logic: logic.String, UserID: userID.ID, Enabled: enabled}
	if err := json.Unmarshal(manifest, &loaded.Manifest); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(objects, &loaded.Objects); err != nil {
		return nil, err
	}
	if loaded.Logic == "" || loaded.UserID == "" || loaded.Manifest.Logic == nil {
		return nil, nil
	}
	return loaded, nil
}

// LoadCode is the code of an installed plugin with logic, or nil.
func (i Installer) LoadCode(ctx context.Context, pluginID string) (*Loaded, error) {
	found, err := i.loadCode(ctx, ` AND p.plugin_id = $2`, pluginID)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return found[0], nil
}

// ActiveCode is every installed plugin with logic, on or off, by id.
func (i Installer) ActiveCode(ctx context.Context) ([]*Loaded, error) {
	return i.loadCode(ctx, ` ORDER BY p.plugin_id`)
}

// loadCode is loadQuery narrowed or sorted by rest, whose values start at $2,
// without the plugins that turn out to have no code to run.
func (i Installer) loadCode(ctx context.Context, rest string, args ...any) ([]*Loaded, error) {
	all, err := db.List(ctx, i.DB.Read, scanLoaded, loadQuery+rest, append([]any{true}, args...)...)
	if err != nil {
		return nil, err
	}
	all = slices.DeleteFunc(all, func(loaded *Loaded) bool { return loaded == nil })
	return all, i.withAccess(ctx, all)
}

// Sources are the files an installed plugin's code was built from.
func (i Installer) Sources(ctx context.Context, pluginID string) (map[string]string, error) {
	var raw []byte
	err := i.DB.Read.QueryRowContext(ctx, `SELECT sources FROM plugins WHERE plugin_id = $1`, pluginID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && raw == nil) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	sources := map[string]string{}
	return sources, json.Unmarshal(raw, &sources)
}

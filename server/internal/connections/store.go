// Package connections keeps the keys plugins reach outside services with,
// such as a payment processor's, and adds them to the plugins' requests.
// The keys are sealed with the encryption key and never handed to a
// plugin's code. Each connection remembers the account its keys belong to,
// so keys for another account can't be swapped in unnoticed.
package connections

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// Connection is one plugin connection's saved keys and settings.
type Connection struct {
	ID           string `json:"id"`
	PluginID     string `json:"pluginId"`
	ConnectionID string `json:"connectionId"`
	// Settings are the values that aren't secret.
	Settings map[string]string `json:"settings"`
	// SecretsSet are the secret fields that have a value; the values never
	// leave the server.
	SecretsSet  []string   `json:"secretsSet"`
	AccountID   string     `json:"accountId"`
	AccountName string     `json:"accountName"`
	UpdatedBy   *string    `json:"updatedBy,omitempty"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
	UpdatedAt   *time.Time `json:"updatedAt,omitempty"`

	secrets      map[string]string
	webhookToken string
}

// secret is a secret value, for adding to requests. Only this package
// reads them.
func (c *Connection) secret(key string) string { return c.secrets[key] }

// WebhookToken is the secret part of the connection's webhook address.
func (c *Connection) WebhookToken() string { return c.webhookToken }

// sealObject and the field name bind the sealed keys to their connection,
// so they can't be copied onto another.
const sealObject = "_connection"

// webhookObject does the same for the secret in their webhook address.
const webhookObject = "_webhook"

func sealField(pluginID, connectionID string) string { return pluginID + "." + connectionID }

// Store reads and writes connections.
type Store struct {
	DB     *db.DB
	Cipher *cipher.Cipher
}

const columns = `id, plugin_id, connection_id, settings, secrets, account_id, account_name, webhook_token,
	updated_by, created_at, updated_at`

func (s Store) scan(scan db.Scan) (Connection, error) {
	var (
		c                Connection
		id               db.NullID
		settings         []byte
		sealed           string
		name             sql.NullString
		updatedBy        db.NullID
		created, updated db.NullTime
	)
	if err := scan(&id, &c.PluginID, &c.ConnectionID, &settings, &sealed, &c.AccountID, &name, &c.webhookToken,
		&updatedBy, &created, &updated); err != nil {
		return c, err
	}
	c.ID, c.AccountName = id.ID, name.String
	if updatedBy.Valid {
		c.UpdatedBy = &updatedBy.ID
	}
	c.CreatedAt, c.UpdatedAt = &created.Time, &updated.Time
	if err := json.Unmarshal(settings, &c.Settings); err != nil {
		return c, err
	}
	c.webhookToken = s.openToken(&c, c.webhookToken)
	c.secrets = map[string]string{}
	if opened, ok := s.Cipher.Open(sealed, sealObject, sealField(c.PluginID, c.ConnectionID)).(map[string]any); ok {
		for key, value := range opened {
			if text, ok := value.(string); ok {
				c.secrets[key] = text
			}
		}
	}
	for key, value := range c.secrets {
		if value != "" {
			c.SecretsSet = append(c.SecretsSet, key)
		}
	}
	slices.Sort(c.SecretsSet)
	return c, nil
}

// openToken is a webhook token as it was made. One that can't be opened is
// empty, never what is stored: that must not work as the token.
func (s Store) openToken(c *Connection, stored string) string {
	token, _ := s.Cipher.Open(stored, webhookObject, sealField(c.PluginID, c.ConnectionID)).(string)
	if cipher.KeyID(token) != "" {
		return ""
	}
	return token
}

// SealWebhooks seals the webhook tokens saved before they were sealed. Their
// addresses stay the same.
func (s Store) SealWebhooks(ctx context.Context) error {
	if !s.Cipher.IsConfigured() {
		return nil
	}
	return s.DB.InTx(ctx, func(d *db.DB) error {
		rows, err := db.List(ctx, d.Read, scanSealed, sealedQuery)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if cipher.KeyID(r.webhook) != "" {
				continue
			}
			sealed := must.Get(s.Cipher.Seal(r.webhook, webhookObject, sealField(r.plugin, r.connection)))
			if _, err := d.Write.ExecContext(ctx, `UPDATE plugin_connections SET webhook_token = $1 WHERE id = $2`,
				sealed, d.ID(r.id)); err != nil {
				return err
			}
		}
		return nil
	})
}

// SystemPlugin is the plugin id MissionFlow's own connections are kept
// under: its single sign-on providers. No plugin can have it, since plugin
// ids start with a letter, and no plugin's code or webhook can use them.
const SystemPlugin = "_sso"

// Find is a plugin's saved connection, or nil.
func (s Store) Find(ctx context.Context, pluginID, connectionID string) (*Connection, error) {
	return db.One(ctx, s.DB.Read, s.scan, `SELECT `+columns+` FROM plugin_connections
		WHERE plugin_id = $1 AND connection_id = $2`, pluginID, connectionID)
}

// List is a plugin's saved connections.
func (s Store) List(ctx context.Context, pluginID string) ([]Connection, error) {
	return db.List(ctx, s.DB.Read, s.scan, `SELECT `+columns+` FROM plugin_connections WHERE plugin_id = $1
		ORDER BY connection_id`, pluginID)
}

// ErrNeedsKey is saving keys on a server with no encryption key.
var ErrNeedsKey = api.Fail(http.StatusConflict,
	"Connections keep their keys encrypted, so the server's ENCRYPTION_KEY must be set first. Ask whoever runs the server")

// Candidate is keys an administrator typed, filled in from the saved ones
// where a secret was left blank, and checked against the connection's
// fields. It isn't saved until the plugin has read its account.
func Candidate(def plugins.Connection, pluginID string, saved *Connection, input map[string]string) (*Connection, error) {
	c := &Connection{PluginID: pluginID, ConnectionID: def.ID, Settings: map[string]string{}, secrets: map[string]string{}}
	if saved != nil {
		c.ID, c.AccountID, c.AccountName, c.webhookToken = saved.ID, saved.AccountID, saved.AccountName, saved.webhookToken
	}
	for _, f := range def.Fields {
		raw, sent := input[f.Key]
		value := strings.TrimSpace(raw)
		// A secret left blank keeps the saved one; so does a setting not sent.
		if saved != nil && (!sent || (f.Secret && value == "")) {
			if f.Secret {
				value = saved.secrets[f.Key]
			} else {
				value = saved.Settings[f.Key]
			}
		}
		switch {
		case value == "" && f.Optional:
			continue
		case value == "":
			return nil, api.Fail(http.StatusBadRequest, f.Label+" is required")
		case len(value) > 4000:
			return nil, api.Fail(http.StatusBadRequest, f.Label+" is too long")
		case len(f.Options) > 0 && !slices.Contains(f.Options, value):
			return nil, api.BadRequest("%s must be one of %s", f.Label, strings.Join(f.Options, ", "))
		}
		if f.Secret {
			c.secrets[f.Key] = value
			c.SecretsSet = append(c.SecretsSet, f.Key)
		} else {
			c.Settings[f.Key] = value
		}
	}
	for key := range input {
		if !slices.ContainsFunc(def.Fields, func(f plugins.ConnectionField) bool { return f.Key == key }) {
			return nil, api.Fail(http.StatusBadRequest, "The connection has no field '"+key+"'")
		}
	}
	slices.Sort(c.SecretsSet)
	// A value that goes in an address is refused now, not on first use.
	if _, err := plugins.FillBlanks(def.Auth.TokenURL, c.Settings); err != nil {
		return nil, err
	}
	if err := CheckKeys(def, c); err != nil {
		return nil, api.Fail(http.StatusBadRequest, err.Error())
	}
	return c, nil
}

// SameKeys is whether a candidate has the saved keys and settings, so
// saving it changes nothing that matters.
func SameKeys(a, b *Connection) bool {
	if a == nil || b == nil {
		return false
	}
	return maps(a.Settings, b.Settings) && maps(a.secrets, b.secrets)
}

func maps(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if b[key] != value {
			return false
		}
	}
	return true
}

// Save writes a connection's keys, sealed, and the account they belong to.
func (s Store) Save(ctx context.Context, c *Connection, by string) error {
	if !s.Cipher.IsConfigured() {
		return ErrNeedsKey
	}
	sealed := must.Get(s.Cipher.Seal(c.secrets, sealObject, sealField(c.PluginID, c.ConnectionID)))
	settings := must.Get(json.Marshal(c.Settings))
	if c.webhookToken == "" {
		c.webhookToken = newToken()
	}
	now := time.Now()
	c.UpdatedBy, c.UpdatedAt = &by, &now
	if c.ID == "" {
		c.ID, c.CreatedAt = db.NewID(), &now
		webhook := must.Get(s.Cipher.Seal(c.webhookToken, webhookObject, sealField(c.PluginID, c.ConnectionID)))
		_, err := s.DB.Write.ExecContext(ctx, `INSERT INTO plugin_connections (`+columns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)`,
			s.DB.ID(c.ID), c.PluginID, c.ConnectionID, string(settings), sealed, c.AccountID, c.AccountName,
			webhook, s.DB.ID(by), s.DB.Time(now))
		return err
	}
	_, err := s.DB.Write.ExecContext(ctx, `UPDATE plugin_connections SET settings = $1, secrets = $2, account_id = $3,
		account_name = $4, updated_by = $5, updated_at = $6 WHERE id = $7`,
		string(settings), sealed, c.AccountID, c.AccountName, s.DB.ID(by), s.DB.Time(now), s.DB.ID(c.ID))
	return err
}

// ReplaceWebhook gives the connection a new webhook address. Calls to the
// old one stop working at once.
func (s Store) ReplaceWebhook(ctx context.Context, c *Connection) error {
	token := newToken()
	sealed, err := s.Cipher.Seal(token, webhookObject, sealField(c.PluginID, c.ConnectionID))
	if err != nil {
		return err
	}
	_, err = s.DB.Write.ExecContext(ctx, `UPDATE plugin_connections SET webhook_token = $1 WHERE id = $2`, sealed, s.DB.ID(c.ID))
	if err == nil {
		c.webhookToken = token
	}
	return err
}

// Delete forgets a connection's keys.
func (s Store) Delete(ctx context.Context, pluginID, connectionID string) error {
	_, err := s.DB.Write.ExecContext(ctx, `DELETE FROM plugin_connections WHERE plugin_id = $1 AND connection_id = $2`,
		pluginID, connectionID)
	return err
}

// ByWebhook is the connection a webhook address names, or nil when the
// token is wrong.
func (s Store) ByWebhook(ctx context.Context, pluginID, connectionID, token string) (*Connection, error) {
	if pluginID == SystemPlugin {
		return nil, nil
	}
	c, err := s.Find(ctx, pluginID, connectionID)
	if err != nil || c == nil {
		return nil, err
	}
	if c.webhookToken == "" || subtle.ConstantTimeCompare([]byte(c.webhookToken), []byte(token)) != 1 {
		return nil, nil
	}
	return c, nil
}

func newToken() string {
	b := make([]byte, 24)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// KeySchemas stands saved connections in for encrypted fields, so startup
// demands the key once any exist.
func KeySchemas(ctx context.Context, d *db.DB) ([]meta.ObjectSchema, error) {
	var n int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM plugin_connections`).Scan(&n); err != nil || n == 0 {
		return nil, err
	}
	return []meta.ObjectSchema{{APIName: sealObject, Label: "Plugin connections", Fields: []meta.FieldDef{
		{APIName: "secrets", Label: "Keys", Type: meta.TypeText, Encrypted: true},
	}}}, nil
}

// sealedRow is what a connection keeps sealed, as it is stored.
type sealedRow struct {
	id, plugin, connection, secrets, webhook string
}

const sealedQuery = `SELECT id, plugin_id, connection_id, secrets, webhook_token FROM plugin_connections`

func scanSealed(scan db.Scan) (sealedRow, error) {
	var r sealedRow
	var id db.NullID
	err := scan(&id, &r.plugin, &r.connection, &r.secrets, &r.webhook)
	r.id = id.ID
	return r, err
}

// Rekey seals every connection's keys again under the current key, inside
// the caller's transaction, and counts the connections it rewrote.
func Rekey(ctx context.Context, tx *db.Tx, d *db.DB, c *cipher.Cipher) (int, error) {
	all, err := db.List(ctx, tx, scanSealed, sealedQuery)
	if err != nil {
		return 0, err
	}
	changed := 0
	for _, r := range all {
		if c.IsCurrent(r.secrets) && c.IsCurrent(r.webhook) {
			continue
		}
		field := sealField(r.plugin, r.connection)
		opened, webhook := c.Open(r.secrets, sealObject, field), c.Open(r.webhook, webhookObject, field)
		if _, ok := opened.(map[string]any); !ok || cipher.KeyID(webhook) != "" {
			return 0, fmt.Errorf("the keys of %s's %s connection can't be opened with either key", r.plugin, r.connection)
		}
		resealed, err := c.Seal(opened, sealObject, field)
		if err != nil {
			return 0, err
		}
		token, err := c.Seal(webhook, webhookObject, field)
		if err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE plugin_connections SET secrets = $1, webhook_token = $2 WHERE id = $3`,
			resealed, token, d.ID(r.id)); err != nil {
			return 0, err
		}
		changed++
	}
	return changed, nil
}

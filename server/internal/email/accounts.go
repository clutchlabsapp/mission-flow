// Package email sends mail through the accounts an organization already
// has: any SMTP server, Amazon SES, SendGrid, Office 365 or Gmail. Every
// message goes into an outbox first, and a worker sends it, so a slow or
// failing provider never holds up the person who sent it.
package email

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// Provider is the service an account sends through.
type Provider string

const (
	// SMTP is any mail server, signed in to with a user name and password.
	SMTP Provider = "smtp"
	// SES is Amazon SES's SMTP endpoint, with SMTP credentials from AWS.
	SES Provider = "ses"
	// SendGrid is Twilio SendGrid's SMTP endpoint, with an API key.
	SendGrid Provider = "sendgrid"
	// Office365 is Microsoft 365, signed in to with Microsoft.
	Office365 Provider = "office365"
	// Gmail is Gmail or Google Workspace, signed in to with Google.
	Gmail Provider = "gmail"
)

// Providers is every provider, in the order the admin screen offers them.
var Providers = []Provider{SMTP, Office365, Gmail, SES, SendGrid}

func (p *Provider) UnmarshalJSON(data []byte) error {
	return meta.DecodeEnum(data, p, Providers...)
}

// SignsIn is true for providers that send with a Microsoft or Google
// sign-in rather than a password.
func (p Provider) SignsIn() bool { return p == Office365 || p == Gmail }

// Security is how an SMTP connection is protected.
type Security string

const (
	// StartTLS connects in the clear and upgrades, usually on port 587.
	StartTLS Security = "starttls"
	// TLS is encrypted from the start, usually on port 465.
	TLS Security = "tls"
	// NoTLS is a plain connection, for a relay on the same network only.
	NoTLS Security = "none"
)

func (s *Security) UnmarshalJSON(data []byte) error {
	return meta.DecodeEnum(data, s, StartTLS, TLS, NoTLS)
}

// Settings are what a provider needs that is not secret. Each provider uses
// some of them: see Account.Connection.
type Settings struct {
	Host     string   `json:"host,omitempty"`
	Port     int      `json:"port,omitempty"`
	Security Security `json:"security,omitempty"`
	Username string   `json:"username,omitempty"`
	// Region is the AWS region an SES account sends from.
	Region string `json:"region,omitempty"`
	// ClientID is the app registered with Microsoft or Google, and TenantID
	// the Microsoft directory it belongs to.
	ClientID string `json:"clientId,omitempty"`
	TenantID string `json:"tenantId,omitempty"`
}

// Account is one address MissionFlow sends from. Secret and RefreshToken
// are plain in memory and sealed in the database.
type Account struct {
	ID          string
	Name        string
	FromAddress string
	FromName    string
	Provider    Provider
	Settings    Settings
	// Secret is the password, API key or app client secret.
	Secret string
	// RefreshToken is the Microsoft or Google sign-in, and ConnectedAs the
	// mailbox it signed in to.
	RefreshToken    string
	ConnectedAs     string
	AllowedProfiles []string
	// SendAsUsers lets people whose profile is in SendAsProfiles send as
	// themselves through the account, From their own sign-in address. The
	// account's mailbox must be allowed to send as them by its provider.
	SendAsUsers    bool
	SendAsProfiles []string
	IsActive       bool
	CreatedBy      *string
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
}

// MayUse is true when a user with this profile may send from the account.
// Administrators always may.
func (a Account) MayUse(isAdmin bool, profileID *string) bool {
	if isAdmin {
		return true
	}
	return a.IsActive && profileID != nil && slices.Contains(a.AllowedProfiles, *profileID)
}

// MaySendAsUser is true when a user with this profile may send as
// themselves through the account. Administrators may wherever it is on.
func (a Account) MaySendAsUser(isAdmin bool, profileID *string) bool {
	if !a.IsActive || !a.SendAsUsers {
		return false
	}
	return isAdmin || profileID != nil && slices.Contains(a.SendAsProfiles, *profileID)
}

// IsReady is true when the account has what it needs to send: a sign-in
// for Office 365 and Gmail, a key for SendGrid.
func (a Account) IsReady() bool {
	switch {
	case a.Provider.SignsIn():
		return a.RefreshToken != ""
	case a.Provider == SendGrid, a.Provider == SES:
		return a.Secret != ""
	}
	return a.Settings.Host != ""
}

// Connection is the SMTP server an account sends through.
type Connection struct {
	Host     string
	Port     int
	Security Security
	Username string
	// OAuth is true when the password is a Microsoft or Google access token.
	OAuth bool
}

// Connection is where and as whom the account signs in. Every provider takes
// SMTP; the hosted ones have fixed servers.
func (a Account) Connection() Connection {
	switch a.Provider {
	case Office365:
		return Connection{Host: "smtp.office365.com", Port: 587, Security: StartTLS, Username: a.mailbox(), OAuth: true}
	case Gmail:
		return Connection{Host: "smtp.gmail.com", Port: 587, Security: StartTLS, Username: a.mailbox(), OAuth: true}
	case SES:
		return Connection{Host: "email-smtp." + a.Settings.Region + ".amazonaws.com", Port: 587, Security: StartTLS,
			Username: a.Settings.Username}
	case SendGrid:
		return Connection{Host: "smtp.sendgrid.net", Port: 587, Security: StartTLS, Username: "apikey"}
	}
	c := Connection{Host: a.Settings.Host, Port: a.Settings.Port, Security: a.Settings.Security, Username: a.Settings.Username}
	if c.Security == "" {
		c.Security = StartTLS
	}
	if c.Port == 0 {
		c.Port = map[Security]int{StartTLS: 587, TLS: 465, NoTLS: 25}[c.Security]
	}
	return c
}

// mailbox is who a Microsoft or Google sign-in sends as: the account that
// signed in, which may differ from the address in From.
func (a Account) mailbox() string {
	if a.ConnectedAs != "" {
		return a.ConnectedAs
	}
	return a.FromAddress
}

// Check is the first problem with an account an admin is saving, or nil.
func (a Account) Check() error {
	fail := func(message string) error { return api.Fail(400, message) }
	switch {
	case strings.TrimSpace(a.Name) == "":
		return fail("Give the account a name")
	case !IsAddress(a.FromAddress):
		return fail("The from address is not an email address")
	case a.Provider == "":
		return fail("Choose a provider")
	case a.Provider == SMTP && a.Settings.Host == "":
		return fail("Enter the mail server's host name")
	case a.Settings.Port < 0 || a.Settings.Port > 65535:
		return fail("The port must be between 1 and 65535")
	case a.Provider == SES && (a.Settings.Region == "" || strings.ContainsAny(a.Settings.Region, "./: ")):
		return fail("Enter the AWS region, such as us-east-1")
	case a.Provider == SES && a.Settings.Username == "":
		return fail("Enter the SES SMTP user name")
	case a.Provider.SignsIn() && a.Settings.ClientID == "":
		return fail("Enter the app's client ID")
	}
	return nil
}

// IsAddress is true for one plain email address, without a display name.
func IsAddress(value string) bool {
	parsed, err := mail.ParseAddress(value)
	return err == nil && parsed.Address == value && parsed.Name == ""
}

// Sealing binds each secret to its column, so one cannot be moved to the
// other.
const (
	sealObject      = "_email"
	secretField     = "secret"
	refreshField    = "refreshToken"
	accountColumns  = `id, name, from_address, from_name, provider, settings, secret, refresh_token, connected_as, allowed_profiles, is_active, created_by, created_at, updated_at, send_as_users, send_as_profiles`
	selectAccountsQ = `SELECT ` + accountColumns + ` FROM email_accounts `
)

// Store reads and writes accounts, sealing and opening their secrets.
type Store struct {
	DB     *db.DB
	Cipher *cipher.Cipher
}

func (s Store) scan(scan db.Scan) (Account, error) {
	var (
		a                   Account
		id, createdBy       db.NullID
		fromName, connected sql.NullString
		secret, refresh     sql.NullString
		settings, profiles  []byte
		sendAs              []byte
		created, updated    db.NullTime
	)
	err := scan(&id, &a.Name, &a.FromAddress, &fromName, &a.Provider, &settings, &secret, &refresh, &connected,
		&profiles, &a.IsActive, &createdBy, &created, &updated, &a.SendAsUsers, &sendAs)
	if err != nil {
		return a, err
	}
	a.ID, a.CreatedBy, a.CreatedAt, a.UpdatedAt = id.ID, createdBy.Ptr(), created.Ptr(), updated.Ptr()
	a.FromName, a.ConnectedAs = fromName.String, connected.String
	a.Secret = s.open(secret.String, secretField)
	a.RefreshToken = s.open(refresh.String, refreshField)
	if err := json.Unmarshal(settings, &a.Settings); err != nil {
		return a, err
	}
	a.SendAsProfiles = []string{}
	if len(sendAs) > 0 {
		if err := json.Unmarshal(sendAs, &a.SendAsProfiles); err != nil {
			return a, err
		}
	}
	return a, json.Unmarshal(profiles, &a.AllowedProfiles)
}

// open is a sealed secret in the clear, or empty when it cannot be opened:
// an account whose secret is lost needs it entered again, not sent sealed.
func (s Store) open(value, field string) string {
	if value == "" {
		return ""
	}
	opened, ok := s.Cipher.Open(value, sealObject, field).(string)
	if !ok || cipher.KeyID(opened) != "" {
		return ""
	}
	return opened
}

func (s Store) seal(value, field string) (any, error) {
	if value == "" {
		return nil, nil
	}
	sealed, err := s.Cipher.Seal(value, sealObject, field)
	if errors.Is(err, cipher.ErrNoKey) {
		return nil, api.Fail(400, "Set ENCRYPTION_KEY on the server before saving email passwords, keys or sign-ins")
	}
	return sealed, err
}

// Accounts is every account, by name.
func (s Store) Accounts(ctx context.Context) ([]Account, error) {
	return db.List(ctx, s.DB.Read, s.scan, selectAccountsQ+`ORDER BY name`)
}

// Account finds an account. Nil if none.
func (s Store) Account(ctx context.Context, id string) (*Account, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	return db.One(ctx, s.DB.Read, s.scan, selectAccountsQ+`WHERE id = $1`, s.DB.ID(id))
}

// ErrNameTaken is a second account with a name already in use.
var ErrNameTaken = api.Fail(409, "An email account with that name already exists")

// Save creates an account, when it has no id, or replaces one.
func (s Store) Save(ctx context.Context, a *Account) error {
	if err := a.Check(); err != nil {
		return err
	}
	var clash int
	if err := s.DB.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM email_accounts WHERE name = $1 AND id <> $2`,
		a.Name, s.DB.ID(orNil(a.ID))).Scan(&clash); err != nil {
		return err
	}
	if clash > 0 {
		return ErrNameTaken
	}
	secret, err := s.seal(a.Secret, secretField)
	if err != nil {
		return err
	}
	refresh, err := s.seal(a.RefreshToken, refreshField)
	if err != nil {
		return err
	}
	settings := must.Get(json.Marshal(a.Settings))
	if a.AllowedProfiles == nil {
		a.AllowedProfiles = []string{}
	}
	profiles := must.Get(json.Marshal(a.AllowedProfiles))
	if a.SendAsProfiles == nil {
		a.SendAsProfiles = []string{}
	}
	sendAs := must.Get(json.Marshal(a.SendAsProfiles))
	now := time.Now()
	if a.ID == "" {
		a.ID, a.CreatedAt = db.NewID(), &now
		_, err = s.DB.Write.ExecContext(ctx, `INSERT INTO email_accounts (`+accountColumns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $13, $14, $15)`,
			s.DB.ID(a.ID), a.Name, a.FromAddress, nullable(a.FromName), string(a.Provider), string(settings), secret, refresh,
			nullable(a.ConnectedAs), string(profiles), a.IsActive, s.DB.OptionalID(a.CreatedBy), s.DB.Time(now),
			a.SendAsUsers, string(sendAs))
	} else {
		_, err = s.DB.Write.ExecContext(ctx, `UPDATE email_accounts SET name = $2, from_address = $3, from_name = $4,
			provider = $5, settings = $6, secret = $7, refresh_token = $8, connected_as = $9, allowed_profiles = $10,
			is_active = $11, updated_at = $12, send_as_users = $13, send_as_profiles = $14 WHERE id = $1`,
			s.DB.ID(a.ID), a.Name, a.FromAddress, nullable(a.FromName), string(a.Provider), string(settings), secret, refresh,
			nullable(a.ConnectedAs), string(profiles), a.IsActive, s.DB.Time(now), a.SendAsUsers, string(sendAs))
	}
	a.UpdatedAt = &now
	return err
}

// SaveSignIn keeps a new refresh token, which Microsoft hands out on each
// use; the old one stops working after a while.
func (s Store) SaveSignIn(ctx context.Context, id, refreshToken, connectedAs string) error {
	sealed, err := s.seal(refreshToken, refreshField)
	if err != nil {
		return err
	}
	_, err = s.DB.Write.ExecContext(ctx, `UPDATE email_accounts SET refresh_token = $2, connected_as = $3, updated_at = $4
		WHERE id = $1`, s.DB.ID(id), sealed, nullable(connectedAs), s.DB.Time(time.Now()))
	return err
}

// Delete removes an account. Messages sent from it keep their record.
func (s Store) Delete(ctx context.Context, id string) error {
	_, err := s.DB.Write.ExecContext(ctx, `DELETE FROM email_accounts WHERE id = $1`, s.DB.ID(id))
	return err
}

// KeySchemas stands the saved secrets in for encrypted fields, so startup
// refuses a missing or wrong key as it does for records.
func KeySchemas(ctx context.Context, d *db.DB) ([]meta.ObjectSchema, error) {
	var n int
	err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM email_accounts
		WHERE secret IS NOT NULL OR refresh_token IS NOT NULL`).Scan(&n)
	if err != nil || n == 0 {
		return nil, err
	}
	return []meta.ObjectSchema{{APIName: sealObject, Label: "Email accounts", Fields: []meta.FieldDef{
		{APIName: secretField, Label: "Passwords and sign-ins", Type: meta.TypeText, Encrypted: true},
	}}}, nil
}

// Rekey seals every secret again under the current key, inside the caller's
// transaction, and counts the accounts it rewrote.
func Rekey(ctx context.Context, tx *db.Tx, d *db.DB, c *cipher.Cipher) (int, error) {
	type sealed struct {
		id              string
		secret, refresh sql.NullString
	}
	accounts, err := db.List(ctx, tx, func(scan db.Scan) (sealed, error) {
		var row sealed
		var id db.NullID
		err := scan(&id, &row.secret, &row.refresh)
		row.id = id.ID
		return row, err
	}, `SELECT id, secret, refresh_token FROM email_accounts`)
	if err != nil {
		return 0, err
	}
	reseal := func(value sql.NullString, field string) (any, error) {
		if !value.Valid {
			return nil, nil
		}
		return c.Seal(c.Open(value.String, sealObject, field), sealObject, field)
	}
	current := func(value sql.NullString) bool { return !value.Valid || c.IsCurrent(value.String) }
	changed := 0
	for _, row := range accounts {
		if current(row.secret) && current(row.refresh) {
			continue
		}
		secret, err := reseal(row.secret, secretField)
		if err != nil {
			return 0, err
		}
		refresh, err := reseal(row.refresh, refreshField)
		if err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE email_accounts SET secret = $2, refresh_token = $3 WHERE id = $1`,
			d.ID(row.id), secret, refresh); err != nil {
			return 0, err
		}
		changed++
	}
	return changed, nil
}

func orNil(id string) string {
	if id == "" {
		return "00000000-0000-0000-0000-000000000000"
	}
	return id
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

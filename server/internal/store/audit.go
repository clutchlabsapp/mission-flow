package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
)

// Audit actions. Names are dotted so the admin screen can group them.
const (
	AuditSignIn       = "auth.signIn"
	AuditSignInFailed = "auth.signInFailed"
	AuditSignOut      = "auth.signOut"
	// Two-step sign-in.
	AuditMFAFailed          = "auth.mfaFailed"
	AuditMFAEnabled         = "auth.mfaEnabled"
	AuditMFADisabled        = "auth.mfaDisabled"
	AuditRecoveryCodeUsed   = "auth.recoveryCodeUsed"
	AuditRecoveryCodesReset = "auth.recoveryCodesRenewed"
	AuditMFAReset           = "user.mfaReset"
	// AuditResetRequested is a password reset asked for by email, and
	// AuditResetRefused one turned down, or a wrong code; the detail says why.
	AuditResetRequested = "auth.passwordResetRequested"
	AuditResetRefused   = "auth.passwordResetRefused"
	// AuditPasswordReset is a new password chosen with an emailed code or
	// link, AuditPasswordChanged one chosen in My account, and
	// AuditPasswordReplaced one made on the command line.
	AuditPasswordReset    = "auth.passwordReset"
	AuditPasswordChanged  = "auth.passwordChanged"
	AuditPasswordReplaced = "user.passwordReset"

	AuditObjectCreated = "object.created"
	AuditObjectUpdated = "object.updated"
	AuditObjectDeleted = "object.deleted"
	AuditLayoutSaved   = "layout.saved"

	AuditUserCreated    = "user.created"
	AuditUserUpdated    = "user.updated"
	AuditProfileCreated = "profile.created"
	AuditProfileUpdated = "profile.updated"
	AuditProfileDeleted = "profile.deleted"
	AuditGroupCreated   = "group.created"
	AuditGroupUpdated   = "group.updated"
	AuditGroupDeleted   = "group.deleted"

	AuditConnectionSaved   = "connection.saved"
	AuditConnectionDeleted = "connection.deleted"
	// AuditWebhookReplaced is a new address for a connection's webhook.
	AuditWebhookReplaced = "connection.addressReplaced"
	// AuditSignInConnected and AuditSignInDisconnected are someone adding or
	// dropping an outside account to sign in with, and AuditSignInSettings
	// whether signing in with one makes an account.
	AuditSignInConnected    = "signIn.connected"
	AuditSignInDisconnected = "signIn.disconnected"
	AuditSignInSettings     = "signIn.settings"
	// AuditFileLimitChanged is a new largest size for files.
	AuditFileLimitChanged = "fileLimit.changed"
	// AuditFileStoreChanged is a new place for records' files, or the
	// choice to encrypt them there.
	AuditFileStoreChanged = "fileStore.changed"
	// AuditPaymentRefunded is a payment given back from a form entry.
	AuditPaymentRefunded = "payment.refunded"
	AuditJobUpdated      = "job.updated"
	AuditJobRun          = "job.run"
	AuditTimeZoneChanged = "timeZone.changed"
	// AuditSiteAddressChanged is a new address for the links in emails.
	AuditSiteAddressChanged = "siteAddress.changed"

	AuditDataImported = "data.imported"

	AuditFormCreated = "form.created"
	AuditFormUpdated = "form.updated"
	AuditFormDeleted = "form.deleted"
	// AuditFormEntryDeleted is an entry erased; nothing keeps a copy.
	AuditFormEntryDeleted = "form.entryDeleted"

	AuditHomePageCreated = "homePage.created"
	AuditHomePageUpdated = "homePage.updated"
	AuditHomePageDeleted = "homePage.deleted"
	AuditSidebarCreated  = "sidebar.created"
	AuditSidebarUpdated  = "sidebar.updated"
	AuditSidebarDeleted  = "sidebar.deleted"

	AuditHelpCreated  = "help.created"
	AuditHelpUpdated  = "help.updated"
	AuditHelpMoved    = "help.moved"
	AuditHelpReset    = "help.reset"
	AuditHelpDeleted  = "help.deleted"
	AuditHelpImageAdd = "help.imageUploaded"

	AuditRecordRestored = "record.restored"
	// AuditRecordPurged is the one delete nothing can undo.
	AuditRecordPurged = "record.purged"

	AuditFileAttached = "file.attached"
	AuditFileDetached = "file.detached"

	AuditTokenCreated = "token.created"
	AuditTokenUpdated = "token.updated"
	AuditTokenRevoked = "token.revoked"

	AuditEmailAccountCreated = "emailAccount.created"
	AuditEmailAccountUpdated = "emailAccount.updated"
	AuditEmailAccountDeleted = "emailAccount.deleted"
	AuditEmailSignedIn       = "emailAccount.signedIn"
	// AuditEmailAddress* are the From addresses people pick, sent through
	// an account.
	AuditEmailAddressCreated = "emailAddress.created"
	AuditEmailAddressUpdated = "emailAddress.updated"
	AuditEmailAddressDeleted = "emailAddress.deleted"
	// AuditPasswordSender is which account password emails are sent from.
	AuditPasswordSender = "emailAccount.passwordSender"

	AuditPluginInstalled = "plugin.installed"
	AuditPluginRemoved   = "plugin.removed"
	// AuditPluginUpdated is an installed plugin moved to a newer release.
	AuditPluginUpdated = "plugin.updated"
	// AuditPluginErased is a plugin removed with its objects and records
	// deleted for good.
	AuditPluginErased = "plugin.erased"
	// AuditPluginTurnedOn and Off are an installed plugin started or
	// stopped, keeping its records and keys.
	AuditPluginTurnedOn  = "plugin.turned_on"
	AuditPluginTurnedOff = "plugin.turned_off"
	// AuditPluginScreenAccess is a change to who may open a plugin's screen.
	AuditPluginScreenAccess = "plugin.screen_access"
	// AuditPluginDeletable is what older entries call a change to the
	// objects a plugin may delete records in.
	AuditPluginDeletable = "plugin.deletable"
	// AuditPluginAccess is a change to what a plugin may read, change and
	// delete in objects that aren't its own.
	AuditPluginAccess = "plugin.access"
	// AuditPluginEndpointOn and Off are one of a plugin's web addresses
	// opened to callers or closed.
	AuditPluginEndpointOn  = "plugin.endpoint_on"
	AuditPluginEndpointOff = "plugin.endpoint_off"
	// AuditPluginPageOn and Off are one of a plugin's public pages opened
	// at an address, or moved there, and closed; AuditPluginFrontPage is
	// one made the front page, or no longer.
	AuditPluginPageOn    = "plugin.page_on"
	AuditPluginPageOff   = "plugin.page_off"
	AuditPluginFrontPage = "plugin.front_page"

	// AuditViewExported is the deliberate act of taking a view's rows away
	// as a file; running a view is ordinary browsing and is not recorded.
	AuditViewExported = "view.exported"
)

// AuditEntry is one line of the permanent administrative and security log.
type AuditEntry struct {
	ActorID    *string
	ActorEmail *string
	Action     string
	TargetType *string
	TargetID   *string
	Detail     map[string]any
	IP         *string
}

// WriteAudit appends an entry to the audit log.
func WriteAudit(ctx context.Context, d *db.DB, entry AuditEntry) error {
	detail := entry.Detail
	if detail == nil {
		detail = map[string]any{}
	}
	encoded, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	actor := d.OptionalID(entry.ActorID)
	_, err = d.Write.ExecContext(ctx, `INSERT INTO audit_log (at, actor_id, actor_email, action, target_type, target_id, detail, ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		d.Time(time.Now()), actor, entry.ActorEmail, entry.Action, entry.TargetType, entry.TargetID, string(encoded), entry.IP)
	return err
}

// AuditQuery narrows the audit log. Action is a full name, or a family
// such as "user" for every user.* action.
type AuditQuery struct {
	Action  string
	ActorID string
	// Search matches part of the actor's email, or the target id exactly.
	Search string
	// Families keeps only actions of these families, such as "object" for
	// object.created and object.updated.
	Families []string
	Page     int
	PageSize int
}

// AuditRow is one entry as the admin screen reads it.
type AuditRow struct {
	ID         int64          `json:"id"`
	At         api.Time       `json:"at"`
	Action     string         `json:"action"`
	ActorID    *string        `json:"actorId,omitempty"`
	ActorEmail *string        `json:"actorEmail,omitempty"`
	ActorName  *string        `json:"actorName,omitempty"`
	TargetType *string        `json:"targetType,omitempty"`
	TargetID   *string        `json:"targetId,omitempty"`
	Detail     map[string]any `json:"detail"`
	IP         *string        `json:"ip,omitempty"`
}

// AuditPage is a page of the log, newest first.
type AuditPage struct {
	Entries  []AuditRow `json:"entries"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
}

// ReadAudit reads a page of the log, newest first, pages of up to 200.
func ReadAudit(ctx context.Context, d *db.DB, q AuditQuery) (AuditPage, error) {
	if q.PageSize <= 0 {
		q.PageSize = 50
	}
	q.Page, q.PageSize = max(q.Page, 1), min(q.PageSize, 200)
	where := []sqlq.Frag{sqlq.Text("TRUE")}
	switch {
	case q.Action == "":
	case strings.Contains(q.Action, "."):
		where = append(where, sqlq.Text("a.action = ?", q.Action))
	default:
		where = append(where, sqlq.Text("a.action LIKE ? ESCAPE '\\'", escapeLike(q.Action)+".%"))
	}
	if len(q.Families) > 0 {
		ors := make([]sqlq.Frag, len(q.Families))
		for i, family := range q.Families {
			ors[i] = sqlq.Text("a.action LIKE ? ESCAPE '\\'", escapeLike(family)+".%")
		}
		where = append(where, sqlq.Q("(", sqlq.Join(" OR ", ors), ")"))
	}
	if q.ActorID != "" {
		if !db.ValidID(q.ActorID) {
			return AuditPage{}, api.Fail(http.StatusBadRequest, "'actorId' must be a user id")
		}
		where = append(where, sqlq.Text("a.actor_id = ?", d.ID(q.ActorID)))
	}
	if q.Search != "" {
		where = append(where, sqlq.Text("(LOWER(a.actor_email) LIKE ? ESCAPE '\\' OR a.target_id = ?)",
			"%"+escapeLike(strings.ToLower(q.Search))+"%", q.Search))
	}
	filter := sqlq.Join(" AND ", where)
	page := AuditPage{Page: q.Page, PageSize: q.PageSize}
	if err := sqlq.Q("SELECT COUNT(*) FROM audit_log a WHERE ", filter).QueryRow(ctx, d.Read).Scan(&page.Total); err != nil {
		return AuditPage{}, err
	}
	var err error
	page.Entries, err = sqlq.List(ctx, d.Read, scanAuditRow, sqlq.Q(
		`SELECT a.id, a.at, a.action, a.actor_id, a.actor_email, u.name, a.target_type, a.target_id, a.detail, a.ip
		FROM audit_log a LEFT JOIN users u ON u.id = a.actor_id WHERE `, filter,
		` ORDER BY a.id DESC LIMIT `, sqlq.Arg(q.PageSize), ` OFFSET `, sqlq.Arg((q.Page-1)*q.PageSize)))
	if err != nil {
		return AuditPage{}, err
	}
	return page, nil
}

func scanAuditRow(scan db.Scan) (AuditRow, error) {
	var (
		e                                   AuditRow
		at                                  db.NullTime
		actor                               db.NullID
		email, name, targetType, target, ip sql.NullString
		detail                              []byte
	)
	if err := scan(&e.ID, &at, &e.Action, &actor, &email, &name, &targetType, &target, &detail, &ip); err != nil {
		return e, err
	}
	e.At, e.ActorID = api.Time{Time: at.Time}, actor.Ptr()
	e.ActorEmail, e.ActorName, e.TargetType, e.TargetID, e.IP = text(email), text(name), text(targetType), text(target), text(ip)
	if err := json.Unmarshal(detail, &e.Detail); err != nil || e.Detail == nil {
		e.Detail = map[string]any{}
	}
	return e, nil
}

// AuditActions are the actions the log holds, so a filter offers only
// what has happened here.
func AuditActions(ctx context.Context, d *db.DB) ([]string, error) {
	return db.List(ctx, d.Read, db.ScanValue[string], `SELECT DISTINCT action FROM audit_log ORDER BY action`)
}

// escapeLike makes % and _ match themselves. Both engines treat backslash
// as the escape here: SQLite needs it named, Postgres has it by default.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func text(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	return &s.String
}

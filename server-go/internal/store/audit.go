package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
)

// Audit actions. Names are dotted so the admin screen can group them.
const (
	AuditSignIn       = "auth.signIn"
	AuditSignInFailed = "auth.signInFailed"
	AuditSignOut      = "auth.signOut"

	AuditObjectCreated = "object.created"
	AuditObjectUpdated = "object.updated"
	AuditObjectDeleted = "object.deleted"
	AuditLayoutSaved   = "layout.saved"

	AuditUserCreated    = "user.created"
	AuditUserUpdated    = "user.updated"
	AuditProfileCreated = "profile.created"
	AuditProfileUpdated = "profile.updated"
	AuditProfileDeleted = "profile.deleted"

	AuditDataImported = "data.imported"

	AuditRecordRestored = "record.restored"
	// AuditRecordPurged is the one delete nothing can undo.
	AuditRecordPurged = "record.purged"

	AuditFileAttached = "file.attached"
	AuditFileDetached = "file.detached"

	AuditTokenCreated = "token.created"
	AuditTokenUpdated = "token.updated"
	AuditTokenRevoked = "token.revoked"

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
	var actor any
	if entry.ActorID != nil {
		actor = d.ID(*entry.ActorID)
	}
	_, err = d.Write.ExecContext(ctx, `INSERT INTO audit_log (at, actor_id, actor_email, action, target_type, target_id, detail, ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		d.Time(time.Now()), actor, entry.ActorEmail, entry.Action, entry.TargetType, entry.TargetID, string(encoded), entry.IP)
	return err
}

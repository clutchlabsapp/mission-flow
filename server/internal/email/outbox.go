package email

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// Status is where a message is on its way out.
type Status string

const (
	// Queued is waiting for the sender, for the first time or to try again.
	Queued Status = "queued"
	// Sending is in the sender's hands now.
	Sending Status = "sending"
	// Sent was accepted by the provider.
	Sent Status = "sent"
	// Failed was given up on; an administrator can send it again.
	Failed Status = "failed"
)

func (s *Status) UnmarshalJSON(data []byte) error {
	return meta.DecodeEnum(data, s, Queued, Sending, Sent, Failed)
}

// Kind is what a message about someone's own account is for.
type Kind string

const (
	// PasswordReset carries a code to reset a password. The code is added
	// as it is sent: the body in the outbox never has it.
	PasswordReset Kind = "passwordReset"
	// PasswordChanged tells someone their password was reset.
	PasswordChanged Kind = "passwordChanged"
)

// Message is one email in the outbox.
type Message struct {
	ID          string  `json:"id"`
	AccountID   *string `json:"accountId,omitempty"`
	FromAddress string  `json:"fromAddress"`
	// FromName is the name beside FromAddress; blank uses the account's.
	FromName string `json:"fromName,omitempty"`
	// ToAddress is every To address, separated by ", ": one for most
	// messages. Cc and Bcc are the copies and the blind copies.
	ToAddress string   `json:"toAddress"`
	Cc        []string `json:"cc,omitempty"`
	Bcc       []string `json:"bcc,omitempty"`
	Subject   string   `json:"subject"`
	Body      string   `json:"body"`
	// BodyFormat is Markdown for a body written in markdown, which goes out
	// as HTML beside its words; blank is plain text.
	BodyFormat    BodyFormat `json:"bodyFormat,omitempty"`
	Status        Status     `json:"status"`
	Attempts      int        `json:"attempts"`
	NextAttemptAt *time.Time `json:"nextAttemptAt,omitempty"`
	LastError     *string    `json:"lastError,omitempty"`
	SentAt        *time.Time `json:"sentAt,omitempty"`
	// What it was sent about: a record, or a form entry.
	ObjectAPIName *string `json:"objectApiName,omitempty"`
	RecordID      *string `json:"recordId,omitempty"`
	FormID        *string `json:"formId,omitempty"`
	EntryID       *string `json:"entryId,omitempty"`
	CreatedBy     *string `json:"createdBy,omitempty"`
	// Kind marks a message about someone's own account; empty for the rest.
	Kind Kind `json:"kind,omitempty"`
	// ReplyToken goes out in the message, so a reply that quotes it can be
	// matched to it by ReplyPlugin, the plugin that sent it.
	ReplyToken  string     `json:"-"`
	ReplyPlugin string     `json:"-"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
	// Attachments are the files sent with the message. Lists leave them
	// out; the worker reads them just before sending.
	Attachments []Attachment `json:"attachments,omitempty"`
}

// BodyFormat is how a message's body is written.
type BodyFormat string

// Markdown is a body with **bold**, *italic*, [links](https://…) and lists.
const Markdown BodyFormat = "markdown"

// To is a message's To addresses, in order.
func (m Message) To() []string { return SplitAddresses(m.ToAddress) }

// JoinAddresses keeps a list of addresses in one column.
func JoinAddresses(list []string) string { return strings.Join(list, ", ") }

// SplitAddresses reads a list JoinAddresses kept. An address has no comma.
func SplitAddresses(text string) []string {
	var list []string
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part != "" {
			list = append(list, part)
		}
	}
	return list
}

// Attachment is a file sent with a message.
type Attachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int    `json:"size"`
	Data        []byte `json:"-"`
	// Placed is where Place put the bytes; nil keeps them in the database.
	Placed *filestore.Placed `json:"-"`
}

// Place sends a message's attachments to the chosen file store, before the
// message is queued, since a store can take a while. Remove takes back
// what it placed, when the message wasn't queued after all.
func Place(ctx context.Context, d *db.DB, stores *filestore.Files, m *Message) error {
	for i := range m.Attachments {
		a := &m.Attachments[i]
		digest := files.Digest(a.Data)
		exists, err := filestore.Exists(ctx, d, digest)
		if err != nil {
			return err
		}
		placed, err := stores.Place(ctx, digest, a.ContentType, a.Data, exists)
		if err != nil {
			Unplace(ctx, d, stores, m)
			return err
		}
		a.Placed = &placed
	}
	return nil
}

// Unplace deletes placed attachments no row names.
func Unplace(ctx context.Context, d *db.DB, stores *filestore.Files, m *Message) {
	for _, a := range m.Attachments {
		if a.Placed != nil {
			_ = stores.RemoveUnlisted(context.WithoutCancel(ctx), d, *a.Placed, files.Digest(a.Data))
		}
	}
}

// MaxAttachmentBytes is how much one message's files may come to, under
// what most mail servers accept.
const MaxAttachmentBytes = 15 << 20

// Limits on what one message may hold.
const (
	MaxSubject = 300
	MaxBody    = 100_000
	// MaxRecipients is the most To, Cc and Bcc addresses together: enough
	// for a committee, not a mailing list, which is for a mailing service.
	MaxRecipients = 50
)

// CheckMessage is the first problem with a message to one address about to
// be queued.
func CheckMessage(to, subject, body string) error {
	return CheckMessageTo([]string{to}, nil, nil, subject, body)
}

// CheckMessageTo is the first problem with a message about to be queued, to
// at least one To and any number of copies, up to MaxRecipients in all.
func CheckMessageTo(to, cc, bcc []string, subject, body string) error {
	all := slices.Concat(to, cc, bcc)
	for _, list := range []struct {
		name      string
		addresses []string
	}{{"To", to}, {"Cc", cc}, {"Bcc", bcc}} {
		for _, address := range list.addresses {
			if !IsAddress(address) {
				return api.Fail(400, fmt.Sprintf("%q in %s is not an email address", address, list.name))
			}
		}
	}
	switch {
	case len(to) == 0:
		return api.Fail(400, "The To address is not an email address")
	case len(all) > MaxRecipients:
		return api.Fail(400, fmt.Sprintf("An email can go to at most %d addresses", MaxRecipients))
	case strings.TrimSpace(subject) == "":
		return api.Fail(400, "Give the email a subject")
	case strings.ContainsAny(subject, "\r\n"):
		return api.Fail(400, "The subject must be one line")
	case len(subject) > MaxSubject:
		return api.Fail(400, "The subject is too long")
	case strings.TrimSpace(body) == "":
		return api.Fail(400, "Write the email's message")
	case len(body) > MaxBody:
		return api.Fail(400, "The message is too long")
	}
	return nil
}

const messageColumns = `id, account_id, from_address, to_address, subject, body, status, attempts, next_attempt_at,
	last_error, sent_at, object_api_name, record_id, form_id, entry_id, created_by, created_at, updated_at, kind,
	reply_token, reply_plugin, from_name, cc_addresses, bcc_addresses, body_format`

func scanMessage(scan db.Scan) (Message, error) {
	var (
		m                                      Message
		id, account, record, form, entry, by   db.NullID
		next, sent, created, updated           db.NullTime
		lastError, object, kind, token, plugin sql.NullString
		fromName, cc, bcc, format              sql.NullString
	)
	err := scan(&id, &account, &m.FromAddress, &m.ToAddress, &m.Subject, &m.Body, &m.Status, &m.Attempts, &next,
		&lastError, &sent, &object, &record, &form, &entry, &by, &created, &updated, &kind, &token, &plugin,
		&fromName, &cc, &bcc, &format)
	if err != nil {
		return m, err
	}
	m.FromName, m.Cc, m.Bcc, m.BodyFormat = fromName.String, SplitAddresses(cc.String), SplitAddresses(bcc.String), BodyFormat(format.String)
	m.ID, m.AccountID, m.RecordID, m.FormID, m.EntryID, m.CreatedBy = id.ID, account.Ptr(), record.Ptr(), form.Ptr(), entry.Ptr(), by.Ptr()
	m.Kind, m.ReplyToken, m.ReplyPlugin = Kind(kind.String), token.String, plugin.String
	m.NextAttemptAt, m.SentAt, m.UpdatedAt = next.Ptr(), sent.Ptr(), updated.Ptr()
	if c := created.Ptr(); c != nil {
		m.CreatedAt = *c
	}
	if lastError.Valid {
		m.LastError = &lastError.String
	}
	if object.Valid {
		m.ObjectAPIName = &object.String
	}
	return m, nil
}

// Executor is the database or a transaction.
type Executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type beginner interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*db.Tx, error)
}

// Queue puts a message in the outbox, due now, through exec: the database,
// or a transaction that also saves what the message is about. Its
// attachments are kept as files, once each however often they are sent.
func Queue(ctx context.Context, exec Executor, flavor db.Flavor, m *Message) error {
	total := 0
	for _, a := range m.Attachments {
		total += len(a.Data)
	}
	if total > MaxAttachmentBytes {
		return fmt.Errorf("the attachments come to %d MB, over the %d MB a message may carry", total>>20, MaxAttachmentBytes>>20)
	}
	if b, ok := exec.(beginner); ok && len(m.Attachments) > 0 {
		tx, err := b.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if err := insertMessage(ctx, tx, flavor, m); err != nil {
			return err
		}
		return tx.Commit()
	}
	return insertMessage(ctx, exec, flavor, m)
}

func insertMessage(ctx context.Context, exec Executor, flavor db.Flavor, m *Message) error {
	now := time.Now()
	m.ID, m.Status, m.Attempts, m.CreatedAt, m.NextAttemptAt = db.NewID(), Queued, 0, now, &now
	id := func(value *string) any {
		if value == nil {
			return nil
		}
		return flavor.ID(*value)
	}
	_, err := exec.ExecContext(ctx, `INSERT INTO email_messages (`+messageColumns+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 0, $8, NULL, NULL, $9, $10, $11, $12, $13, $8, $8, $14, $15, $16, $17, $18, $19, $20)`,
		flavor.ID(m.ID), id(m.AccountID), m.FromAddress, m.ToAddress, m.Subject, m.Body, string(Queued), flavor.Time(now),
		m.ObjectAPIName, id(m.RecordID), id(m.FormID), id(m.EntryID), id(m.CreatedBy), nullable(string(m.Kind)), nullable(m.ReplyToken), nullable(m.ReplyPlugin),
		nullable(m.FromName), nullable(JoinAddresses(m.Cc)), nullable(JoinAddresses(m.Bcc)), nullable(string(m.BodyFormat)))
	if err != nil {
		return err
	}
	for i, a := range m.Attachments {
		digest := files.Digest(a.Data)
		placed := filestore.Placed{Bytes: a.Data}
		if a.Placed != nil {
			placed = *a.Placed
		}
		if _, err := exec.ExecContext(ctx, `INSERT INTO files (id, sha256, bytes, content_type, size, filename, uploaded_by, created_at, store, sealed)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT (sha256) DO NOTHING`,
			flavor.ID(db.NewID()), digest, placed.Bytes, a.ContentType, len(a.Data), files.SafeName(a.Filename),
			id(m.CreatedBy), flavor.Time(now), filestore.StoreValue(placed.Store), placed.Sealed); err != nil {
			return err
		}
		if _, err := exec.ExecContext(ctx, `INSERT INTO file_links (id, file_id, role, email_message_id, name, position, created_by, created_at)
			SELECT $1, id, 'email', $2, NULL, $3, $4, $5 FROM files WHERE sha256 = $6`,
			flavor.ID(db.NewID()), flavor.ID(m.ID), i, id(m.CreatedBy), flavor.Time(now), digest); err != nil {
			return err
		}
	}
	return nil
}

// Attachments are a message's files, with their bytes, in order.
// They are read from wherever the file store keeps them.
func (o Outbox) Attachments(ctx context.Context, messageID string) ([]Attachment, error) {
	type stored struct {
		Attachment
		row filestore.Row
	}
	list, err := db.List(ctx, o.DB.Read, func(scan db.Scan) (stored, error) {
		var s stored
		var where sql.NullString
		err := scan(&s.Filename, &s.ContentType, &s.row.Bytes, &s.row.SHA256, &where, &s.row.Sealed)
		s.row.Store = where.String
		return s, err
	}, `SELECT f.filename, f.content_type, f.bytes, f.sha256, f.store, f.sealed FROM file_links l
		JOIN files f ON f.id = l.file_id WHERE l.email_message_id = $1 AND l.role = 'email' ORDER BY l.position`,
		o.DB.ID(messageID))
	if err != nil {
		return nil, err
	}
	out := make([]Attachment, len(list))
	for i, s := range list {
		if s.Data, err = o.Files.Read(ctx, s.row); err != nil {
			return nil, err
		}
		s.Size = len(s.Data)
		out[i] = s.Attachment
	}
	return out, nil
}

// Outbox reads the messages and moves them through their statuses.
type Outbox struct {
	DB *db.DB
	// Files reads attachments kept outside the database; nil reads the
	// database alone.
	Files *filestore.Files
}

func (o Outbox) list(ctx context.Context, where string, args ...any) ([]Message, error) {
	return db.List(ctx, o.DB.Read, scanMessage, `SELECT `+messageColumns+` FROM email_messages `+where, args...)
}

// Message finds one message. Nil if none.
func (o Outbox) Message(ctx context.Context, id string) (*Message, error) {
	if !db.ValidID(id) {
		return nil, nil
	}
	list, err := o.list(ctx, `WHERE id = $1`, o.DB.ID(id))
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

// Recent is a page of messages, newest first, optionally of one status.
func (o Outbox) Recent(ctx context.Context, status Status, limit, offset int) ([]Message, error) {
	if status != "" {
		return o.list(ctx, `WHERE status = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, string(status), limit, offset)
	}
	return o.list(ctx, `ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
}

// ForRecord is every message sent about one record, newest first.
func (o Outbox) ForRecord(ctx context.Context, object, recordID string) ([]Message, error) {
	if !db.ValidID(recordID) {
		return []Message{}, nil
	}
	return o.list(ctx, `WHERE object_api_name = $1 AND record_id = $2 ORDER BY created_at DESC LIMIT 200`,
		object, o.DB.ID(recordID))
}

// Due is the queued messages whose time has come, oldest first.
func (o Outbox) Due(ctx context.Context, now time.Time, limit int) ([]Message, error) {
	return o.list(ctx, `WHERE status = $1 AND next_attempt_at <= $2 ORDER BY next_attempt_at LIMIT $3`,
		string(Queued), o.DB.Time(now), limit)
}

// Claim marks a queued message as being sent. False when it was not queued
// any more: another sender took it, or it was changed.
func (o Outbox) Claim(ctx context.Context, id string, now time.Time) (bool, error) {
	result, err := o.DB.Write.ExecContext(ctx, `UPDATE email_messages SET status = $2, attempts = attempts + 1, updated_at = $3
		WHERE id = $1 AND status = $4`, o.DB.ID(id), string(Sending), o.DB.Time(now), string(Queued))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// MarkSent records that the provider took the message.
func (o Outbox) MarkSent(ctx context.Context, id string, now time.Time) error {
	_, err := o.DB.Write.ExecContext(ctx, `UPDATE email_messages SET status = $2, sent_at = $3, updated_at = $3,
		next_attempt_at = NULL, last_error = NULL WHERE id = $1`, o.DB.ID(id), string(Sent), o.DB.Time(now))
	return err
}

// MarkFailed records a failed attempt: queued again for retryAt, or failed
// for good when retryAt is nil.
func (o Outbox) MarkFailed(ctx context.Context, id, reason string, retryAt *time.Time, now time.Time) error {
	status, next := Failed, any(nil)
	if retryAt != nil {
		status, next = Queued, o.DB.Time(*retryAt)
	}
	_, err := o.DB.Write.ExecContext(ctx, `UPDATE email_messages SET status = $2, next_attempt_at = $3, last_error = $4,
		updated_at = $5 WHERE id = $1`, o.DB.ID(id), string(status), next, reason, o.DB.Time(now))
	return err
}

// ErrNotFailed is retrying a message that has not failed.
var ErrNotFailed = errors.New("only a failed message can be sent again")

// Retry queues a failed message again, now, with a fresh set of attempts.
func (o Outbox) Retry(ctx context.Context, id string) error {
	now := time.Now()
	result, err := o.DB.Write.ExecContext(ctx, `UPDATE email_messages SET status = $2, attempts = 0, next_attempt_at = $3,
		updated_at = $3 WHERE id = $1 AND status = $4`, o.DB.ID(id), string(Queued), o.DB.Time(now), string(Failed))
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return ErrNotFailed
	}
	return nil
}

// Recover queues again messages left marked as sending by a server that
// stopped mid-send. Whether the provider took them is unknown, so they may
// go twice; that beats never going at all.
func (o Outbox) Recover(ctx context.Context, staleBefore time.Time) (int64, error) {
	result, err := o.DB.Write.ExecContext(ctx, `UPDATE email_messages SET status = $1, next_attempt_at = $2
		WHERE status = $3 AND updated_at < $4`, string(Queued), o.DB.Time(time.Now()), string(Sending), o.DB.Time(staleBefore))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

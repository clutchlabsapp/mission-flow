package email

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/wneessen/go-mail"

	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// Sender hands one message to the account's provider.
type Sender interface {
	Send(ctx context.Context, account Account, m Message) error
}

// PermanentError is a refusal that trying again will not change, such as
// an address the server does not accept.
type PermanentError struct{ Err error }

func (e PermanentError) Error() string { return e.Err.Error() }
func (e PermanentError) Unwrap() error { return e.Err }

// SMTPSender sends over SMTP, which every provider takes.
type SMTPSender struct {
	SignIns *SignIns
	// Dial, when set, replaces the network connection, and Adjust changes
	// each account's connection settings: both for tests.
	Dial   mail.DialContextFunc
	Adjust func(*Connection)
}

// Send connects, signs in, sends and disconnects. Messages are few, so a
// connection is not kept open between them.
func (s SMTPSender) Send(ctx context.Context, account Account, m Message) error {
	connection := account.Connection()
	if s.Adjust != nil {
		s.Adjust(&connection)
	}
	options := []mail.Option{mail.WithPort(connection.Port), mail.WithTimeout(30 * time.Second)}
	switch connection.Security {
	case TLS:
		options = append(options, mail.WithSSL())
	case NoTLS:
		options = append(options, mail.WithTLSPolicy(mail.NoTLS))
	default:
		options = append(options, mail.WithTLSPolicy(mail.TLSMandatory))
	}
	switch {
	case connection.OAuth:
		token, err := s.SignIns.AccessToken(ctx, account)
		if errors.Is(err, ErrSignInExpired) {
			return PermanentError{err}
		}
		if err != nil {
			return err
		}
		options = append(options, mail.WithSMTPAuth(mail.SMTPAuthXOAUTH2),
			mail.WithUsername(connection.Username), mail.WithPassword(token))
	case connection.Username != "":
		options = append(options, mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
			mail.WithUsername(connection.Username), mail.WithPassword(account.Secret))
	}
	if s.Dial != nil {
		options = append(options, mail.WithDialContextFunc(s.Dial))
	}
	client, err := mail.NewClient(connection.Host, options...)
	if err != nil {
		return PermanentError{err}
	}
	msg := mail.NewMsg()
	fromName := m.FromName
	if fromName == "" {
		fromName = account.FromName
	}
	if err := msg.FromFormat(fromName, m.FromAddress); err != nil {
		return PermanentError{err}
	}
	if err := msg.To(m.To()...); err != nil {
		return PermanentError{err}
	}
	if len(m.Cc) > 0 {
		if err := msg.Cc(m.Cc...); err != nil {
			return PermanentError{err}
		}
	}
	if len(m.Bcc) > 0 {
		if err := msg.Bcc(m.Bcc...); err != nil {
			return PermanentError{err}
		}
	}
	msg.Subject(m.Subject)
	if m.ReplyToken != "" {
		_, domain, _ := strings.Cut(m.FromAddress, "@")
		msg.SetMessageIDWithValue(m.ReplyToken + "@" + domain)
	}
	msg.SetBodyString(mail.TypeTextPlain, m.Body)
	if m.BodyFormat == Markdown {
		msg.AddAlternativeString(mail.TypeTextHTML, HTMLDocument(m.Subject, RenderMarkdown(m.Body)))
	}
	for _, a := range m.Attachments {
		must.Do(msg.AttachReader(a.Filename, bytes.NewReader(a.Data), mail.WithFileContentType(mail.ContentType(a.ContentType))))
	}
	err = client.DialAndSendWithContext(ctx, msg)
	var refused *mail.SendError
	if errors.As(err, &refused) && !refused.IsTemp() && refusedOutright[refused.Reason] {
		return PermanentError{err}
	}
	if err != nil && connection.OAuth {
		// A token the server refused may be stale; the next try fetches anew.
		s.SignIns.Forget(account.ID)
	}
	return err
}

// refusedOutright are the steps where a lasting refusal is about the
// message, such as an unknown recipient, rather than the connection.
var refusedOutright = map[mail.SendErrReason]bool{mail.ErrSMTPMailFrom: true, mail.ErrSMTPRcptTo: true, mail.ErrSMTPData: true}

// LogSender sends nothing: it logs each message and reports it sent. It is
// for trying MissionFlow out, set with EMAIL_DELIVERY=log.
type LogSender struct{ Log *slog.Logger }

func (s LogSender) Send(_ context.Context, account Account, m Message) error {
	s.Log.Info("email not sent (EMAIL_DELIVERY=log)", "account", account.Name, "from", m.FromAddress,
		"to", m.ToAddress, "cc", JoinAddresses(m.Cc), "bcc", JoinAddresses(m.Bcc), "subject", m.Subject,
		"format", string(m.BodyFormat), "attachments", len(m.Attachments))
	return nil
}

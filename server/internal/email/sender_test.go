package email

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
	"golang.org/x/oauth2"
)

// fakeSMTP is just enough of a mail server to take one message over a
// plain connection, noting how the client signed in and what it sent.
type fakeSMTP struct {
	mu       sync.Mutex
	auth     string
	data     string
	rcptCode int
	// rcpts is every address the client named with RCPT TO, in order.
	rcpts []string
	// mechanisms is the sign-ins offered; PLAIN and LOGIN unless set.
	mechanisms string
}

func (f *fakeSMTP) offers() string {
	if f.mechanisms == "" {
		return "PLAIN LOGIN XOAUTH2"
	}
	return f.mechanisms
}

func (f *fakeSMTP) dial(context.Context, string, string) (net.Conn, error) {
	client, server := net.Pipe()
	go f.serve(server)
	return client, nil
}

func (f *fakeSMTP) serve(conn net.Conn) {
	defer conn.Close()
	r, w := bufio.NewReader(conn), conn
	say := func(line string) { fmt.Fprintf(w, "%s\r\n", line) }
	say("220 fake ESMTP")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		command := strings.ToUpper(strings.Fields(line + " x")[0])
		switch command {
		case "EHLO", "HELO":
			say("250-fake")
			say("250 AUTH " + f.offers())
		case "AUTH":
			f.mu.Lock()
			f.auth = strings.TrimSpace(line)
			f.mu.Unlock()
			if strings.Contains(line, "CRAM-MD5") {
				say("334 PDEyMzQ+")
				r.ReadString('\n')
			}
			say("235 ok")
		case "MAIL", "NOOP", "RSET":
			say("250 ok")
		case "RCPT":
			f.mu.Lock()
			f.rcpts = append(f.rcpts, strings.TrimSpace(line))
			f.mu.Unlock()
			if f.rcptCode != 0 {
				say(fmt.Sprintf("%d no such user", f.rcptCode))
				continue
			}
			say("250 ok")
		case "DATA":
			say("354 go on")
			var body strings.Builder
			for {
				part, err := r.ReadString('\n')
				if err != nil || part == ".\r\n" {
					break
				}
				body.WriteString(part)
			}
			f.mu.Lock()
			f.data = body.String()
			f.mu.Unlock()
			say("250 queued")
		case "QUIT":
			say("221 bye")
			return
		default:
			say("502 unknown")
		}
	}
}

func message() Message {
	return Message{FromAddress: "hello@example.org", ToAddress: "ada@example.org", Subject: "Your entry", Body: "Thanks, Ada."}
}

// A password goes only by a mechanism that does not reveal it, on a
// connection without TLS.
func TestSMTPSendsWithAPassword(t *testing.T) {
	server := &fakeSMTP{}
	account := Account{Name: "Relay", FromAddress: "hello@example.org", FromName: "Example Org", Provider: SMTP,
		Settings: Settings{Host: "localhost", Port: 25, Security: NoTLS, Username: "hello"}, Secret: "pa55word"}
	sender := SMTPSender{Dial: server.dial}
	if err := sender.Send(context.Background(), account, message()); err == nil || server.auth != "" {
		t.Fatalf("sent the password in the clear: %q %v", server.auth, err)
	}
	server.mechanisms = "PLAIN CRAM-MD5"
	if err := sender.Send(context.Background(), account, message()); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(server.auth, "AUTH CRAM-MD5") {
		t.Errorf("signed in with %q", server.auth)
	}
	for _, want := range []string{"Subject: Your entry", `From: "Example Org" <hello@example.org>`, "To: <ada@example.org>", "Thanks, Ada."} {
		if !strings.Contains(server.data, want) {
			t.Errorf("missing %q in:\n%s", want, server.data)
		}
	}

	server.rcptCode = 550
	err := sender.Send(context.Background(), account, message())
	if !errors.As(err, new(PermanentError)) {
		t.Errorf("an unknown recipient: %v", err)
	}
	server.rcptCode = 451
	if err := sender.Send(context.Background(), account, message()); err == nil || errors.As(err, new(PermanentError)) {
		t.Errorf("a temporary refusal: %v", err)
	}
}

// Office 365 and Gmail trade the refresh token for an access token, keep
// the new refresh token Microsoft hands back, and sign in with XOAUTH2.
func TestSMTPSendsWithASignIn(t *testing.T) {
	ctx := context.Background()
	refreshes := 0
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("refresh_token") == "revoked" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":"invalid_grant"}`)
			return
		}
		refreshes++
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"access-1","token_type":"Bearer","expires_in":3600,"refresh_token":"refresh-2"}`)
	}))
	defer tokens.Close()

	d := testdb.Migrated(t)
	store := Store{DB: d, Cipher: testKey("k")}
	account := Account{Name: "Microsoft", FromAddress: "team@example.org", Provider: Office365,
		Settings: Settings{ClientID: "client"}, Secret: "client-secret", RefreshToken: "refresh-1", ConnectedAs: "ada@example.org"}
	if err := store.Save(ctx, &account); err != nil {
		t.Fatal(err)
	}
	server := &fakeSMTP{}
	signIns := &SignIns{Store: store, Endpoint: &oauth2.Endpoint{TokenURL: tokens.URL, AuthStyle: oauth2.AuthStyleInParams}}
	// The fake offers no TLS, so the test connects in the clear.
	sender := SMTPSender{SignIns: signIns, Dial: server.dial,
		Adjust: func(c *Connection) { c.Host, c.Port, c.Security = "localhost", 25, NoTLS }}
	plain := account
	token, err := signIns.AccessToken(ctx, plain)
	if err != nil || token != "access-1" {
		t.Fatal(token, err)
	}
	if _, err := signIns.AccessToken(ctx, plain); err != nil || refreshes != 1 {
		t.Errorf("the access token was not kept: %d refreshes, %v", refreshes, err)
	}
	saved, _ := store.Account(ctx, account.ID)
	if saved.RefreshToken != "refresh-2" || saved.ConnectedAs != "ada@example.org" {
		t.Errorf("new refresh token not kept: %+v", saved)
	}

	if err := sender.Send(ctx, plain, message()); err != nil {
		t.Fatal(err)
	}
	want := base64.StdEncoding.EncodeToString([]byte("user=ada@example.org\x01auth=Bearer access-1\x01\x01"))
	if server.auth != "AUTH XOAUTH2 "+want {
		t.Errorf("signed in with %q", server.auth)
	}

	signIns.Forget(account.ID)
	revoked := plain
	revoked.RefreshToken = "revoked"
	if _, err := signIns.AccessToken(ctx, revoked); err != ErrSignInExpired {
		t.Errorf("a withdrawn sign-in: %v", err)
	}
	var permanent PermanentError
	if err := sender.Send(ctx, revoked, message()); !errors.As(err, &permanent) {
		t.Errorf("sending with a withdrawn sign-in: %v", err)
	}
}

func TestSignedInAs(t *testing.T) {
	claims := base64.RawURLEncoding.EncodeToString([]byte(`{"preferred_username":"ada@example.org"}`))
	token := (&oauth2.Token{}).WithExtra(map[string]any{"id_token": "h." + claims + ".s"})
	if got := SignedInAs(token); got != "ada@example.org" {
		t.Errorf("%q", got)
	}
	if got := SignedInAs(&oauth2.Token{}); got != "" {
		t.Errorf("no id token: %q", got)
	}
}

func TestSMTPSendsAttachments(t *testing.T) {
	server := &fakeSMTP{}
	account := Account{Name: "Relay", FromAddress: "hello@example.org", Provider: SMTP,
		Settings: Settings{Host: "localhost", Port: 25, Security: NoTLS}}
	m := message()
	m.Attachments = []Attachment{{Filename: "entry.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.4 hello")}}
	if err := (SMTPSender{Dial: server.dial}).Send(context.Background(), account, m); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Thanks, Ada.", `filename="entry.pdf"`, "Content-Type: application/pdf"} {
		if !strings.Contains(server.data, want) {
			t.Errorf("missing %q in:\n%s", want, server.data)
		}
	}
}

func TestSMTPSendsTheReplyToken(t *testing.T) {
	server := &fakeSMTP{}
	account := Account{Name: "Relay", FromAddress: "hello@example.org", Provider: SMTP,
		Settings: Settings{Host: "localhost", Port: 25, Security: NoTLS}}
	m := message()
	m.TrackReplies("inbox")
	if err := (SMTPSender{Dial: server.dial}).Send(context.Background(), account, m); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(server.data, "<"+m.ReplyToken+"@example.org>") || !strings.Contains(server.data, "["+m.ReplyToken+"]") {
		t.Errorf("sent without its token:\n%s", server.data)
	}
}

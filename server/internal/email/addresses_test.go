package email

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

// One message goes to every To, Cc and Bcc, under its own From name, with
// its markdown as HTML beside the words. Bcc is never written in the message.
func TestSMTPSendsToEveryoneWithHTML(t *testing.T) {
	server := &fakeSMTP{}
	account := Account{Name: "Relay", FromAddress: "sender@example.org", FromName: "Sender", Provider: SMTP,
		Settings: Settings{Host: "localhost", Port: 25, Security: NoTLS}}
	m := Message{FromAddress: "support@example.org", FromName: "Support Team", ToAddress: "ada@example.org, bo@example.org",
		Cc: []string{"cy@example.org"}, Bcc: []string{"di@example.org"}, Subject: "Hello",
		Body: "Thanks for **coming**, see [the photos](https://example.org/photos).", BodyFormat: Markdown}
	if err := (SMTPSender{Dial: server.dial}).Send(context.Background(), account, m); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(server.rcpts, " ")
	for _, want := range []string{"ada@example.org", "bo@example.org", "cy@example.org", "di@example.org"} {
		if !strings.Contains(got, want) {
			t.Errorf("RCPT missing %s: %s", want, got)
		}
	}
	// The HTML part is quoted-printable: undo its soft line breaks and =3D.
	data := strings.NewReplacer("=\r\n", "", "=3D", "=").Replace(server.data)
	for _, want := range []string{`From: "Support Team" <support@example.org>`, "To: <ada@example.org>, <bo@example.org>",
		"Cc: <cy@example.org>", "text/plain", "text/html", "<strong>coming</strong>", `<a href="https://example.org/photos">`} {
		if !strings.Contains(data, want) {
			t.Errorf("missing %q in:\n%s", want, data)
		}
	}
	if strings.Contains(server.data, "di@example.org") {
		t.Error("the blind copy is written in the message")
	}
}

func TestMarkdownBecomesSafeHTML(t *testing.T) {
	for body, want := range map[string]string{
		"**bold** and *italic*":               "<p><strong>bold</strong> and <em>italic</em></p>",
		"- one\n- two":                        "<li>one</li>",
		"<script>alert(1)</script>hi":         "<!-- raw HTML omitted -->",
		"[x](javascript:alert(1))":            `<a href="">x</a>`,
		"![a picture](https://example.org/p)": "<p>a picture</p>",
	} {
		if got := RenderMarkdown(body); !strings.Contains(got, want) {
			t.Errorf("%q = %q, want %q in it", body, got, want)
		}
	}
	if strings.Contains(RenderMarkdown("<script>alert(1)</script>"), "<script") {
		t.Error("HTML in the words came through")
	}
}

func TestMessagesCheckEveryAddress(t *testing.T) {
	many := make([]string, MaxRecipients)
	for i := range many {
		many[i] = "a@example.org"
	}
	for name, c := range map[string]struct {
		to, cc, bcc []string
		want        string
	}{
		"no To":     {nil, []string{"a@example.org"}, nil, "The To address"},
		"a bad Cc":  {[]string{"a@example.org"}, []string{"nope"}, nil, `"nope" in Cc`},
		"a bad Bcc": {[]string{"a@example.org"}, nil, []string{"Bo <b@example.org>"}, "in Bcc"},
		"too many":  {many, nil, []string{"b@example.org"}, "at most 50"},
	} {
		err := CheckMessageTo(c.to, c.cc, c.bcc, "Hi", "Words")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
	if err := CheckMessageTo([]string{"a@example.org"}, []string{"b@example.org"}, []string{"c@example.org"}, "Hi", "Words"); err != nil {
		t.Error(err)
	}
}

// The outbox keeps copies, blind copies, the From name and the format.
func TestTheOutboxKeepsEveryRecipient(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	m := Message{FromAddress: "support@example.org", FromName: "Support", ToAddress: JoinAddresses([]string{"a@example.org", "b@example.org"}),
		Cc: []string{"c@example.org"}, Bcc: []string{"d@example.org", "e@example.org"}, Subject: "Hi", Body: "**Hi**", BodyFormat: Markdown}
	if err := Queue(ctx, d.Write, d.Flavor, &m); err != nil {
		t.Fatal(err)
	}
	got, err := (Outbox{DB: d}).Message(ctx, m.ID)
	if err != nil || got == nil {
		t.Fatal(got, err)
	}
	if strings.Join(got.To(), " ") != "a@example.org b@example.org" || strings.Join(got.Cc, " ") != "c@example.org" ||
		strings.Join(got.Bcc, " ") != "d@example.org e@example.org" || got.FromName != "Support" || got.BodyFormat != Markdown {
		t.Errorf("read back as %+v", got)
	}
}

func TestAddressesAndSendingAsYourself(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	s := Store{DB: d, Cipher: testKey("k")}
	account := smtpAccount()
	account.SendAsUsers, account.SendAsProfiles = true, []string{profileID}
	if err := s.Save(ctx, &account); err != nil {
		t.Fatal(err)
	}
	saved, _ := s.Account(ctx, account.ID)
	if !saved.SendAsUsers || len(saved.SendAsProfiles) != 1 {
		t.Fatalf("send-as not kept: %+v", saved)
	}
	other := "C7E2A8B1-2F3D-4E5F-8A9B-0C1D2E3F4A5B"
	if !saved.MaySendAsUser(false, ptr(profileID)) || saved.MaySendAsUser(false, ptr(other)) || saved.MaySendAsUser(false, nil) ||
		!saved.MaySendAsUser(true, nil) {
		t.Error("send-as rules")
	}
	saved.IsActive = false
	if saved.MaySendAsUser(true, nil) {
		t.Error("a switched-off account still sends as people")
	}

	support := Address{Address: " support@example.org ", Name: "Support", AccountID: account.ID, AllowedProfiles: []string{profileID}, IsActive: true}
	if err := s.SaveAddress(ctx, &support); err != nil {
		t.Fatal(err)
	}
	again := Address{Address: "SUPPORT@example.org", AccountID: account.ID, IsActive: true}
	if err := s.SaveAddress(ctx, &again); !errors.Is(err, ErrAddressTaken) {
		t.Errorf("a second support@: %v", err)
	}
	for _, bad := range []Address{{Address: "nope", AccountID: account.ID}, {Address: "a@example.org", AccountID: other}} {
		var refused api.Abort
		if err := s.SaveAddress(ctx, &bad); !errors.As(err, &refused) || refused.Status != 400 {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	list, err := s.Addresses(ctx)
	if err != nil || len(list) != 1 || list[0].Address != "support@example.org" || !list[0].MayUse(false, ptr(profileID)) || list[0].MayUse(false, ptr(other)) {
		t.Fatalf("addresses = %+v %v", list, err)
	}
	// Deleting the account takes its addresses with it.
	if err := s.Delete(ctx, account.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.Addresses(ctx); len(list) != 0 {
		t.Errorf("addresses outlived their account: %+v", list)
	}
}

func ptr[T any](v T) *T { return &v }

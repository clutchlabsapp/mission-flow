package email

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

type fakeSender struct {
	err  error
	sent []Message
}

func (f *fakeSender) Send(_ context.Context, _ Account, m Message) error {
	f.sent = append(f.sent, m)
	return f.err
}

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func worker(t *testing.T, sender Sender) (*Worker, Account, *time.Time) {
	t.Helper()
	d := testdb.Migrated(t)
	store := Store{DB: d, Cipher: testKey("k")}
	account := smtpAccount()
	if err := store.Save(context.Background(), &account); err != nil {
		t.Fatal(err)
	}
	// A second ahead, so what the test queues is due at once.
	clock := time.Now().Add(time.Second)
	w := NewWorker(store, sender, quiet)
	w.Now = func() time.Time { return clock }
	return w, account, &clock
}

func queue(t *testing.T, w *Worker, account Account) Message {
	t.Helper()
	object, record := "person", "0F8FAD5B-D9CB-469F-A165-70867728950E"
	m := Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: "ada@example.org",
		Subject: "Hello", Body: "Hi Ada", ObjectAPIName: &object, RecordID: &record}
	if err := Queue(context.Background(), w.Outbox.DB.Write, w.Outbox.DB.Flavor, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func status(t *testing.T, w *Worker, id string) Message {
	t.Helper()
	m, err := w.Outbox.Message(context.Background(), id)
	if err != nil || m == nil {
		t.Fatalf("%v %v", m, err)
	}
	return *m
}

func TestTheWorkerSendsWhatIsDue(t *testing.T) {
	sender := &fakeSender{}
	w, account, _ := worker(t, sender)
	var told []Message
	w.OnSent = func(_ context.Context, m Message) { told = append(told, m) }
	m := queue(t, w, account)
	if n := w.RunOnce(context.Background()); n != 1 || len(sender.sent) != 1 {
		t.Fatalf("took %d, sent %d", n, len(sender.sent))
	}
	if len(told) != 1 || told[0].ID != m.ID || told[0].Status != Sent || told[0].SentAt == nil {
		t.Errorf("OnSent was told %+v", told)
	}
	got := status(t, w, m.ID)
	if got.Status != Sent || got.SentAt == nil || got.Attempts != 1 || got.Body != "Hi Ada" {
		t.Errorf("%+v", got)
	}
	if w.RunOnce(context.Background()); len(sender.sent) != 1 {
		t.Error("sent twice")
	}
	list, err := w.Outbox.ForRecord(context.Background(), "person", *m.RecordID)
	if err != nil || len(list) != 1 {
		t.Errorf("for the record: %v %v", list, err)
	}
}

// A failure waits longer each time, then gives up; an administrator can
// send it again.
func TestFailuresRetryThenGiveUp(t *testing.T) {
	ctx := context.Background()
	sender := &fakeSender{err: errors.New("connection refused")}
	w, account, clock := worker(t, sender)
	m := queue(t, w, account)
	for attempt := 1; attempt <= len(RetryDelays); attempt++ {
		w.RunOnce(ctx)
		got := status(t, w, m.ID)
		if got.Status != Queued || got.Attempts != attempt || got.LastError == nil ||
			got.NextAttemptAt.Sub(clock.Add(RetryDelays[attempt-1])).Abs() > time.Second {
			t.Fatalf("attempt %d: %+v", attempt, got)
		}
		if w.RunOnce(ctx); len(sender.sent) != attempt {
			t.Fatalf("tried before its time: %d", len(sender.sent))
		}
		*clock = clock.Add(RetryDelays[attempt-1] + time.Second)
	}
	w.OnSent = func(context.Context, Message) { t.Error("OnSent ran for a failed message") }
	w.RunOnce(ctx)
	if got := status(t, w, m.ID); got.Status != Failed || *got.LastError != "connection refused" {
		t.Fatalf("after the last try: %+v", got)
	}
	if err := w.Outbox.Retry(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	if got := status(t, w, m.ID); got.Status != Queued || got.Attempts != 0 {
		t.Errorf("retried: %+v", got)
	}
	if err := w.Outbox.Retry(ctx, m.ID); err != ErrNotFailed {
		t.Errorf("retrying a queued message: %v", err)
	}
}

func TestPermanentFailuresAreNotRetried(t *testing.T) {
	ctx := context.Background()
	sender := &fakeSender{err: PermanentError{errors.New("550 no such user")}}
	w, account, _ := worker(t, sender)
	m := queue(t, w, account)
	w.RunOnce(ctx)
	if got := status(t, w, m.ID); got.Status != Failed {
		t.Errorf("%+v", got)
	}

	// A switched-off account fails its messages without trying.
	sender.err = nil
	account.IsActive = false
	if err := w.Accounts.Save(ctx, &account); err != nil {
		t.Fatal(err)
	}
	m = queue(t, w, account)
	w.RunOnce(ctx)
	if got := status(t, w, m.ID); got.Status != Failed || len(sender.sent) != 1 {
		t.Errorf("inactive account: %+v, sent %d", got, len(sender.sent))
	}
}

// A server stopped mid-send leaves messages marked sending; the next start
// queues them again.
func TestRecoverRequeuesInterruptedSends(t *testing.T) {
	ctx := context.Background()
	w, account, _ := worker(t, &fakeSender{})
	m := queue(t, w, account)
	if ok, err := w.Outbox.Claim(ctx, m.ID, time.Now().Add(-time.Hour)); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if n, err := w.Outbox.Recover(ctx, time.Now().Add(-10*time.Minute)); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	if got := status(t, w, m.ID); got.Status != Queued {
		t.Errorf("%+v", got)
	}
}

func TestCheckMessage(t *testing.T) {
	cases := map[string][3]string{
		"to":        {"not an address", "Hi", "Body"},
		"subject":   {"a@b.org", " ", "Body"},
		"newline":   {"a@b.org", "Hi\r\nBcc: x@y.org", "Body"},
		"body":      {"a@b.org", "Hi", ""},
		"displayed": {"Ada <a@b.org>", "Hi", "Body"},
	}
	for name, c := range cases {
		if CheckMessage(c[0], c[1], c[2]) == nil {
			t.Errorf("%s: passed", name)
		}
	}
	if err := CheckMessage("a@b.org", "Hi", "Body"); err != nil {
		t.Error(err)
	}
}

// A message's files are kept with it and go out with it, in order; the
// same bytes twice are stored once.
func TestAttachmentsGoWithTheMessage(t *testing.T) {
	sender := &fakeSender{}
	w, account, _ := worker(t, sender)
	ctx := context.Background()
	m := Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: "ada@example.org", Subject: "Hi", Body: "x",
		Attachments: []Attachment{
			{Filename: "a.pdf", ContentType: "application/pdf", Data: []byte("%PDF one")},
			{Filename: "b.txt", ContentType: "text/plain", Data: []byte("two")},
		}}
	if err := Queue(ctx, w.Outbox.DB.Write, w.Outbox.DB.Flavor, &m); err != nil {
		t.Fatal(err)
	}
	again := Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: "bo@example.org", Subject: "Hi", Body: "x",
		Attachments: []Attachment{{Filename: "a.pdf", ContentType: "application/pdf", Data: []byte("%PDF one")}}}
	if err := Queue(ctx, w.Outbox.DB.Write, w.Outbox.DB.Flavor, &again); err != nil {
		t.Fatal(err)
	}
	var stored int
	w.Outbox.DB.Read.QueryRow(`SELECT COUNT(*) FROM files`).Scan(&stored)
	if stored != 2 {
		t.Errorf("files kept: %d", stored)
	}
	w.RunOnce(ctx)
	if len(sender.sent) != 2 {
		t.Fatalf("sent %d", len(sender.sent))
	}
	got := sender.sent[0].Attachments
	if len(got) != 2 || got[0].Filename != "a.pdf" || string(got[1].Data) != "two" || got[1].Size != 3 {
		t.Errorf("attachments: %+v", got)
	}

	big := Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: "cy@example.org", Subject: "Hi", Body: "x",
		Attachments: []Attachment{{Filename: "big.bin", Data: make([]byte, MaxAttachmentBytes+1)}}}
	if err := Queue(ctx, w.Outbox.DB.Write, w.Outbox.DB.Flavor, &big); err == nil {
		t.Error("queued attachments over the limit")
	}
}

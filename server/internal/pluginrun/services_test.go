package pluginrun

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// inboxLogic is a plugin that makes a person from each call, with the
// files that came with it.
const inboxLogic = `import { records, files, http, store, email, ValidationError } from "mission-flow"
export const webhooks = {
  inbox(call) {
    if (call.body === "fail") throw new Error("not now")
    if (call.body === "refuse") throw new ValidationError("no thanks")
    const person = records.create("person", { firstName: call.fields.name || call.body || "File", lastName: call.query.team || "None" })
    for (const file of call.files) files.attach("person", person.id, file)
    store.set("call", call)
  },
}
export const schedules = {
  work() {
    const id = store.get("person")
    const out = {}
    const got = http.fetch("https://example.com/report.pdf", { download: true })
    out.file = got.file
    out.body = got.body
    out.attached = files.attach("person", id, got.file)
    out.listed = files.list("person", id)
    const again = files.open(out.listed[0].fileId)
    out.start = files.read(again, { length: 4 })
    out.base64 = files.read(again, { offset: 5, length: 3, encoding: "base64" })
    out.sent = http.fetch("https://example.com/upload", { method: "POST", file: again }).body
    const made = files.create({ filename: "notes.txt", contentType: "text/plain", content: "one " })
    out.made = files.append(made, "dHdv", "base64")
    out.text = files.read(made)
    files.close(made)
    try { files.read(made) } catch (e) { out.closed = e.message }
    const refused = http.fetch("https://example.com/missing", { download: true })
    out.refused = [refused.status, refused.body, refused.file]
    out.big = http.fetch("https://example.com/big", { download: true }).file
    out.skipped = files.attach("person", id, out.big)
    try { files.read(out.big) } catch (e) { out.unread = e.message }
    store.set("out", out)
  },
  reply() {
    store.set("reply", email.matchReply(store.get("mail")))
  },
}
`

var inboxManifest = plugins.Manifest{Format: 1, ID: "inbox", Name: "Inbox", Version: "1.0.0",
	Permissions: []string{"records.write:person", "files.read", "files.write", "http:example.com", "email.send"},
	Logic: &plugins.Logic{Entry: "logic/index.ts", Schedules: []plugins.Schedule{
		{Name: "work", Every: plugins.EveryMinute}, {Name: "reply", Every: plugins.EveryDay}}},
	Connections: []plugins.Connection{{ID: "inbox", Label: "Inbox", Hosts: []string{"example.com"}, Webhooks: true, WebhookID: "X-Call-Id",
		Auth:   plugins.ConnectionAuth{Kind: plugins.AuthBearer, Token: "key"},
		Fields: []plugins.ConnectionField{{Key: "key", Label: "Key", Secret: true}}}}}

func inbox(t *testing.T) (*fixture, *connections.Connection) {
	t.Helper()
	if err := inboxManifest.Check(); err != nil {
		t.Fatal(err)
	}
	f := setupWith(t, inboxManifest, inboxLogic)
	c, err := connections.Candidate(inboxManifest.Connections[0], "inbox", nil, map[string]string{"key": "k"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.runner.Connections().Save(context.Background(), c, adminID); err != nil {
		t.Fatal(err)
	}
	return f, c
}

func (f *fixture) people(t *testing.T) []string {
	t.Helper()
	rows, err := f.d.Read.Query(`SELECT data FROM records WHERE object_api_name = 'person' AND deleted_at IS NULL ORDER BY created_at, id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var raw []byte
		var data map[string]any
		if err := rows.Scan(&raw); err != nil || json.Unmarshal(raw, &data) != nil {
			t.Fatal(err)
		}
		names = append(names, data["firstName"].(string))
	}
	return names
}

func TestAWebhookChangesRecordsOnce(t *testing.T) {
	ctx := context.Background()
	f, c := inbox(t)
	call := func(id, body string) error {
		t.Helper()
		w, err := f.runner.OpenWebhook(ctx, "inbox", "inbox", c.WebhookToken())
		if err != nil {
			t.Fatal(err)
		}
		header := http.Header{}
		if id != "" {
			header.Set("X-Call-Id", id)
		}
		return w.Receive(ctx, WebhookRequest{Header: header, Query: url.Values{"team": {"North"}}, Body: strings.NewReader(body)})
	}
	for _, one := range [][2]string{{"1", "Ada"}, {"1", "Ada"}, {"2", "Ada"}, {"", "Bo"}, {"", "Bo"}, {"", "Cy"}} {
		if err := call(one[0], one[1]); err != nil {
			t.Fatalf("%v: %v", one, err)
		}
	}
	if got := strings.Join(f.people(t), " "); got != "Ada Ada Bo Cy" {
		t.Errorf("people = %s", got)
	}
	// One that failed can come again; what the code refuses is an error too.
	for _, body := range []string{"fail", "fail", "refuse"} {
		if err := call("9", body); err == nil {
			t.Errorf("%s was taken", body)
		}
	}
	if err := call("9", "Di"); err != nil || len(f.people(t)) != 5 {
		t.Errorf("sent again after failing: %v", err)
	}
	// While one runs, the same call is turned away, unless it was abandoned.
	if _, err := f.d.Write.Exec(`UPDATE webhook_calls SET finished_at = NULL`); err != nil {
		t.Fatal(err)
	}
	if err := call("1", "Ada"); err == nil || !strings.Contains(err.Error(), "already being handled") {
		t.Errorf("while running: %v", err)
	}
	if _, err := f.d.Write.Exec(`UPDATE webhook_calls SET started_at = $1`, f.d.Time(time.Now().Add(-time.Hour))); err != nil {
		t.Fatal(err)
	}
	if err := call("1", "Ada"); err != nil || len(f.people(t)) != 6 {
		t.Errorf("abandoned: %v", err)
	}
	if _, err := f.d.Write.Exec(`UPDATE webhook_calls SET started_at = $1`, f.d.Time(time.Now().Add(-8*24*time.Hour))); err != nil {
		t.Fatal(err)
	}
	if err := DeleteOldCalls(ctx, f.d); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := f.d.Read.QueryRow(`SELECT COUNT(*) FROM webhook_calls`).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d calls remembered, %v", left, err)
	}
	// A new address, and the old one is nothing.
	old := c.WebhookToken()
	if err := f.runner.Connections().ReplaceWebhook(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := f.runner.OpenWebhook(ctx, "inbox", "inbox", old); err == nil {
		t.Error("the old address still works")
	}
	if _, err := f.runner.OpenWebhook(ctx, "inbox", "inbox", c.WebhookToken()); err != nil {
		t.Errorf("the new address: %v", err)
	}
}

// form is a call with a field and files, and a boundary of its own.
func form(t *testing.T, files map[string][]byte) (string, []byte) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	if err := w.WriteField("name", "Fay"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"small.txt", "big.bin"} {
		if data, ok := files[name]; ok {
			part, err := w.CreateFormFile("doc", name)
			if err != nil {
				t.Fatal(err)
			}
			part.Write(data)
		}
	}
	w.Close()
	return w.FormDataContentType(), b.Bytes()
}

func TestAWebhookBringsFiles(t *testing.T) {
	ctx := context.Background()
	f, c := inbox(t)
	if err := store.SaveFileLimit(ctx, f.d, 1); err != nil {
		t.Fatal(err)
	}
	send := func(contentType string, body []byte) error {
		w, err := f.runner.OpenWebhook(ctx, "inbox", "inbox", c.WebhookToken())
		if err != nil {
			t.Fatal(err)
		}
		return w.Receive(ctx, WebhookRequest{Header: http.Header{"Content-Type": {contentType}}, Body: bytes.NewReader(body)})
	}
	for range 2 {
		// Sent again with another boundary, it is still the same call.
		if err := send(form(t, map[string][]byte{"small.txt": []byte("hello"), "big.bin": make([]byte, 1<<20+5)})); err != nil {
			t.Fatal(err)
		}
	}
	if got := f.people(t); len(got) != 1 || got[0] != "Fay" {
		t.Fatalf("people = %v", got)
	}
	var id string
	if err := f.d.Read.QueryRow(`SELECT id FROM records WHERE object_api_name = 'person'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	kept, err := f.admin.Attachments(ctx, f.person, id)
	if err != nil || len(kept) != 1 || kept[0].Filename != "small.txt" || kept[0].Size != 5 {
		t.Errorf("kept %+v, %v", kept, err)
	}
	comments, err := f.admin.Comments(ctx, f.person, id)
	if raw, _ := json.Marshal(comments); err != nil || !strings.Contains(string(raw), "big.bin (1.0 MB) was not saved: it is over the 1 MB") {
		t.Errorf("comments = %s, %v", raw, err)
	}
	// A picture is a file even when it is the whole call.
	if err := send("image/png", []byte("\x89PNG\r\n\x1a\nrest")); err != nil || len(f.people(t)) != 2 {
		t.Errorf("a picture: %v", err)
	}
	if err := send("image/png", make([]byte, MaxWebhookBody(1<<20)+1)); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Errorf("far too big: %v", err)
	}
	if err := send("multipart/form-data; boundary=x", []byte("--x\r\nbroken")); err == nil {
		t.Error("a broken form was taken")
	}
}

func TestLogicWorksWithFiles(t *testing.T) {
	ctx := context.Background()
	f, _ := inbox(t)
	if err := store.SaveFileLimit(ctx, f.d, 1); err != nil {
		t.Fatal(err)
	}
	f.runner.HTTP = fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/report.pdf":
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte("%PDF-1.7 report"))
		case "/upload":
			var b bytes.Buffer
			b.ReadFrom(r.Body)
			w.Write(b.Bytes())
		case "/big":
			w.Header().Set("Content-Disposition", `attachment; filename="../video.mp4"`)
			w.Write(make([]byte, 1<<20+1))
		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("nothing here"))
		}
	})
	person, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": "Ada"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.runner.setState(ctx, "inbox", sharedPrefix+"person", json.RawMessage(`"`+person.ID+`"`), "", 0); err != nil {
		t.Fatal(err)
	}
	active, err := f.runner.Active(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.runner.runSchedule(ctx, active[0], plugins.Schedule{Name: "work"}); err != nil {
		t.Fatal(err)
	}
	raw, err := f.runner.state(ctx, "inbox", sharedPrefix+"out")
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		File, Made, Big           fileView
		Body, Start, Base64, Sent string
		Text, Closed, Unread      string
		Attached, Skipped         struct{ Attached bool }
		Listed                    []map[string]any
		Refused                   []any
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out.File.Filename != "report.pdf" || out.File.Size != 15 || out.File.TooBig || out.Body != "" || !out.Attached.Attached ||
		len(out.Listed) != 1 || out.Start != "%PDF" || out.Base64 != "MS43" || out.Sent != "%PDF-1.7 report" {
		t.Errorf("downloaded: %s", raw)
	}
	if out.Made.Size != 7 || out.Text != "one two" || !strings.Contains(out.Closed, "isn't open") {
		t.Errorf("made: %s", raw)
	}
	if out.Refused[0] != 404.0 || out.Refused[1] != "nothing here" || out.Refused[2] != nil {
		t.Errorf("refused: %v", out.Refused)
	}
	if !out.Big.TooBig || out.Big.Filename != "video.mp4" || out.Skipped.Attached || !strings.Contains(out.Unread, "too big") {
		t.Errorf("too big: %s", raw)
	}
}

func TestFilesNeedTheirPermissions(t *testing.T) {
	f, _ := inbox(t)
	active, err := f.runner.Active(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	l := *active[0]
	if h := f.runner.hosts(&l, Caller(&l), readOnly, nil); h["files.attach"] != nil || h["files.open"] == nil {
		t.Error("code that only reads could attach a file, or could not open one")
	}
	l.Manifest.Permissions = []string{"records.write:person"}
	h := f.runner.hosts(&l, Caller(&l), readWrite, nil)
	if h["files.attach"] != nil || h["files.open"] != nil || h["files.list"] != nil {
		t.Error("files were open to a plugin without the permissions")
	}
	person, err := f.admin.Create(context.Background(), f.person, meta.Data{"firstName": "Ada"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.admin.Attach(context.Background(), f.person, person.ID, records.Upload{Bytes: []byte("x"), Filename: "x.txt"}); err != nil {
		t.Fatal(err)
	}
	// Permission for files is not permission for records.
	kept, _ := f.admin.Attachments(context.Background(), f.person, person.ID)
	l.Manifest.Permissions = []string{"files.read", "files.write"}
	h = f.runner.hosts(&l, Caller(&l), readWrite, nil)
	raw, _ := json.Marshal([]any{kept[0].FileID})
	if _, err := h["files.open"](context.Background(), raw); err == nil {
		t.Error("opened a file on a record the plugin can't read")
	}
}

func TestARunHoldsOnlySoMuch(t *testing.T) {
	ctx := context.Background()
	f, _ := inbox(t)
	if err := store.SaveFileLimit(ctx, f.d, 1); err != nil {
		t.Fatal(err)
	}
	h := f.runner.newHeld()
	for i := range 3 {
		_, err := h.add(ctx, &heldFile{data: make([]byte, 1<<20)})
		if (err != nil) != (i == 2) {
			t.Errorf("file %d: %v", i, err)
		}
	}
	h = f.runner.newHeld()
	for range maxHeldFiles {
		if _, err := h.add(ctx, &heldFile{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.add(ctx, &heldFile{}); err == nil {
		t.Error("held more files than a run may")
	}
}

func TestRepliesFindTheirRecord(t *testing.T) {
	ctx := context.Background()
	f, _ := inbox(t)
	var sent *email.Message
	f.runner.QueueEmail = func(ctx context.Context, m *email.Message) error {
		sent = m
		return email.Queue(ctx, f.d.Write, f.d.Flavor, m)
	}
	account := email.Account{Name: "A", FromAddress: "a@example.org", Provider: email.SendGrid, Secret: "SG.key", IsActive: true}
	if err := (email.Store{DB: f.d, Cipher: testCipher}).Save(ctx, &account); err != nil {
		t.Fatal(err)
	}
	person, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": "Ada"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	active, err := f.runner.Active(ctx)
	if err != nil {
		t.Fatal(err)
	}
	h := f.runner.hosts(active[0], Caller(active[0]), readWrite, nil)
	send := func(message map[string]any) error {
		raw, _ := json.Marshal([]any{message})
		_, err := h["email.send"](ctx, raw)
		return err
	}
	if err := send(map[string]any{"to": "x@example.org", "subject": "Hi", "body": "Hello", "trackReplies": true}); err == nil {
		t.Error("tracked replies to nothing")
	}
	if err := send(map[string]any{"to": "ada@example.org", "subject": "Hi", "body": "Hello", "object": "person",
		"recordId": person.ID, "trackReplies": true}); err != nil {
		t.Fatal(err)
	}
	if len(sent.ReplyToken) != 35 || !strings.HasSuffix(sent.Body, "Hello\n\n--\n["+sent.ReplyToken+"]\n") {
		t.Fatalf("sent %q with %q", sent.Body, sent.ReplyToken)
	}
	match := func(text, from string) string {
		t.Helper()
		raw, _ := json.Marshal([]any{map[string]string{"text": text, "from": from}})
		got, err := h["email.matchReply"](ctx, raw)
		if err != nil {
			t.Fatal(err)
		}
		out, _ := json.Marshal(got)
		return string(out)
	}
	known := `{"object":"person","recordId":"` + person.ID + `","senderKnown":true}`
	if got := match("In-Reply-To: <"+strings.ToUpper(sent.ReplyToken)+"@example.org>", "Ada <ADA@example.org>"); got != known {
		t.Errorf("by its header = %s", got)
	}
	other := "mf-" + strings.Repeat("a", 32)
	if got := match("> ["+other+"]\n> ["+sent.ReplyToken+"]", "eve@example.org"); got != strings.Replace(known, "true", "false", 1) {
		t.Errorf("by its last line = %s", got)
	}
	if got := match("["+other+"] mf-short", "ada@example.org"); got != "null" {
		t.Errorf("another token = %s", got)
	}
	if found, err := (email.Outbox{DB: f.d}).MatchReply(ctx, "another", sent.ReplyToken); err != nil || found != nil {
		t.Errorf("another plugin's token = %v, %v", found, err)
	}
	if err := f.admin.Delete(ctx, f.person, person.ID); err != nil {
		t.Fatal(err)
	}
	if got := match(sent.ReplyToken, "ada@example.org"); got != "null" {
		t.Errorf("a deleted record = %s", got)
	}
}

// A call the database interrupts is an answer the service sees, so it sends
// it again, or is done.
func TestInterruptedWebhooksCanBeSentAgain(t *testing.T) {
	ctx := context.Background()
	f, c := inbox(t)
	receive := func(d *db.DB) error {
		w, err := f.on(d).OpenWebhook(ctx, "inbox", "inbox", c.WebhookToken())
		if err != nil {
			return err
		}
		return w.Receive(ctx, WebhookRequest{Header: http.Header{"X-Call-Id": {"1"}}, Body: strings.NewReader("Ada")})
	}
	dbtest.Take(t, f.d).SweepNew(t, dbtest.SweepOptions{Name: "a webhook", MaySwallow: []string{"plugin_logs", "SET finished_at"},
		MayKeep: []string{"plugin_logs", "webhook_calls", "records", "events", "field_history", "plugin_state",
			"record_search", "record_search_content", "record_search_data", "record_search_docsize", "record_search_idx"}},
		func(d *db.DB) dbtest.Outcome { return dbtest.Outcome{Failed: receive(d) != nil} })
}

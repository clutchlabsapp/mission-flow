package pluginrun

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// A webhook is an outside service calling MissionFlow. The address holds a
// secret token, which is checked before the call is read. The code is
// webhooks.<connection id>({ headers, query, body, fields, files }).
//
// On the connection a plugin takes payments through, the code only reads,
// and names the payments to ask the service about again, so a call sent
// twice does no harm. On any other, it works like the plugin's other
// background code, and each call is remembered so that one sent twice runs
// once.

// Limits on a webhook.
const (
	// MaxPaymentWebhook is the most a payment service's call may carry.
	MaxPaymentWebhook = 256 << 10
	// maxWebhookText is the longest body, or form field, given as text.
	maxWebhookText = 1 << 20
	// maxWebhookParts is the most fields and files in one call.
	maxWebhookParts = 100
	// maxWebhookIDs bounds what one webhook can make MissionFlow check.
	maxWebhookIDs = 20
	// maxWebhookCalls run at once, across all plugins.
	maxWebhookCalls = 4
)

// How long a call is remembered. One known only by what it says is
// forgotten sooner, as a service may well say the same thing twice.
const (
	webhookIDWindow      = 7 * 24 * time.Hour
	webhookContentWindow = 24 * time.Hour
	// webhookStale is when a call that never finished, as when the server
	// stopped, may be run again.
	webhookStale = time.Minute
)

// MaxWebhookBody is the most a call may carry when files may be limit
// bytes: room for a file, and for one that is too big to be named and
// skipped rather than the whole call refused.
func MaxWebhookBody(limit int) int64 { return 2*int64(limit) + 1<<20 }

// errNoWebhook is a webhook address that names nothing.
var errNoWebhook = api.Fail(http.StatusNotFound, "Not Found")

var errWebhookTooLarge = api.Fail(http.StatusRequestEntityTooLarge, "The webhook's body is too large")

// WebhookRequest is a service's call.
type WebhookRequest struct {
	Header http.Header
	Query  url.Values
	Body   io.Reader
}

// OpenedWebhook is a webhook address that checked out, ready for its call.
type OpenedWebhook struct {
	runner *Runner
	loaded *plugins.Loaded
	def    plugins.Connection
}

// OpenWebhook checks a webhook address, before its call is read.
func (r *Runner) OpenWebhook(ctx context.Context, pluginID, connectionID, token string) (*OpenedWebhook, error) {
	saved, err := r.Connections().ByWebhook(ctx, pluginID, connectionID, token)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, errNoWebhook
	}
	installed, err := r.Installed(ctx)
	if err != nil {
		return nil, err
	}
	at := slices.IndexFunc(installed, func(l *plugins.Loaded) bool { return l.Manifest.ID == pluginID && l.Enabled })
	if at < 0 {
		return nil, errNoWebhook
	}
	def := installed[at].Manifest.FindConnection(connectionID)
	if def == nil || !def.Webhooks {
		return nil, errNoWebhook
	}
	return &OpenedWebhook{runner: r, loaded: installed[at], def: *def}, nil
}

// Webhook hands a service's call to the connection's plugin.
func (r *Runner) Webhook(ctx context.Context, pluginID, connectionID, token string, headers http.Header, body string) error {
	opened, err := r.OpenWebhook(ctx, pluginID, connectionID, token)
	if err != nil {
		return err
	}
	return opened.Receive(ctx, WebhookRequest{Header: headers, Body: strings.NewReader(body)})
}

// Receive reads the call and runs the plugin's code for it. The code
// finishes even if the service hangs up, so a call is never half done
// because the other end was impatient.
func (w *OpenedWebhook) Receive(ctx context.Context, req WebhookRequest) error {
	payments := w.loaded.Manifest.Payments
	if payments != nil && payments.Connection == w.def.ID {
		return w.paymentNotice(ctx, req)
	}
	open := w.runner.newHeld()
	limit, err := open.maximum(ctx)
	if err != nil {
		return err
	}
	call, key, err := readWebhook(ctx, req, open, limit)
	if err != nil {
		return err
	}
	window := webhookContentWindow
	if id := req.Header.Get(w.def.WebhookID); w.def.WebhookID != "" && id != "" {
		sum := sha256.Sum256([]byte("id\x00" + id))
		key, window = hex.EncodeToString(sum[:]), webhookIDWindow
	}
	ctx = context.WithoutCancel(ctx)
	r := w.runner
	done, err := r.takeWebhookTurn(ctx)
	if err != nil {
		return err
	}
	defer done()
	id, attempt, repeat, err := r.claimCall(ctx, w.loaded.Manifest.ID, w.def.ID, key, window)
	if repeat || err != nil {
		return err
	}
	function := "webhooks." + w.def.ID
	raw, err := r.run(ctx, w.loaded, function, function, []any{call},
		r.hostsHolding(w.loaded, Caller(w.loaded), readWrite, nil, open), ActionTime)
	if err == nil {
		err = thrown(raw)
	}
	if err != nil {
		// The call is forgotten, so the service can send it again.
		if _, dbErr := r.DB.Write.ExecContext(ctx, `DELETE FROM webhook_calls WHERE id = $1 AND attempt = $2`, r.DB.ID(id), attempt); dbErr != nil {
			r.warn("a failed webhook call could not be forgotten", w.loaded.Manifest.ID, dbErr)
		}
		return api.Fail(http.StatusBadRequest, message(err))
	}
	// The work is done, so a service that isn't told so would only send it
	// again.
	if _, err := r.DB.Write.ExecContext(ctx, `UPDATE webhook_calls SET finished_at = $1 WHERE id = $2 AND attempt = $3`,
		r.DB.Time(time.Now()), r.DB.ID(id), attempt); err != nil {
		r.warn("a webhook call could not be marked finished", w.loaded.Manifest.ID, err)
	}
	return nil
}

// thrown is the error of a ValidationError the code threw, which comes
// back as an answer.
func thrown(raw json.RawMessage) error {
	var answer map[string]json.RawMessage
	if json.Unmarshal(raw, &answer) != nil {
		return nil
	}
	var errs []api.FieldError
	if json.Unmarshal(answer[jsvm.Validation], &errs) != nil || len(errs) == 0 {
		return nil
	}
	return errors.New(errs[0].Message)
}

// takeWebhookTurn waits for one of the calls allowed at once.
func (r *Runner) takeWebhookTurn(ctx context.Context) (func(), error) {
	r.hooksOnce.Do(func() { r.hookCalls = make(chan struct{}, maxWebhookCalls) })
	return waitTurn(ctx, r.hookCalls)
}

// claimCall remembers a call as running. It is a repeat when it already
// ran, and refused, to be sent again, while the first is still running.
func (r *Runner) claimCall(ctx context.Context, pluginID, connectionID, key string, window time.Duration) (id string, attempt int, repeat bool, err error) {
	now := time.Now()
	id = db.NewID()
	result, err := r.DB.Write.ExecContext(ctx, `INSERT INTO webhook_calls (id, plugin_id, connection_id, call_key, attempt, started_at)
		VALUES ($1, $2, $3, $4, 1, $5) ON CONFLICT (plugin_id, connection_id, call_key) DO NOTHING`,
		r.DB.ID(id), pluginID, connectionID, key, r.DB.Time(now))
	if err != nil {
		return "", 0, false, err
	}
	if n, err := result.RowsAffected(); err != nil || n == 1 {
		return id, 1, false, err
	}
	var found db.NullID
	var started, finished db.NullTime
	if err := r.DB.Write.QueryRowContext(ctx, `SELECT id, attempt, started_at, finished_at FROM webhook_calls
		WHERE plugin_id = $1 AND connection_id = $2 AND call_key = $3`, pluginID, connectionID, key).
		Scan(&found, &attempt, &started, &finished); err != nil {
		return "", 0, false, err
	}
	busy := api.Fail(http.StatusConflict, "This call is already being handled")
	switch {
	case finished.Valid && now.Sub(finished.Time) < window:
		return "", 0, true, nil
	case !finished.Valid && now.Sub(started.Time) < webhookStale:
		return "", 0, false, busy
	}
	result, err = r.DB.Write.ExecContext(ctx, `UPDATE webhook_calls SET attempt = attempt + 1, started_at = $1, finished_at = NULL
		WHERE id = $2 AND attempt = $3`, r.DB.Time(now), r.DB.ID(found.ID), attempt)
	if err != nil {
		return "", 0, false, err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return "", 0, false, errors.Join(err, busy)
	}
	return found.ID, attempt + 1, false, nil
}

// DeleteOldCalls forgets webhook calls past the longest time any is
// remembered.
func DeleteOldCalls(ctx context.Context, d *db.DB) error {
	_, err := d.Write.ExecContext(ctx, `DELETE FROM webhook_calls WHERE started_at < $1`, d.Time(time.Now().Add(-webhookIDWindow)))
	return err
}

// webhookFile is a file in a call, with the form field it came in.
type webhookFile struct {
	fileView
	Field string `json:"field"`
}

// webhookCall is a call as the plugin's code sees it.
type webhookCall struct {
	Headers map[string]string `json:"headers"`
	Query   map[string]string `json:"query"`
	Body    string            `json:"body"`
	Fields  map[string]string `json:"fields"`
	Files   []webhookFile     `json:"files"`
}

func flat(headers http.Header) map[string]string {
	out := map[string]string{}
	for key := range headers {
		out[strings.ToLower(key)] = headers.Get(key)
	}
	return out
}

// capped fails once more than left bytes have been read, where a
// LimitReader would quietly stop.
type capped struct {
	from io.Reader
	left int64
}

func (c *capped) Read(p []byte) (int, error) {
	n, err := c.from.Read(p)
	if c.left -= int64(n); c.left < 0 {
		return 0, errWebhookTooLarge
	}
	return n, err
}

// readWebhook reads a call, holding its files, and gives a key that is the
// same for a call that says the same. A form's boundary differs each time
// it is sent, so its parts are what count.
func readWebhook(ctx context.Context, req WebhookRequest, open *held, limit int) (webhookCall, string, error) {
	call := webhookCall{Headers: flat(req.Header), Query: map[string]string{}, Fields: map[string]string{}, Files: []webhookFile{}}
	for name := range req.Query {
		call.Query[name] = req.Query.Get(name)
	}
	digest := sha256.New()
	fmt.Fprintf(digest, "content\x00%q\x00", req.Query.Encode())
	body := &capped{from: req.Body, left: MaxWebhookBody(limit)}
	media, params, _ := mime.ParseMediaType(req.Header.Get("Content-Type"))
	var err error
	if media == "multipart/form-data" {
		err = readParts(ctx, multipart.NewReader(body, params["boundary"]), &call, digest, open, limit)
	} else {
		err = readWhole(ctx, req.Header, media, body, &call, digest, open, limit)
	}
	if err != nil {
		var abort api.Abort
		if !errors.As(err, &abort) {
			err = api.Fail(http.StatusBadRequest, "The request could not be read")
		}
		return call, "", err
	}
	return call, hex.EncodeToString(digest.Sum(nil)), nil
}

// readWhole reads a call that is one thing: a message, given as text, or a
// file.
func readWhole(ctx context.Context, header http.Header, media string, body io.Reader, call *webhookCall, digest hash.Hash, open *held, limit int) error {
	data, size, err := readUpTo(io.TeeReader(body, digest), limit)
	if err != nil {
		return err
	}
	if data != nil && len(data) <= maxWebhookText && isMessage(media) && utf8.Valid(data) {
		call.Body = string(data)
		return nil
	}
	view, err := open.add(ctx, &heldFile{name: headerName(header), declared: header.Get("Content-Type"), data: data, size: size, tooBig: data == nil})
	call.Files = append(call.Files, webhookFile{fileView: view})
	return err
}

// readParts reads a form's fields and files. Files share the size one may
// be; past it, each is only named.
func readParts(ctx context.Context, form *multipart.Reader, call *webhookCall, digest hash.Hash, open *held, limit int) error {
	left := limit
	for n := 0; ; n++ {
		part, err := form.NextPart()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if n >= maxWebhookParts {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("A call can have up to %d fields and files", maxWebhookParts))
		}
		content := sha256.New()
		most := left
		if part.FileName() == "" {
			most = maxWebhookText
		}
		data, size, err := readUpTo(io.TeeReader(part, content), most)
		if err != nil {
			return err
		}
		fmt.Fprintf(digest, "%q\x00%q\x00%x\x00", part.FormName(), part.FileName(), content.Sum(nil))
		if part.FileName() == "" {
			if data == nil {
				return errWebhookTooLarge
			}
			call.Fields[part.FormName()] = strings.ToValidUTF8(string(data), "\uFFFD")
			continue
		}
		left -= len(data)
		view, err := open.add(ctx, &heldFile{name: part.FileName(), declared: part.Header.Get("Content-Type"), data: data, size: size, tooBig: data == nil})
		if err != nil {
			return err
		}
		call.Files = append(call.Files, webhookFile{fileView: view, Field: part.FormName()})
	}
}

// readUpTo reads everything and gives its size, with the bytes only when
// there are at most limit; otherwise data is nil.
func readUpTo(from io.Reader, limit int) (data []byte, size int64, err error) {
	data, err = io.ReadAll(io.LimitReader(from, int64(limit)+1))
	if err != nil || len(data) <= limit {
		return data, int64(len(data)), err
	}
	rest, err := io.Copy(io.Discard, &capped{from: from, left: 2 * int64(limit)})
	return nil, int64(len(data)) + rest, err
}

// isMessage is a type services send messages in, as against a file.
func isMessage(media string) bool {
	switch media {
	case "", "application/json", "application/x-www-form-urlencoded", "application/xml", "text/plain", "text/xml", "text/html":
		return true
	}
	return strings.HasSuffix(media, "+json") || strings.HasSuffix(media, "+xml")
}

// paymentNotice is a call about payments: the plugin says which, and each
// is checked with the service.
func (w *OpenedWebhook) paymentNotice(ctx context.Context, req WebhookRequest) error {
	r, l := w.runner, w.loaded
	body, _, err := readUpTo(req.Body, MaxPaymentWebhook)
	if err != nil {
		return err
	}
	if body == nil {
		return errWebhookTooLarge
	}
	function := "webhooks." + w.def.ID
	raw, err := r.run(ctx, l, function, function, []any{map[string]any{"headers": flat(req.Header), "body": string(body)}},
		r.connectionHosts(l, w.def.ID), ActionTime)
	if err != nil {
		return api.Fail(http.StatusBadRequest, message(err))
	}
	var said struct {
		ExternalIDs []string `json:"externalIds"`
		ExternalID  string   `json:"externalId"`
	}
	if raw != nil && string(raw) != "null" {
		if err := json.Unmarshal(raw, &said); err != nil {
			return api.Fail(http.StatusBadRequest, "the plugin's answer wasn't { externalIds }")
		}
	}
	ids := said.ExternalIDs
	if said.ExternalID != "" {
		ids = append(ids, said.ExternalID)
	}
	if len(ids) > maxWebhookIDs {
		ids = ids[:maxWebhookIDs]
	}
	store := r.Actions()
	var errs []error
	for _, id := range ids {
		found, err := store.ByExternal(ctx, l.Manifest.ID, w.def.ID, id)
		if err != nil {
			return err
		}
		for i := range found {
			if err := r.CheckPayment(ctx, &found[i], "webhook"); err != nil && !errors.Is(err, actions.ErrMoved) {
				errs = append(errs, err)
			}
		}
	}
	if len(errs) > 0 {
		return errors.Join(ErrCheckLater, errors.Join(errs...))
	}
	return nil
}

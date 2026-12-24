package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
)

// MaxBodySize is the largest request body accepted, except where a route
// takes files: a 10 MB picture with room for the form around it.
const MaxBodySize = 11 << 20

// HandlerFunc answers a request with a value to send as JSON, or an error.
// A nil value with no error is 204 No Content.
type HandlerFunc func(r *http.Request) (any, error)

// Status is a reply with no body.
type Status int

// Written is returned by a WriterFunc that has sent the response itself,
// such as a file download.
type Written struct{}

// Server holds what every handler shares.
type Server struct {
	// Release hides the detail of unexpected errors from callers.
	Release bool
	Log     *slog.Logger
}

// WriterFunc is a HandlerFunc that also sets response headers, such as a
// cookie, before its value is written.
type WriterFunc func(w http.ResponseWriter, r *http.Request) (any, error)

// Handle adapts a HandlerFunc: it limits the body, encodes the result, and
// turns errors, and panics, into the JSON error body.
func (s *Server) Handle(h HandlerFunc) http.Handler {
	return s.HandleWriter(func(_ http.ResponseWriter, r *http.Request) (any, error) { return h(r) })
}

// HandleWriter is Handle for a WriterFunc.
func (s *Server) HandleWriter(h WriterFunc) http.Handler { return s.HandleUpTo(MaxBodySize, h) }

// HandleUpTo is HandleWriter for a body of up to limit bytes.
func (s *Server) HandleUpTo(limit int64, h WriterFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				s.Log.Error("panic", "path", r.URL.Path, "error", recovered, "stack", string(debug.Stack()))
				s.WriteError(w, r, errors.New("panic"))
			}
		}()
		if r.ContentLength > limit {
			s.WriteError(w, r, Fail(http.StatusRequestEntityTooLarge, "Payload Too Large"))
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		value, err := h(w, r)
		if err != nil {
			s.WriteError(w, r, err)
			return
		}
		switch v := value.(type) {
		case nil:
			w.WriteHeader(http.StatusNoContent)
		case Status:
			w.WriteHeader(int(v))
		case Written:
		default:
			WriteJSON(w, http.StatusOK, v)
		}
	})
}

// WriteError sends an error as the JSON error body, logging unexpected ones.
func (s *Server) WriteError(w http.ResponseWriter, r *http.Request, err error) {
	status, body := describe(err, s.Release)
	if status == http.StatusInternalServerError {
		s.Log.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	}
	WriteJSON(w, status, body)
}

// WriteJSON sends a value as JSON. Characters such as < and & are written as
// they are: responses are JSON, never HTML, so escaping them only adds noise.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		slog.Error("an answer could not be written as JSON", "error", err)
		status = http.StatusInternalServerError
		buffer.Reset()
		buffer.WriteString(`{"error":true,"reason":"` + genericReason + `","errors":[]}`)
	}
	body := bytes.TrimSuffix(buffer.Bytes(), []byte("\n"))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(body)
}

// Decode reads a JSON body into target. Malformed JSON, or a value the target
// rejects, is a 400 saying why; a body over the limit is a 413.
func Decode(r *http.Request, target any) error {
	err := json.NewDecoder(r.Body).Decode(target)
	if err == nil {
		return nil
	}
	var tooLarge *http.MaxBytesError
	var syntax *json.SyntaxError
	var wrongType *json.UnmarshalTypeError
	switch {
	case errors.As(err, &tooLarge):
		return Fail(http.StatusRequestEntityTooLarge, "Payload Too Large")
	case errors.As(err, &syntax), errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return Fail(http.StatusBadRequest, "The given data was not valid JSON.")
	case errors.As(err, &wrongType):
		return Fail(http.StatusBadRequest, "Wrong type for '"+wrongType.Field+"': expected "+wrongType.Type.String()+".")
	}
	return Fail(http.StatusBadRequest, "The given data could not be read.")
}

// DecodeRequired is Decode for an input whose listed keys must be present
// and not null; a missing one is a 400 naming it.
func DecodeRequired(r *http.Request, target any, required ...string) error {
	var raw json.RawMessage
	if err := Decode(r, &raw); err != nil {
		return err
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		return Fail(http.StatusBadRequest, "Expected an object.")
	}
	for _, key := range required {
		if value, ok := keys[key]; !ok || string(value) == "null" {
			return Fail(http.StatusBadRequest, "Value required for key '"+key+"'.")
		}
	}
	if err := json.Unmarshal(raw, target); err != nil {
		var wrongType *json.UnmarshalTypeError
		if errors.As(err, &wrongType) {
			return Fail(http.StatusBadRequest, "Wrong type for '"+wrongType.Field+"': expected "+wrongType.Type.String()+".")
		}
		return Fail(http.StatusBadRequest, "The given data could not be read.")
	}
	return nil
}

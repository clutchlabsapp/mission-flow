package app

import (
	"bytes"
	"io"
	"net/http"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// together makes a handler's saves all-or-nothing: if it returns an error,
// none of them are kept, so what the caller is told is what happened. The
// handler gets an App whose database is the transaction.
//
// It is for handlers that save in several steps, or save and then read back
// what they saved. One that calls another service, or runs a plugin outside
// a record's own save, must not use it: the database takes no other writes
// meanwhile.
func (a *App) together(handler func(a *App, r *http.Request) (any, error)) api.HandlerFunc {
	return func(r *http.Request) (any, error) {
		// A slow upload is read first, for the same reason.
		body, readErr := io.ReadAll(r.Body)
		r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), failingReader{readErr}))
		var value any
		err := a.DB.InTx(r.Context(), func(d *db.DB) error {
			var err error
			value, err = handler(a.on(d), r)
			return err
		})
		if err != nil {
			return nil, err
		}
		return value, nil
	}
}

// on is the same app working through another database, such as a
// transaction.
func (a *App) on(d *db.DB) *App {
	inside := *a
	inside.DB = d
	return &inside
}

// failingReader repeats the error a body ended with, for the handler to
// report as it would have.
type failingReader struct{ err error }

func (f failingReader) Read([]byte) (int, error) {
	if f.err != nil {
		return 0, f.err
	}
	return 0, io.EOF
}
